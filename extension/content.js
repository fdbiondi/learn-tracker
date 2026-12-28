// @ts-check
// Content script on master.dev/courses/*. Reads ONLY the structure of the
// player (chapters, lessons, durations, URLs) and the <video> position.
// It never reads the site's progress (the account is shared: section 4).
(() => {
  const COURSE = /^\/courses\/([a-z0-9][a-z0-9-]*)\/(?:([^/]+)\/)?$/;

  /** @param {Element|null|undefined} el */
  const text = (el) => (el?.textContent || '').replace(/\s+/g, ' ').trim();

  /** "01:53:36" → seconds. @param {string} s */
  const hms = (s) => s.split(':').reduce((acc, p) => acc * 60 + +p, 0);

  /** "1h 11m 19s" / "20s" → seconds (-1 if unknown). @param {string} s */
  function words(s) {
    const m = /^(?:(\d+)h)?\s*(?:(\d+)m)?\s*(?:(\d+)s)?$/.exec(s.trim());
    if (!s.trim() || !m) return -1;
    return (+(m[1] || 0)) * 3600 + (+(m[2] || 0)) * 60 + +(m[3] || 0);
  }

  /** "00:16:09 - 00:25:22" → duration in seconds (end − start). @param {string} s */
  function range(s) {
    const m = /(\d+:\d{2}:\d{2})\s*-\s*(\d+:\d{2}:\d{2})/.exec(s);
    return m ? hms(m[2]) - hms(m[1]) : -1;
  }

  function where() {
    const m = COURSE.exec(location.pathname);
    if (!m) return { courseUrl: null, lessonUrl: null };
    const courseUrl = `${location.origin}/courses/${m[1]}/`;
    return { courseUrl, lessonUrl: m[2] ? `${courseUrl}${m[2]}/` : null };
  }

  /** Structure of the "Lessons" sidebar (for import). */
  function readCourse() {
    const list = document.querySelector('ul[data-lessons-list]');
    if (!list) return null;
    /** @type {{title: string, dur_sec: number, lessons: {title: string, url: string, dur_sec: number}[]}[]} */
    const chapters = [];
    let cur = null;
    for (const li of Array.from(list.children)) {
      if (li.matches('li.lesson-group')) {
        cur = { title: text(li.querySelector('.title-text')), dur_sec: words(text(li.querySelector('.lesson-group-duration'))), lessons: [] };
        chapters.push(cur);
      } else if (li.matches('li.lesson')) {
        const a = li.querySelector('a[data-lesson-link][href]');
        if (!a) continue;
        if (!cur) chapters.push((cur = { title: '', dur_sec: -1, lessons: [] }));
        cur.lessons.push({
          title: text(a.querySelector('.title-text')),
          url: new URL(a.getAttribute('href') || '', location.origin).href.split(/[?#]/)[0],
          dur_sec: range(text(a.querySelector('[data-timestamp]'))),
        });
      }
    }
    const meta = (p) => document.querySelector(`meta[property="${p}"]`)?.getAttribute('content') || '';
    return {
      url: where().courseUrl,
      title: text(document.querySelector('.FMPlayer2-CourseTitle')),
      teacher: Array.from(document.querySelectorAll('.instructor-details h2')).map(text).filter(Boolean).join(', '),
      cover: meta('og:image'),
      chapters,
    };
  }

  /** Title of the lesson being watched, from the sidebar link to this URL. */
  function lessonTitle(lessonUrl) {
    if (!lessonUrl) return '';
    const path = new URL(lessonUrl).pathname;
    return text(document.querySelector(`a[data-lesson-link][href="${path}"] .title-text`));
  }

  function state() {
    const w = where();
    const v = document.querySelector('video');
    return {
      ...w,
      posSec: v ? v.currentTime : 0,
      durSec: v && isFinite(v.duration) ? v.duration : 0,
      ended: !!v?.ended,
      title: lessonTitle(w.lessonUrl),
    };
  }

  chrome.runtime.onMessage.addListener((msg, _sender, reply) => {
    if (msg.type === 'state') reply(state());
    else if (msg.type === 'readCourse') reply(readCourse());
  });

  // Ticks to the service worker; it ignores them unless this tab has the
  // active session. A stale context (extension reloaded) stops the timer.
  const timer = setInterval(() => {
    if (!chrome.runtime?.id) return clearInterval(timer);
    chrome.runtime.sendMessage({ type: 'tick', state: state() }).catch(() => {});
  }, 2000);
})();
