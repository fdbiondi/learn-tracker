// @ts-check
// Service worker: owns the "Registrando esta sesión" state (chrome.storage),
// receives ticks from the content script and talks to the native host.
// Only lessons watched while the session is on count (section 4).
import { host, getSession, setSession, isoDate, clock, isYouTube } from './common.js';

/** @typedef {import('./common.js').SessionState} SessionState */
/** @typedef {import('./common.js').TabState} TabState */

/** Config from config.toml (via the host); refreshed on every host answer. */
let config = { auto_mark: true, done_threshold: 90 };

/** Debug log, visible in the service worker console. */
const log = (...a) => console.log('[learn]', ...a);

/** @param {any} resp */
function remember(resp) {
  if (resp?.config) config = resp.config;
  return resp;
}

/** Serializes state changes (ticks arrive every 2 s). */
let queue = Promise.resolve();
/** @param {() => Promise<any>} fn */
const serial = (fn) => (queue = queue.then(fn, fn));

/**
 * The player opens a lesson where the site left it, and that is the shared
 * account's progress (section 4). A position only counts if the lesson was
 * actually played during the session: "played" sums the small forward steps
 * between ticks (jumps such as the site's resume or a seek do not add).
 * @param {SessionState} s
 */
const moved = (s) => s.posSec > 0 && s.played > 2;

/** Max forward step between two ticks (2 s apart) that counts as playback. */
const MAX_STEP = 6;

/** @param {SessionState} s */
const sessionOf = (s) => ({ date: s.date, start: s.start });

/**
 * @param {number} tabId
 * @param {TabState} st
 */
async function onTick(tabId, st) {
  const s = await getSession();
  if (!s || s.tabId !== tabId) return;
  if (st.courseUrl !== s.courseUrl) { log('tick de otro curso', st.courseUrl, s.courseUrl); return endSession(st); }
  if (st.lessonUrl !== s.lessonUrl) {
    // Lesson change: save where the previous one was left (if not watched).
    if (s.lessonUrl && !s.finished && moved(s)) {
      await host({ op: 'mark', course_url: s.courseUrl, lesson_url: s.lessonUrl, at_sec: Math.floor(s.posSec),
        if_unwatched: true, session: sessionOf(s), time: clock(new Date()) }).then(remember).catch(console.error);
    }
    Object.assign(s, { lessonUrl: st.lessonUrl, posSec: st.posSec, played: 0, finished: false, prompted: false, pending: null });
  }
  if (st.lessonUrl) {
    const step = st.posSec - s.posSec;
    if (step > 0 && step <= MAX_STEP) s.played += step;
    s.posSec = st.posSec;
  }
  const reached = st.durSec > 0 && (st.ended || (st.posSec / st.durSec) * 100 >= config.done_threshold);
  if (st.lessonUrl && !s.finished && !s.prompted && reached && moved(s)) {
    if (config.auto_mark) {
      s.finished = true;
      await host({ op: 'mark', course_url: s.courseUrl, lesson_url: st.lessonUrl,
        session: sessionOf(s), time: clock(new Date()) }).then(remember).catch(console.error);
    } else {
      s.prompted = true;
      s.pending = { lessonUrl: st.lessonUrl, label: st.title };
    }
  }
  await setSession(s);
}

/** @param {number} tabId @param {TabState} st */
async function startSession(tabId, st) {
  if (!st.courseUrl) throw new Error('no es una página de curso');
  const now = new Date();
  /** @type {SessionState} */
  const s = { tabId, courseUrl: st.courseUrl, date: isoDate(now), start: clock(now),
    lessonUrl: st.lessonUrl, posSec: st.posSec, played: 0, finished: false, prompted: false, pending: null };
  remember(await host({ op: 'session_start', course_url: s.courseUrl, session: sessionOf(s) }));
  log('sesión iniciada', s);
  await setSession(s);
  return s;
}

/**
 * Ends the session, saving the position of the current lesson.
 * @param {TabState|null} st fresh state from the tab, if it is still open
 */
async function endSession(st) {
  const s = await getSession();
  if (!s) return null;
  log('cerrando sesión', { s, st });
  await setSession(null);
  let lessonUrl = s.lessonUrl, posSec = s.posSec;
  if (st && st.courseUrl === s.courseUrl && st.lessonUrl === s.lessonUrl) posSec = st.posSec;
  /** @type {Record<string, any>} */
  const req = { op: 'session_end', course_url: s.courseUrl, session: sessionOf(s), time: clock(new Date()) };
  if (lessonUrl && !s.finished && moved({ ...s, posSec })) Object.assign(req, { lesson_url: lessonUrl, at_sec: Math.floor(posSec) });
  return remember(await host(req));
}

/**
 * YouTube content script: which imported course (if any) has this video.
 * @param {string} url the watch page
 * @returns {Promise<{url: string, lessons: any[]}|null>}
 */
async function ytLookup(url) {
  const r = remember(await host({ op: 'status', course_url: url }));
  return r.course?.has_lessons ? { url: r.course.url, lessons: r.course.lessons } : null;
}

chrome.runtime.onMessage.addListener((msg, sender, reply) => {
  if (msg.type === 'ytLookup') {
    ytLookup(msg.url).then((r) => reply({ ok: true, value: r }), (e) => reply({ ok: false, error: String(e.message || e) }));
    return true;
  }
  const run = async () => {
    switch (msg.type) {
      case 'tick':
        if (sender.tab?.id != null) await onTick(sender.tab.id, msg.state);
        return null;
      case 'start':
        return startSession(msg.tabId, msg.state);
      case 'end':
        log('toggle apagado desde el popup');
        return endSession(msg.state);
      case 'resolvePending': {
        // Popup answered "¿Lo marco como visto?" (msg.marked = yes).
        const s = await getSession();
        if (s) { s.pending = null; s.finished = s.finished || !!msg.marked; await setSession(s); }
        return s;
      }
    }
    throw new Error('mensaje desconocido: ' + msg.type);
  };
  serial(run).then((r) => reply({ ok: true, value: r }), (e) => reply({ ok: false, error: String(e.message || e) }));
  return true;
});

// Closing the tab or leaving the course ends the session.
chrome.tabs.onRemoved.addListener((tabId) => {
  serial(async () => {
    const s = await getSession();
    if (s && s.tabId === tabId) { log('pestaña cerrada', tabId); await endSession(null).catch(console.error); }
  });
});
chrome.tabs.onUpdated.addListener((tabId, info) => {
  if (!info.url && info.status !== 'loading') return;
  serial(async () => {
    const s = await getSession();
    // YouTube is a single-page app: leaving the course shows up in the ticks.
    if (!s || s.tabId !== tabId || isYouTube(s.courseUrl)) return;
    const tab = await chrome.tabs.get(tabId).catch(() => null);
    if (!tab?.url || !tab.url.startsWith(s.courseUrl)) { log('salió del curso', { info, url: tab?.url }); await endSession(null).catch(console.error); }
  });
});
