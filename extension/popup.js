// @ts-check
import { host, getSession, clock, fmt, parsePosition, isYouTube, sameLesson } from './common.js';

/** @param {string} id */
const $ = (id) => /** @type {HTMLElement} */ (document.getElementById(id));
const posInput = /** @type {HTMLInputElement} */ ($('pos'));

/** @type {{tab: chrome.tabs.Tab|null, st: import('./common.js').TabState|null, course: any, session: import('./common.js').SessionState|null, selected: number}} */
const ui = { tab: null, st: null, course: null, session: null, selected: 0 };

/** @param {string} text @param {boolean} [error] */
function say(text, error = false) {
  $('msg').textContent = text;
  $('msg').classList.toggle('error', error);
}

/** @param {any} msg */
async function bg(msg) {
  const r = await chrome.runtime.sendMessage(msg);
  if (!r?.ok) throw new Error(r?.error || 'sin respuesta del service worker');
  return r.value;
}

async function tabState() {
  if (!ui.tab?.id) return null;
  return chrome.tabs.sendMessage(ui.tab.id, { type: 'state' }).catch(() => null);
}

const sameCourse = () => !!ui.session && ui.session.courseUrl === ui.st?.courseUrl;

/** Session fields for a mark, so the items go to the live "ext" line. */
const sessionFields = () => (sameCourse() && ui.session
  ? { session: { date: ui.session.date, start: ui.session.start }, time: clock(new Date()) } : {});

