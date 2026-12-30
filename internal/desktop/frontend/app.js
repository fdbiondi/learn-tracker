// @ts-check
// Learning Tracker desktop (F4): "Cartelera ancha". All data and actions come
// from Go (window.go.desktop.App, see internal/desktop/app.go); this file
// only renders and maps keys. Plain JS, no build.
'use strict';

/** @returns {any} */
const api = () => /** @type {any} */ (window).go.desktop.App;

const MODES = {
  to: 'Marcar hasta acá',
  one: 'Marcar una lección',
  at: 'Guardar minuto',
  undo: 'Deshacer (vuelve a pendiente)',
};
const MODE_KEY = { m: 'to', x: 'one', p: 'at', u: 'undo' };
const STATUS_KEY = { d: 'wishlist', s: 'in-progress', t: 'done', b: 'dropped', c: 'catalog' };

const S = {
  /** @type {any} */ v: null,
  tab: 'inicio',
  row: 0,
  col: 0,
  sel: '',
  board: '',
  filter: '',
  /** @type {null | {kind: 'add' | 'search'}} */ prompt: null,
  /** @type {null | {mode: string, slug: string, idx: number, minute: boolean}} */ panel: null,
  msg: '',
  err: false,
  busy: false,
  /** @type {Set<string>} */ badCovers: new Set(),
  help: false,
  /** @type {null | {slug: string, title: string}} */ confirm: null,
};

const $ = (/** @type {string} */ id) => /** @type {HTMLElement} */ (document.getElementById(id));

/** @param {any} s */
function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c] || c);
}

/** @param {number} sec */
function short(sec) {
  const m = Math.round(Math.max(sec, 0) / 60);
  return m < 60 ? m + 'm' : Math.floor(m / 60) + 'h' + String(m % 60).padStart(2, '0');
}

const course = (/** @type {string} */ slug) => (S.v && S.v.courses[slug]) || null;

/** @param {string[]} slugs */
function filtered(slugs) {
  const f = S.filter.trim().toLowerCase();
  if (!f) return slugs;
  return slugs.filter((s) => s.includes(f) || (course(s)?.title || '').toLowerCase().includes(f));
}

/** Shelves of Inicio (filtered); En curso and Mis deseos stay even if empty. */
function homeRows() {
  return S.v.rows
    .map((/** @type {any} */ r) => ({ ...r, slugs: filtered(r.slugs) }))
    .filter((/** @type {any} */ r) => r.slugs.length > 0 || !r.id.startsWith('topic:'));
}

/** Rows the arrows move across: shelves (Inicio) or the grid (list tab). */
function navRows() {
  if (S.tab === 'inicio') return homeRows().filter((/** @type {any} */ r) => r.slugs.length > 0);
  return [{ id: S.tab, slugs: filtered(S.v.lists[S.tab].slugs) }];
}

/** Keeps the selection on S.sel if it is still visible; else same place. */
function fixSel() {
  const rows = navRows();
  let found = false;
  if (S.sel) {
    const order = [S.row, ...rows.keys()];
    for (const r of order) {
      const c = rows[r] ? rows[r].slugs.indexOf(S.sel) : -1;
      if (c >= 0) {
        S.row = r;
        S.col = c;
        found = true;
        break;
      }
    }
  }
  if (!found) {
    S.row = Math.max(0, Math.min(S.row, rows.length - 1));
    const r = rows[S.row];
    S.col = r ? Math.max(0, Math.min(S.col, r.slugs.length - 1)) : 0;
    S.sel = r ? r.slugs[S.col] : '';
  }
  // The board follows the selection when it is in progress.
  const salidas = S.v.lists['in-progress'].slugs;
  if (course(S.sel)?.status === 'in-progress') S.board = S.sel;
  else if (!salidas.includes(S.board)) S.board = salidas[0] || '';
}

async function load(/** @type {string} */ slug = '') {
  S.v = await api().State();
  if (slug) S.sel = slug;
  fixSel();
  render();
}

// ── Render ──────────────────────────────────────────────────────────────

function render() {
  renderTop();
  renderMain();
  renderFoot();
  renderPanel();
}

