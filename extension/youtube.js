// @ts-check
// Content script on www.youtube.com (a single-page app: it stays loaded
// while you move between videos). Only for courses already imported with
// `learn add` / `a`: the host says which note a video belongs to and its
// lessons. A lesson is a playlist video (watch?v=ID) or a chapter of a long
// video (watch?v=ID&t=Ns); the position sent is relative to the lesson, so
// the service worker treats it like a master.dev lesson.
(() => {
  /** @typedef {{num: number, title: string, url: string, dur_sec: number}} Lesson */
  /** @type {{url: string, lessons: Lesson[]}|null} course of the last video looked up */
  let course = null;
  /** Video ids with no note, and when they were checked (retried after 30 s). */
  const missing = new Map();
  /** Video id being looked up (no ticks meanwhile, so a session is not cut). */
  let looking = '';

  const videoId = () => (location.pathname === '/watch' ? new URLSearchParams(location.search).get('v') || '' : '');

  /** @param {string} url */
  const ref = (url) => {
    const q = new URL(url).searchParams;
    return { v: q.get('v') || '', t: parseInt(q.get('t') || '0', 10) || 0 };
  };

  /** Lessons of video v, by start second. @param {string} v */
  const lessonsOf = (v) => (course?.lessons || [])
    .map((l) => ({ ...l, start: ref(l.url).t, v: ref(l.url).v }))
    .filter((l) => l.v === v)
    .sort((a, b) => a.start - b.start);

  /** Asks the host (through the service worker) for the course of video v. @param {string} v */
  async function lookup(v) {
    looking = v;
    try {
      const r = await chrome.runtime.sendMessage({ type: 'ytLookup', url: location.href });
      if (r?.ok && r.value) course = r.value;
      else missing.set(v, Date.now());
    } catch { missing.set(v, Date.now()); }
    if (looking === v) looking = '';
  }

  /** @returns {HTMLVideoElement|null} */
  const video = () => document.querySelector('#movie_player video.html5-main-video') || document.querySelector('#movie_player video');

  /** @returns {import('./common.js').TabState} */
  function state() {
    const none = { courseUrl: null, lessonUrl: null, posSec: 0, durSec: 0, ended: false, title: '' };
    const v = videoId();
    const ls = v ? lessonsOf(v) : [];
    const el = video();
    if (!ls.length || !el) return none;
    const now = el.currentTime;
    let l = ls[0];
    for (const x of ls) if (x.start <= now) l = x;
    const dur = l.dur_sec > 0 ? l.dur_sec : (isFinite(el.duration) ? el.duration - l.start : 0);
    return {
      courseUrl: course?.url || null, lessonUrl: l.url, posSec: Math.max(0, now - l.start),
      durSec: dur, ended: el.ended, title: `L${l.num} ${l.title}`,
    };
  }

  chrome.runtime.onMessage.addListener((msg, _sender, reply) => {
    if (msg.type === 'state') reply(state());
  });

  const timer = setInterval(() => {
    if (!chrome.runtime?.id) return clearInterval(timer);
    const v = videoId();
    if (v && !lessonsOf(v).length && looking !== v && Date.now() - (missing.get(v) || 0) > 30000) lookup(v);
    if (looking) return;
    // Ads play in the same <video>: their time is not the lesson's.
    if (document.querySelector('#movie_player.ad-showing')) return;
    chrome.runtime.sendMessage({ type: 'tick', state: state() }).catch(() => {});
  }, 2000);
})();