async function load() {
  [ui.tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  ui.session = await getSession();
  const yt = !!ui.tab?.url && /^https:\/\/www\.youtube\.com\/watch\?/.test(ui.tab.url);
  // Source of the tab (the URL is visible thanks to host_permissions).
  $('source').textContent = /^https:\/\/www\.youtube\.com\//.test(ui.tab?.url || '') ? 'youtube'
    : /^https:\/\/master\.dev\//.test(ui.tab?.url || '') ? 'master.dev' : '';
  if (!ui.tab?.url || (!yt && !/^https:\/\/master\.dev\/courses\/[^/]+\//.test(ui.tab.url))) {
    $('title').textContent = 'Abrí un curso de master.dev o un video de YouTube';
    return renderToggle();
  }
  ui.st = await tabState();
  if (yt && ui.st && !ui.st.courseUrl) {
    // Courses from YouTube are imported with `learn add` or `a` (TUI/app).
    $('title').textContent = 'Este video no está en el vault';
    say('Importalo con learn add <url> o con la tecla a (TUI o app)');
    return renderToggle();
  }
  if (!ui.st?.courseUrl) {
    $('title').textContent = 'Recargá la página del curso';
    return renderToggle();
  }
  const resp = await host({ op: 'status', course_url: ui.st.courseUrl });
  ui.course = resp.course || null;
  render();
}

function render() {
  const c = ui.course;
  $('title').textContent = c?.title || ui.st?.title || '';
  renderToggle();
  // Import / complete.
  const imp = isYouTube(ui.st?.courseUrl) ? null : !c ? ['Este curso no está en el vault.', 'Importar curso']
    : !c.has_lessons ? ['La nota no tiene lecciones (landing).', 'Completar lecciones desde el player'] : null;
  $('import').hidden = !imp;
  if (imp) { $('import-text').textContent = imp[0]; $('import-btn').textContent = imp[1]; }
  // Finished-video prompt (auto_mark = false).
  const p = sameCourse() ? ui.session?.pending : null;
  $('prompt').hidden = !p;
  if (p) {
    $('prompt-text').textContent = '';
    const b = document.createElement('b');
    b.textContent = `Terminó el video ${lessonLabel(p.lessonUrl) || p.label}.`;
    $('prompt-text').append(b, ' ¿Lo marco como visto?');
  }
  // Lesson list.
  const has = !!c?.has_lessons;
  $('marker').hidden = !has;
  $('actions').hidden = !has;
  $('path').textContent = c ? `Se guarda en ${c.path}` : '';
  if (!has) return;
  if (!ui.selected) {
    const here = c.lessons.find((l) => l.url && ui.st?.lessonUrl && sameLesson(l.url, ui.st.lessonUrl));
    ui.selected = here?.num || c.current || c.lessons[0]?.num || 0;
    prefill();
  }
  renderLessons();
  renderSave();
}

/** @param {string} url */
function lessonLabel(url) {
  const l = ui.course?.lessons.find((x) => x.url && sameLesson(x.url, url));
  return l ? `L${l.num} ${l.title}` : '';
}

function renderToggle() {
  const t = $('toggle');
  const on = !!ui.session;
  t.setAttribute('aria-pressed', String(on));
  $('toggle-label').textContent = on ? 'Registrando esta sesión' : 'Registro en pausa';
  let sub = 'no cuenta lo que mires ahora';
  if (on && ui.session) {
    const mins = Math.max(0, Math.round((Date.now() - new Date(`${ui.session.date}T${ui.session.start}`).getTime()) / 60000));
    sub = sameCourse() ? `desde ${ui.session.start} · ${mins} min` : 'activa en otro curso: tocá para cerrarla';
  }
  $('toggle-sub').textContent = sub;
  // On: can always be turned off. Off: needs a note with lessons and a lesson page.
  /** @type {HTMLButtonElement} */ (t).disabled = !on && !(ui.course?.has_lessons && ui.st?.lessonUrl);
}

function renderLessons() {
  const box = $('lessons');
  box.textContent = '';
  let chapter = null;
  for (const l of ui.course.lessons) {
    if (l.chapter !== chapter) {
      chapter = l.chapter;
      const h = document.createElement('div');
      h.className = 'chapter';
      h.textContent = chapter;
      box.append(h);
    }
    const b = document.createElement('button');
    b.type = 'button';
    b.role = 'radio';
    b.className = `lesson ${l.state}`;
    b.dataset.num = String(l.num);
    const sel = l.num === ui.selected;
    b.setAttribute('aria-checked', String(sel));
    b.tabIndex = sel ? 0 : -1;
    const dot = document.createElement('span'); dot.className = 'dot';
    const name = document.createElement('span'); name.className = 'name'; name.textContent = `L${l.num} ${l.title}`;
    const dur = document.createElement('span'); dur.className = 'dur'; dur.textContent = l.dur_sec >= 0 ? fmt(l.dur_sec) : '';
    b.append(dot, name, dur);
    b.addEventListener('click', () => select(l.num));
    box.append(b);
  }
  box.querySelector('[aria-checked="true"]')?.scrollIntoView({ block: 'center' });
}

/** @param {number} num */
function select(num) {
  ui.selected = num;
  prefill();
  renderLessons();
  renderSave();
  /** @type {HTMLElement|null} */ ($('lessons').querySelector('[aria-checked="true"]'))?.focus();
}

/** Minute = video position if the selected lesson is the one playing. */
function prefill() {
  const l = selectedLesson();
  const playing = l?.url && ui.st?.lessonUrl && sameLesson(l.url, ui.st.lessonUrl);
  posInput.value = playing && ui.st && ui.st.posSec >= 1 ? fmt(ui.st.posSec) : '';
}

const selectedLesson = () => ui.course?.lessons.find((l) => l.num === ui.selected);

function renderSave() {
  const pos = posInput.value.trim();
  $('save').textContent = `Guardar: hasta L${ui.selected}${pos ? ' · ' + pos : ''}`;
}

/** @param {boolean} to */
async function save(to) {
  const l = selectedLesson();
  if (!l || !ui.st?.courseUrl) return;
  try {
    const at = parsePosition(posInput.value, l.dur_sec);
    /** @type {Record<string, any>} */
    const req = { op: 'mark', course_url: ui.st.courseUrl, lesson_url: l.url, to, ...sessionFields() };
    if (at != null) req.at_sec = at;
    const r = await host(req);
    ui.course = r.course || ui.course;
    say(r.items?.length ? `Guardado: ${r.items.join(' · ')}` : 'Sin cambios');
    render();
  } catch (e) { say(String(e.message || e), true); }
}

$('save').addEventListener('click', () => save(true));
$('single').addEventListener('click', () => save(false));
posInput.addEventListener('input', renderSave);
posInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') save(true); });

$('lessons').addEventListener('keydown', (e) => {
  const nums = ui.course?.lessons.map((l) => l.num) || [];
  const i = nums.indexOf(ui.selected);
  const step = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key];
  if (step && i >= 0 && nums[i + step] != null) { e.preventDefault(); select(nums[i + step]); }
});

$('toggle').addEventListener('click', async () => {
  try {
    if (ui.session) {
      const r = await bg({ type: 'end', state: sameCourse() ? await tabState() : null });
      ui.session = null;
      if (r?.course && sameCourse()) ui.course = r.course;
      say(r?.items?.length ? `Sesión cerrada: ${r.items.join(' · ')}` : 'Sesión cerrada');
      await load();
    } else {
      ui.st = await tabState();
      ui.session = await bg({ type: 'start', tabId: ui.tab?.id, state: ui.st });
      say('Registrando: solo cuenta lo que mires con esto activo');
      render();
    }
  } catch (e) { say(String(e.message || e), true); }
});

$('prompt-yes').addEventListener('click', async () => {
  const p = ui.session?.pending;
  if (!p || !ui.st?.courseUrl) return;
  try {
    const r = await host({ op: 'mark', course_url: ui.st.courseUrl, lesson_url: p.lessonUrl, ...sessionFields() });
    ui.course = r.course || ui.course;
    ui.session = await bg({ type: 'resolvePending', marked: true });
    say(r.items?.length ? `Guardado: ${r.items.join(' · ')}` : 'Sin cambios');
    render();
  } catch (e) { say(String(e.message || e), true); }
});
$('prompt-no').addEventListener('click', async () => {
  ui.session = await bg({ type: 'resolvePending', marked: false });
  render();
});

$('import-btn').addEventListener('click', async () => {
  if (!ui.tab?.id || !ui.st?.courseUrl) return;
  try {
    const course = await chrome.tabs.sendMessage(ui.tab.id, { type: 'readCourse' });
    if (!course?.chapters?.length) throw new Error('no encontré la lista de lecciones del player (abrí una lección)');
    const n = course.chapters.reduce((a, c) => a + c.lessons.length, 0);
    const r = await host({ op: 'import', course_url: ui.st.courseUrl, course });
    ui.course = r.course;
    ui.selected = 0;
    say(`Importado: ${course.chapters.length} capítulos · ${n} lecciones → ${r.written}` + (r.warning ? ` (${r.warning})` : ''));
    render();
  } catch (e) { say(String(e.message || e), true); }
});

load().catch((e) => say(String(e.message || e), true));