function renderTop() {
  const tabs = S.v.tabs
    .map(
      (/** @type {any} */ t, /** @type {number} */ i) =>
        `<button class="lt-tab" data-tab="${t.id}" title="${i + 1}" ${S.tab === t.id ? 'aria-current="page"' : ''}>${esc(t.label)}${t.count ? `<small>${t.count}</small>` : ''}</button>`,
    )
    .join('');
  let prompt = '';
  if (S.prompt) {
    const add = S.prompt.kind === 'add';
    prompt = `<div class="lt-prompt"><label for="lt-in">${add ? 'Agregar URL' : 'Buscar'}</label><input id="lt-in" autocomplete="off" spellcheck="false" placeholder="${add ? 'https://master.dev/courses/…' : 'título o slug'}"><small><span class="lt-key">↵</span>${add ? 'importar' : 'listo'} <span class="lt-key">esc</span>${add ? 'cancelar' : 'borrar'}</small></div>`;
  } else if (S.filter) {
    prompt = `<div class="lt-filter">Filtro: <b>${esc(S.filter)}</b> · <span class="lt-key">esc</span>borrar · <span class="lt-key">/</span>cambiar</div>`;
  }
  $('top').innerHTML = `<header class="lt-top">
<div class="lt-brand"><i></i>LEARNING</div>
<nav class="lt-tabs" aria-label="Listas">${tabs}</nav>
<div class="lt-hints"><span><span class="lt-key">↵</span>retomar</span><span><span class="lt-key">m</span>marcar hasta acá</span><span><span class="lt-key">← →</span>moverse</span><span><span class="lt-key">a</span>agregar URL</span><span><span class="lt-key">/</span>buscar</span><button class="lt-help-btn" data-help="1"><span class="lt-key">?</span>atajos</button></div>
</header>${prompt}`;
  if (S.prompt) {
    const input = /** @type {HTMLInputElement} */ ($('lt-in'));
    if (S.prompt.kind === 'search') input.value = S.filter;
    input.focus();
  }
}

function renderMain(scroll = false) {
  const main = $('main');
  if (S.tab === 'inicio') {
    main.innerHTML = board() + `<div class="lt-shelves">${shelves()}</div>`;
  } else {
    const l = S.v.lists[S.tab];
    const slugs = filtered(l.slugs);
    const cards = slugs.map((s, i) => cover(s, 0, i)).join('');
    main.innerHTML = `<section class="lt-list"><h1>${esc(l.title)}</h1><p>${esc(l.note)}</p><div class="lt-grid">${cards || '<div class="lt-none">Nada en esta lista.</div>'}</div></section>`;
  }
  const el = scroll && main.querySelector('[data-sel="1"]');
  if (el) el.scrollIntoView({ block: 'nearest', inline: 'nearest' });
}

function board() {
  const c = course(S.board);
  if (!c) {
    return `<section class="lt-board" aria-label="Próxima parada"><div class="lt-empty-board">Nada en curso. Elegí un curso y apretá <b>s</b> para pasarlo a En curso.</div></section>`;
  }
  const b = c.board;
  const tag = `<span class="lt-tag${c.source === 'master.dev' ? ' md' : ''}" style="font-size:12px;padding:2px 8px">${esc(c.source || 'curso')}</span>`;
  const left = (b.left || [])
    .map(
      (/** @type {any} */ r) =>
        `<tr><td>${esc(r.label)}</td><td>${esc(r.text)}</td><td class="v${r.now ? ' now' : ''}">${esc(r.value)}</td></tr>`,
    )
    .join('');
  return `<section class="lt-board" aria-label="Próxima parada: ${esc(c.title)}">
<div class="lt-board-top">
<div class="lt-board-main">
<h1>${esc(c.title)}</h1>
<div class="lt-board-meta">${tag}${esc(b.meta)}</div>
<div class="lt-now">${esc(b.now)}</div>
<div class="lt-arrival">Llegada estimada <b>${esc(b.arrival)}</b>${b.stamp ? ' · último sello ' + esc(b.stamp) : ''}</div>
<div class="lt-actions">
<button class="lt-btn lt-go" data-act="resume">Retomar ↵</button>
<button class="lt-btn" data-act="to">Marcar…</button></div>
</div>
${left ? `<table class="lt-rem"><caption>Lo que falta</caption><tbody>${left}</tbody></table>` : ''}
</div>
${stopLine(c)}
<div class="lt-status">${esc(b.status.replaceAll('✅', '✓'))}</div>
</section>`;
}

