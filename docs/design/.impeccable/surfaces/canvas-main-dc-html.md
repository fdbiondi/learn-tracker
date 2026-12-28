---
version: 1
slug: "canvas-main-dc-html"
primary_target: "canvas/Main.dc.html"
related_targets: []
---

# Surface: Learning Tracker desktop main view (Netflix-style, D2)

Mode: operate. One engineer, keyboard-first, Linux. Jobs on open: resume (course, lesson, minute), scan what is in progress, pick and rank next courses, browse catalog by topic.
Confirmed answers (2026-12-10): hero = Retomar; covers = real course image with typographic fallback; rows = En curso, Mis deseos (ranked), Catálogo por tema. Must show remaining time for lesson, chapter and whole course. Terminados/Abandonados live in the top tabs, not as rows.
Constraints: keep the approved "Tablero de salidas" world; no gamification; low density; not generic SaaS; fully keyboard operable (arrows move across covers, ↵ resume, m mark up to here, l mark a single lesson, J/K reorder wishes, a add URL, / search).

## Direction contract

THESIS: A streaming-style home where the next stop is a departure board: resume dominates, then shelves of course covers you move through with the keyboard. Refuses the progress-card dashboard and the sidebar-plus-table layout of the previous main view.
OWN-WORLD: Swiss rail signage. Ground #f4f4f1, board black #14181c, signal yellow #ffd200 only for "now" (current lesson, focus ring, current tab underline), rail red #e2231a only for the app mark and the master.dev tag, greys #6b7378/#5d656a. Barlow + Barlow Condensed, tabular figures. 1px rules, 4px radii, no shadows. Typographic fallback covers are small boards: condensed title, source tag, yellow progress rail at the foot.
STORY: User opens the app, reads course, lesson and minute plus what is left of lesson, chapter and course, presses ↵ to resume. Arrows move into the shelves; J/K reranks a wish in place; / filters; a pastes a URL.
FIRST VIEWPORT: Top bar (brand, tabs Inicio/En curso/Mis deseos/Catálogo/Terminados/Abandonados with counts, key hints). Full-width board: left title 56px condensed, teacher/length/arrival line, current lesson in yellow, buttons Retomar ↵ (primary), Marcar hasta acá, Marcar una lección; right a Tramo/Hasta/Falta table for Lección, Capítulo, Curso; full-width lesson stop-line with named sections. Below: En curso shelf and Mis deseos shelf (rank numerals, departure dates) of 254px covers; Catálogo por tema shelves follow below the fold.
FORM: chosen = dealt structure "Cartelera ancha" (position 2 on the ordered list). seed:1bf92454ab709ea6
SIGNATURE: the lesson stop-line (lesson length = duration, sections as named stretches, current lesson in yellow with partial fill) plus the Falta board and computed departure dates on each wish.
FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
