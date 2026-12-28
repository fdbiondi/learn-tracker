# Surface: Learning Tracker design mockup (desktop + TUI + extension popup)

Mode: operate. Audience: one engineer, keyboard-first, Linux. Job: resume where they left off, plan next courses, add a course by URL, review pace.
Constraints: no gamification, low density, not generic SaaS, fully keyboard operable. Lists: En curso, Mis deseos (ranked), Catálogo, Terminados, Abandonados.

## Direction contract

THESIS: What to study next reads like a railway timetable: the current course is the next stop, the wishlist is upcoming departures with arrival estimates from the user's own pace. Refuses the progress-bar-card dashboard.
OWN-WORLD: Swiss rail signage. Warm off-white ground #f4f4f1, board black #14181c, signal yellow #ffd200 for "now", rail red #e2231a only for the app mark and master.dev platform tag, grey #6b7378. Barlow / Barlow Condensed, tabular figures. 1px rules, square-ish 4px radii, no shadows.
STORY: User sees the next stop (course, lesson, minute), presses Enter to resume; scans departures and arrivals; reorders wishes with J/K; adds a URL with a.
FIRST VIEWPORT: Left rail nav with counts and key hints; main: dark board panel with "Próxima parada", course title in condensed 38px, stop line of lessons (done white, current yellow), resume button; below a timetable table of in-progress + ranked wishes with Fuente, Avance, Restante, Llegada.
FORM: chosen = Impeccable's pick (grounded candidate 1, railway timetable). seed:9b195e57f381d877
SIGNATURE: the lesson stop-line (stations = lessons, sections as named stretches) and computed arrival times.
FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance

## Update 2026-12-10: main view

The desktop main view was replaced by a Netflix-style home, structure "Cartelera ancha" (wide board with a resume panel and a Lección/Capítulo/Curso remaining-time table, then shelves of course covers: En curso, Mis deseos ranked, Catálogo by topic). The world above is unchanged. The FIRST VIEWPORT block above describes the previous main view; the current contract lives in `.impeccable/surfaces/canvas-main-dc-html.md`.