/** The lesson stop-line: lesson length = duration; sections as named stretches. */
function stopLine(/** @type {any} */ c) {
  const chapters = c.chapters || [];
  if (!chapters.length) return '';
  let done = 0;
  let pend = 0;
  const spans = [];
  const secs = [];
  for (const ch of chapters) {
    const ls = ch.lessons || [];
    if (!ls.length) {
      spans.push(`<span title="${esc(ch.title)} · sin lecciones" style="flex:${Math.max(ch.dur, 60)} 1 0"></span>`);
    }
    for (const l of ls) {
      const cur = l.num === c.current;
      let cls = l.state === 'done' ? 'd' : '';
      let style = `flex:${Math.max(l.dur, 60)} 1 0`;
      let info = l.state === 'done' ? ' · vista' : '';
      if (l.state === 'done') done++;
      else pend++;
      if (cur) {
        cls = 'c';
        const pct = l.dur > 0 ? Math.max(4, Math.min(100, Math.round((l.pos * 100) / l.dur))) : 4;
        style += `;background:linear-gradient(90deg,#ffd200 ${pct}%,#3a4247 ${pct}%)`;
        info = l.posText ? ` · desde ${l.posText}` : ' · próxima';
      }
      spans.push(`<span class="${cls}" title="${esc(`L${l.num} ${l.title}${l.durText ? ' · ' + l.durText : ''}${info}`)}" style="${style}"></span>`);
    }
    const allDone = ls.length > 0 && ls.every((/** @type {any} */ l) => l.state === 'done');
    const hasCur = ls.some((/** @type {any} */ l) => l.num === c.current);
    const label = allDone ? ch.title : hasCur ? `${ch.title} · faltan ${ch.left}` : `${ch.title} · ${short(ch.dur)}`;
    secs.push(`<span title="${esc(label)}" style="flex:${Math.max(ch.dur, 60)} 1 0">${esc(label)}</span>`);
  }
  const aria = `Lecciones: ${done} vistas${c.current ? `, la ${c.current} es la próxima parada` : ''}, ${pend} pendientes`;
  return `<div class="lt-line" role="img" aria-label="${esc(aria)}">${spans.join('')}</div><div class="lt-secs">${secs.join('')}</div>`;
}

function shelves() {
  const nav = navRows();
  return homeRows()
    .map((/** @type {any} */ r) => {
      const ri = nav.findIndex((/** @type {any} */ n) => n.id === r.id);
      const cards = r.slugs.map((/** @type {string} */ s, /** @type {number} */ i) => cover(s, ri, i)).join('');
      const empty =
        r.id === 'in-progress'
          ? 'Nada en curso. <b>s</b> pasa el seleccionado a En curso.'
          : 'Sin deseos. <b>d</b> pasa el seleccionado a Mis deseos.';
      return `<section aria-label="${esc(r.title)}"><h2 class="lt-h2">${esc(r.title)} <small>${esc(r.note)}</small></h2>${
        cards ? `<div class="lt-shelf">${cards}</div>` : `<div class="lt-none">${S.filter ? 'Nada con ese filtro.' : empty}</div>`
      }</section>`;
    })
    .join('');
}

// Quick wishlist icons: authored strokes, same weight (2px on a 16px grid).
const ICON_PLUS = '<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M8 2.5v11M2.5 8h11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square"/></svg>';
const ICON_CHECK = '<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M2.5 8.5l3.5 3.5 7.5-8" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square"/></svg>';

