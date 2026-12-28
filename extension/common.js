// @ts-check
// Shared by the service worker and the popup (ES modules).

export const HOST = 'dev.fdbiondi.learn';

/**
 * @typedef {{date: string, start: string}} Session
 * @typedef {{
 *   tabId: number, courseUrl: string, date: string, start: string,
 *   lessonUrl: string|null, posSec: number, played: number, finished: boolean, prompted: boolean,
 *   pending: {lessonUrl: string, label: string}|null
 * }} SessionState
 * @typedef {{courseUrl: string|null, lessonUrl: string|null, posSec: number,
 *   durSec: number, ended: boolean, title: string}} TabState
 */

/**
 * Sends one request to the native host (protocol v1).
 * @param {Record<string, any>} req
 * @returns {Promise<any>} the response; throws if the host fails or answers ok:false.
 */
export async function host(req) {
  const resp = await chrome.runtime.sendNativeMessage(HOST, { v: 1, ...req });
  if (!resp || !resp.ok) throw new Error(resp?.error || 'el host no respondió');
  return resp;
}

/** @param {string|null|undefined} url */
export const isYouTube = (url) => !!url && /^https:\/\/(www\.|m\.)?youtube\.com\//.test(url);

/**
 * Same lesson? master.dev compares paths; YouTube lessons differ only in
 * the query (v, t) and the content script reports the exact lesson URL.
 * @param {string} a @param {string} b
 */
export function sameLesson(a, b) {
  if (isYouTube(a) || isYouTube(b)) return a === b;
  return new URL(a).pathname.replace(/\/$/, '') === new URL(b).pathname.replace(/\/$/, '');
}

/** @param {Date} d */
export const isoDate = (d) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
/** @param {Date} d */
export const clock = (d) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;
/** @param {number} n */
const pad = (n) => String(n).padStart(2, '0');

/** @returns {Promise<SessionState|null>} */
export async function getSession() {
  const { session } = await chrome.storage.local.get('session');
  return session || null;
}

/** @param {SessionState|null} s */
export async function setSession(s) {
  if (s) await chrome.storage.local.set({ session: s });
  else await chrome.storage.local.remove('session');
  await chrome.action.setBadgeText({ text: s ? (s.pending ? '?' : '●') : '' });
  if (s) await chrome.action.setBadgeBackgroundColor({ color: s.pending ? '#e2231a' : '#ffd200' });
}

/** "m:ss" / "h:mm:ss" from seconds. @param {number} sec */
export function fmt(sec) {
  sec = Math.max(0, Math.floor(sec));
  const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60), s = sec % 60;
  return h ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`;
}

/**
 * Parses "9:15" (elapsed) or "-3:45" (left, needs durSec) into elapsed seconds.
 * @param {string} text @param {number} durSec
 * @returns {number|null} null if empty; throws if invalid.
 */
export function parsePosition(text, durSec) {
  text = text.trim();
  if (!text) return null;
  const neg = text.startsWith('-');
  const m = /^(?:(\d+):)?(\d{1,2}):(\d{2})$/.exec(neg ? text.slice(1) : text);
  if (!m || +m[3] > 59 || (m[1] && +m[2] > 59)) throw new Error(`minuto inválido: ${text}`);
  const sec = (+(m[1] || 0)) * 3600 + +m[2] * 60 + +m[3];
  if (!neg) return sec;
  if (!(durSec > 0)) throw new Error('la lección no tiene duración: usá el minuto transcurrido');
  if (sec > durSec) throw new Error('el restante supera la duración');
  return durSec - sec;
}