/** A cover: real image (cover) or the typographic board as fallback. */
function cover(/** @type {string} */ slug, /** @type {number} */ row, /** @type {number} */ col) {
  const c = course(slug);
  if (!c) return '';
  const sel = row === S.row && col === S.col && slug === S.sel;
  const img = c.cover && !S.badCovers.has(c.cover);
  const tag = `<span class="lt-tag${c.source === 'master.dev' ? ' md' : ''}">${esc(c.source || 'curso')}</span>`;
  const rank = c.status === 'wishlist' && c.rank ? `<span class="lt-rk">${c.rank}</span>` : '';
  const bar = c.status === 'in-progress' ? `<span class="lt-bar"><i style="width:${c.progress}%"></i></span>` : '';
  const art = img
    ? `<span class="lt-art img"><img src="${esc(c.cover)}" alt="" data-cover="${esc(c.cover)}">${tag}${rank}${bar}</span><span class="lt-cvt">${esc(c.title)}</span>`
    : `<span class="lt-art">${tag}${rank}<span class="lt-ct">${esc(c.title)}</span>${bar}</span>`;
  const aria = [c.title, c.source, c.a, c.b].filter(Boolean).join(', ');
  let quick = '';
  if (c.status === 'catalog') quick = `<button class="lt-quick" data-quick="wishlist" data-qslug="${esc(slug)}" title="Agregar a Mis deseos (d)" aria-label="Agregar ${esc(c.title)} a Mis deseos">${ICON_PLUS}</button>`;
  else if (c.status === 'wishlist') quick = `<button class="lt-quick on" data-quick="catalog" data-qslug="${esc(slug)}" title="Quitar de Mis deseos: vuelve al Catálogo (c)" aria-label="Quitar ${esc(c.title)} de Mis deseos">${ICON_CHECK}</button>`;
  return `<div class="lt-cvw${sel ? ' sel' : ''}"><button class="lt-cv" data-slug="${esc(slug)}" data-row="${row}" data-col="${col}" data-sel="${sel ? 1 : 0}" aria-label="${esc(aria)}">${art}<span class="lt-meta"><span>${esc(c.a)}</span><b>${esc(c.b)}</b></span>${c.stale ? `<span class="lt-stale">${esc(c.stale)}</span>` : ''}</button>${quick}</div>`;
}

function renderFoot() {
  const c = course(S.sel);
  let m = S.msg;
  if (!m) m = S.v.warn || (S.v.pace ? `ritmo ${S.v.pace} por semana · ${S.v.today}` : `sin ritmo todavía · ${S.v.today}`);
  const keys = 'x una lección · p minuto · u deshacer · d s t b c estado · J K deseo · o Obsidian · r recargar';
  $('foot').innerHTML = `<footer class="lt-foot" aria-live="polite">${
    c ? `<b>${esc(c.title)}</b><span class="d">${esc(c.detail)}</span>` : '<span class="d">Sin selección</span>'
  }<span class="m${S.err ? ' err' : ''}" title="${esc(keys)}">${esc(m)}</span></footer>`;
}

function panelLessons(/** @type {any} */ c) {
  return (c.chapters || []).flatMap((/** @type {any} */ ch) => ch.lessons || []);
}

function renderPanel() {
  const el = $('panel');
  const p = S.panel;
  if (!p) {
    el.innerHTML = '';
    return;
  }
  const c = course(p.slug);
  if (!c) {
    S.panel = null;
    el.innerHTML = '';
    return;
  }
  let i = 0;
  const list = (c.chapters || [])
    .map((/** @type {any} */ ch) => {
      const ls = (ch.lessons || [])
        .map((/** @type {any} */ l) => {
          const idx = i++;
          const cls = ['lt-les', l.state === 'done' ? 'done' : '', l.num === c.current ? 'cur' : '', idx === p.idx ? 'sel' : ''].join(' ');
          const right = l.state === 'done' ? `✓ ${l.date || ''}` : l.state === 'started' ? `${l.posText || '0:00'} / ${l.durText}` : l.durText;
          return `<div class="${cls}" data-les="${idx}" ${idx === p.idx ? 'data-psel="1"' : ''}><span class="n">${l.num}</span><span class="t">${esc(l.title)}</span><span class="r">${esc(right)}</span></div>`;
        })
        .join('');
      return `<div class="lt-chap"><span>${ch.num} · ${esc(ch.title)}</span><span>${esc(short(ch.dur))}</span></div>${ls}`;
    })
    .join('');
  const mode = Object.entries(MODES)
    .map(([k, label]) => {
      const key = Object.keys(MODE_KEY).find((x) => /** @type {any} */ (MODE_KEY)[x] === k);
      return `<button class="lt-mode${k === p.mode ? ' on' : ''}" data-mode="${k}"><span class="lt-key">${key}</span>${label}</button>`;
    })
    .join('');
  const sel = panelLessons(c)[p.idx];
  const foot = p.minute
    ? `Minuto de L${sel.num}<input id="lt-min" placeholder="9:15 o -3:45" autocomplete="off"><span class="lt-key">↵</span>guardar <span class="lt-key">esc</span>volver`
    : `<span class="lt-key">↑ ↓</span>elegir lección <span class="lt-key">↵</span>${MODES[/** @type {keyof MODES} */ (p.mode)].toLowerCase()} <span class="lt-key">esc</span>cerrar`;
  el.innerHTML = `<div class="lt-veil" data-veil="1"><aside class="lt-panel" role="dialog" aria-modal="true" aria-label="${esc(MODES[/** @type {keyof MODES} */ (p.mode)])} · ${esc(c.title)}">
<header><h2>${esc(c.title)}</h2><div class="mode">${mode}</div></header>
<div class="lt-lessons">${list}</div>
<footer>${foot}</footer></aside></div>`;
  const s = el.querySelector('[data-psel="1"]');
  if (s) s.scrollIntoView({ block: 'nearest' });
  if (p.minute) /** @type {HTMLInputElement} */ ($('lt-min')).focus();
}

// ── Actions ─────────────────────────────────────────────────────────────

/** Runs a Go action and reloads with the course it names selected. */
async function act(/** @type {Promise<any>} */ call) {
  S.busy = true;
  try {
    const r = await call;
    S.msg = r.msg;
    S.err = !r.ok;
    await load(r.slug || S.sel);
  } catch (e) {
    S.msg = 'error: ' + e;
    S.err = true;
    render();
  } finally {
    S.busy = false;
  }
}

function say(/** @type {string} */ msg, err = false) {
  S.msg = msg;
  S.err = err;
  renderFoot();
}

function openPanel(/** @type {string} */ slug, /** @type {string} */ mode) {
  const c = course(slug);
  if (!c) return;
  const ls = panelLessons(c);
  if (!ls.length) return say('error: el curso no tiene lecciones', true);
  const idx = Math.max(0, ls.findIndex((/** @type {any} */ l) => l.num === c.current));
  S.panel = { mode, slug, idx, minute: false };
  renderPanel();
}

function confirmPanel() {
  const p = S.panel;
  if (!p) return;
  const l = panelLessons(course(p.slug))[p.idx];
  if (!l) return;
  if (p.mode === 'at' && !p.minute) {
    p.minute = true;
    renderPanel();
    return;
  }
  let at = '';
  if (p.mode === 'at') {
    at = /** @type {HTMLInputElement} */ ($('lt-min')).value.trim();
    if (!at) return;
  }
  S.panel = null;
  renderPanel();
  act(api().Mark(p.slug, l.num, p.mode, at));
}

/** Asks Go whether the course can be removed; opens the confirmation if so. */
async function askRemove(/** @type {string} */ slug) {
  const c = course(slug);
  if (!c) return;
  try {
    const r = await api().CanRemove(slug);
    if (!r.ok) return say(r.msg, true);
  } catch (e) {
    return say('error: ' + e, true);
  }
  S.confirm = { slug, title: c.title };
  renderConfirm();
}

function renderConfirm() {
  const el = $('confirm');
  const c = S.confirm;
  if (!c) {
    el.innerHTML = '';
    return;
  }
  el.innerHTML = `<div class="lt-veil lt-helpveil" data-cveil="1"><div class="lt-helpbox lt-confirm" role="dialog" aria-modal="true" aria-label="Quitar ${esc(c.title)}">
<h2>¿Quitar «${esc(c.title)}» del Catálogo?</h2>
<p>La nota va a la carpeta .trash del vault. No se borra: la podés recuperar buscándola en esa carpeta con el explorador de archivos (está oculta, no aparece en Obsidian).</p>
<div class="lt-actions"><button class="lt-btn" id="lt-cancel" data-confirm="no">Cancelar <span class="lt-key">esc</span></button><button class="lt-btn" data-confirm="yes">Quitar <span class="lt-key">s</span></button></div>
</div></div>`;
  $('lt-cancel').focus();
}

function closeConfirm(/** @type {boolean} */ yes) {
  const c = S.confirm;
  S.confirm = null;
  renderConfirm();
  if (!c) return;
  if (yes) act(api().Remove(c.slug));
  else say('cancelado');
}

function setTab(/** @type {string} */ id) {
  if (S.tab === id) return;
  S.tab = id;
  S.row = 0;
  S.col = 0;
  S.sel = '';
  fixSel();
  render();
}

function select(/** @type {number} */ row, /** @type {number} */ col) {
  const rows = navRows();
  if (!rows.length) return;
  S.row = Math.max(0, Math.min(row, rows.length - 1));
  S.col = Math.max(0, Math.min(col, rows[S.row].slugs.length - 1));
  S.sel = rows[S.row].slugs[S.col];
  fixSel();
  renderMain(true);
  renderFoot();
}

/** Covers per line in the list grid (for ↑/↓). */
function gridColumns() {
  const cards = [...document.querySelectorAll('.lt-grid .lt-cvw')];
  if (!cards.length) return 1;
  const top = /** @type {HTMLElement} */ (cards[0]).offsetTop;
  return Math.max(1, cards.filter((c) => /** @type {HTMLElement} */ (c).offsetTop === top).length);
}

function move(/** @type {number} */ dr, /** @type {number} */ dc) {
  if (S.tab !== 'inicio' && dr) {
    select(0, S.col + dr * gridColumns());
    return;
  }
  select(S.row + dr, S.col + dc);
}

function startPrompt(/** @type {'add' | 'search'} */ kind) {
  S.prompt = { kind };
  renderTop();
}

function endPrompt() {
  S.prompt = null;
  renderTop();
}

// ── Keyboard and mouse ──────────────────────────────────────────────────

function onPanelKey(/** @type {KeyboardEvent} */ e) {
  const p = /** @type {any} */ (S.panel);
  const n = panelLessons(course(p.slug)).length;
  const k = e.key;
  if (p.minute) {
    if (k === 'Enter') confirmPanel();
    else if (k === 'Escape') {
      p.minute = false;
      renderPanel();
    } else return;
    e.preventDefault();
    return;
  }
  if (k === 'ArrowDown' || k === 'j') p.idx = Math.min(n - 1, p.idx + 1);
  else if (k === 'ArrowUp' || k === 'k') p.idx = Math.max(0, p.idx - 1);
  else if (k === 'PageDown') p.idx = Math.min(n - 1, p.idx + 10);
  else if (k === 'PageUp') p.idx = Math.max(0, p.idx - 10);
  else if (k === 'Home') p.idx = 0;
  else if (k === 'End') p.idx = n - 1;
  else if (k === 'Enter') return void (e.preventDefault(), confirmPanel());
  else if (k === 'Escape') S.panel = null;
  else if (k in MODE_KEY) p.mode = /** @type {any} */ (MODE_KEY)[k];
  else return;
  e.preventDefault();
  renderPanel();
}

function onKey(/** @type {KeyboardEvent} */ e) {
  if (!S.v || e.ctrlKey || e.metaKey || e.altKey) return;
  if (S.confirm) {
    // Enter is left to the focused button (starts on Cancelar).
    if (e.key === 's') closeConfirm(true);
    else if (e.key === 'Escape' || e.key === 'n') closeConfirm(false);
    else if (e.key === 'Tab' || e.key === 'Enter' || e.key === ' ') return;
    e.preventDefault();
    return;
  }
  if (S.help) {
    if (e.key === 'Escape' || e.key === '?') {
      e.preventDefault();
      toggleHelp();
    }
    return;
  }
  if (S.panel) return onPanelKey(e);
  const t = /** @type {HTMLElement} */ (e.target);
  if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA')) return;
  if (S.busy) return;
  const k = e.key;
  const slug = S.sel;
  if (k >= '1' && k <= '6') setTab(S.v.tabs[Number(k) - 1].id);
  else if (k === 'ArrowRight' || k === 'l') move(0, 1);
  else if (k === 'ArrowLeft' || k === 'h') move(0, -1);
  else if (k === 'ArrowDown' || k === 'j') move(1, 0);
  else if (k === 'ArrowUp' || k === 'k') move(-1, 0);
  else if (k === '?') toggleHelp();
  else if (k === '/') startPrompt('search');
  else if (k === 'a') startPrompt('add');
  else if (k === 'Escape') {
    if (!S.filter) return;
    S.filter = '';
    fixSel();
    render();
  } else if (k === 'r') {
    S.msg = 'recargado';
    S.err = false;
    load();
  } else if (!slug) return;
  else if (k === 'Enter') act(api().Resume(slug, 0));
  else if (k in MODE_KEY) openPanel(slug, /** @type {any} */ (MODE_KEY)[k]);
  else if (k in STATUS_KEY) act(api().SetStatus(slug, /** @type {any} */ (STATUS_KEY)[k]));
  else if (k === 'D') askRemove(slug);
  else if (k === 'J' || k === 'K') act(api().Reorder(slug, k === 'J' ? 1 : -1));
  else if (k === 'o') act(api().OpenObsidian(slug));
  else return;
  e.preventDefault();
}

function onPromptKey(/** @type {KeyboardEvent} */ e) {
  if (!S.prompt || /** @type {HTMLElement} */ (e.target).id !== 'lt-in') return;
  const input = /** @type {HTMLInputElement} */ (e.target);
  if (e.key === 'Escape') {
    if (S.prompt.kind === 'search') {
      S.filter = '';
      fixSel();
      renderMain();
      renderFoot();
    }
    endPrompt();
  } else if (e.key === 'Enter') {
    const val = input.value.trim();
    const kind = S.prompt.kind;
    endPrompt();
    if (kind === 'add' && val) {
      say('importando…');
      S.busy = true;
      const frames = '⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏';
      let tick = 0;
      const poll = setInterval(() => {
        api()
          .AddStage()
          .then((/** @type {string} */ stage) => {
            if (S.busy && stage) say(frames[tick++ % frames.length] + ' ' + stage + '…');
          })
          .catch(() => {});
      }, 200);
      api()
        .Add(val)
        .then((/** @type {any} */ r) => {
          clearInterval(poll);
          S.busy = false;
          if (r.ok) {
            S.tab = 'catalog';
            S.filter = '';
          }
          S.msg = r.msg;
          S.err = !r.ok;
          return load(r.slug);
        })
        .catch((/** @type {any} */ e) => {
          clearInterval(poll);
          S.busy = false;
          S.msg = 'error: ' + (e?.message ?? e);
          S.err = true;
          render();
        });
    } else if (kind === 'search') renderTop();
  } else return;
  e.preventDefault();
  e.stopPropagation();
}

function onInput(/** @type {Event} */ e) {
  if (S.prompt?.kind !== 'search' || /** @type {HTMLElement} */ (e.target).id !== 'lt-in') return;
  S.filter = /** @type {HTMLInputElement} */ (e.target).value;
  S.row = 0;
  S.col = 0;
  S.sel = '';
  fixSel();
  renderMain();
  renderFoot();
}

function onClick(/** @type {MouseEvent} */ e) {
  const t = /** @type {HTMLElement} */ (e.target);
  if (S.confirm) {
    const b = /** @type {HTMLElement | null} */ (t.closest('[data-confirm]'));
    if (b) closeConfirm(b.dataset.confirm === 'yes');
    else if (t.dataset.cveil) closeConfirm(false);
    return;
  }
  const tab = /** @type {HTMLElement | null} */ (t.closest('[data-tab]'));
  if (tab) return setTab(/** @type {string} */ (tab.dataset.tab));
  if (t.closest('[data-help]') || t.dataset.helpveil) return toggleHelp();
  if (S.help) return;
  const q = /** @type {HTMLElement | null} */ (t.closest('[data-quick]'));
  if (q) {
    if (!S.busy) act(api().SetStatus(/** @type {string} */ (q.dataset.qslug), /** @type {string} */ (q.dataset.quick)));
    return;
  }
  const md = /** @type {HTMLElement | null} */ (t.closest('[data-mode]'));
  if (md && S.panel) {
    S.panel.mode = /** @type {string} */ (md.dataset.mode);
    S.panel.minute = false;
    renderPanel();
    return;
  }
  const les = /** @type {HTMLElement | null} */ (t.closest('[data-les]'));
  if (les && S.panel) {
    S.panel.idx = Number(les.dataset.les);
    S.panel.minute = false;
    if (e.detail >= 2) confirmPanel();
    else renderPanel();
    return;
  }
  if (t.dataset.veil) {
    S.panel = null;
    renderPanel();
    return;
  }
  const cv = /** @type {HTMLElement | null} */ (t.closest('[data-slug]'));
  if (cv) {
    select(Number(cv.dataset.row), Number(cv.dataset.col));
    if (e.detail >= 2) act(api().Resume(S.sel, 0));
    return;
  }
  const a = /** @type {HTMLElement | null} */ (t.closest('[data-act]'));
  if (a && S.board && !S.busy) {
    if (a.dataset.act === 'resume') act(api().Resume(S.board, 0));
    else openPanel(S.board, /** @type {string} */ (a.dataset.act));
  }
}

/** A cover image that fails falls back to the typographic cover. */
function onError(/** @type {Event} */ e) {
  const t = /** @type {HTMLElement} */ (e.target);
  if (t.tagName !== 'IMG' || !t.dataset.cover) return;
  S.badCovers.add(t.dataset.cover);
  renderMain();
}

const HELP = [
  ['Moverse', [['← → ↑ ↓', 'moverse entre portadas (también h l k j)'], ['1 … 6', 'pestañas Inicio … Abandonados'], ['/', 'buscar por título o slug'], ['esc', 'borrar el filtro']]],
  ['Retomar y marcar', [['↵', 'retomar: abre la lección actual en el navegador'], ['m', 'marcar hasta acá'], ['x', 'marcar una lección suelta'], ['p', 'guardar minuto (9:15 o -3:45)'], ['u', 'deshacer: la lección vuelve a pendiente']]],
  ['Panel de lecciones', [['↑ ↓', 'elegir lección'], ['m x p u', 'cambiar la acción'], ['↵', 'confirmar'], ['esc', 'cerrar']]],
  ['Estados', [['d', 'a Mis deseos (o + sobre la portada)'], ['c', 'al Catálogo (o ✓ sobre la portada)'], ['s', 'a En curso'], ['t', 'a Terminados'], ['b', 'a Abandonados'], ['J K', 'bajar / subir en Mis deseos'], ['D', 'quitar del Catálogo (solo si nunca lo empezaste; va a la papelera de Obsidian)']]],
  ['Otros', [['a', 'agregar un curso por URL de master.dev'], ['o', 'abrir la nota en Obsidian'], ['r', 'recargar (también al volver a la ventana)'], ['?', 'esta ayuda']]],
];

function toggleHelp() {
  S.help = !S.help;
  const el = $('help');
  if (!S.help) {
    el.innerHTML = '';
    return;
  }
  const groups = HELP.map(
    ([title, rows]) =>
      `<section><h3>${title}</h3>${/** @type {string[][]} */ (rows).map(([k, d]) => `<div class="row"><span class="k">${k.split(' ').map((x) => `<span class="lt-key">${esc(x)}</span>`).join('')}</span><span>${esc(d)}</span></div>`).join('')}</section>`,
  ).join('');
  el.innerHTML = `<div class="lt-veil lt-helpveil" data-helpveil="1"><div class="lt-helpbox" role="dialog" aria-modal="true" aria-label="Atajos de teclado"><header><h2>Atajos</h2><span><span class="lt-key">esc</span>cerrar</span></header><div class="groups">${groups}</div></div></div>`;
}

function boot() {
  $('app').innerHTML = '<div class="lt"><div id="top"></div><div id="main"></div><div class="lt-spacer"></div><div id="foot"></div></div><div id="panel"></div><div id="help"></div><div id="confirm"></div>';
  document.addEventListener('keydown', onPromptKey, true);
  document.addEventListener('keydown', onKey);
  document.addEventListener('input', onInput);
  document.addEventListener('click', onClick);
  document.addEventListener('error', onError, true);
  // Reload when the window gets the focus back (e.g. after Chrome).
  window.addEventListener('focus', () => {
    if (!S.v || S.prompt || S.panel || S.confirm || S.busy) return;
    S.msg = '';
    S.err = false;
    load();
  });
  load().catch((e) => {
    $('app').textContent = 'error: ' + e;
  });
}

// window.go is injected by Wails; wait for it.
(function wait(tries) {
  if (/** @type {any} */ (window).go?.desktop?.App) boot();
  else if (tries > 0) setTimeout(() => wait(tries - 1), 50);
  else document.body.textContent = 'error: no está el puente con Go (window.go)';
})(100);
