---
name: Learning Tracker
description: A personal course tracker that reads like a Swiss railway departure board.
colors:
  ground: "#f4f4f1"
  board: "#14181c"
  signal-yellow: "#ffd200"
  signal-yellow-hover: "#ffdf4d"
  rail-red: "#e2231a"
  ink: "#14181c"
  ink-secondary: "#5d656a"
  ink-detail: "#3c4246"
  on-board: "#f4f4f1"
  on-board-secondary: "#a9b1b5"
  on-board-status: "#d4d9db"
  rank-numeral: "#7d868b"
  rule-light: "#d6d7d2"
  rule-key: "#c4c6c0"
  rule-board: "#2d3439"
  track-pending: "#3a4247"
  stroke-board: "#4a5358"
  tag-neutral: "#e4e4de"
  scrollbar: "#9ea5a9"
typography:
  display:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "56px"
    fontWeight: 700
    lineHeight: 0.95
  headline:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "34px"
    fontWeight: 700
  figure:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "30px"
    fontWeight: 600
    lineHeight: 1
    fontFeature: "tnum"
  now-line:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "27px"
    fontWeight: 600
  cover-title:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "26px"
    fontWeight: 700
    lineHeight: 1.02
  title:
    fontFamily: "Barlow Condensed, sans-serif"
    fontSize: "22px"
    fontWeight: 700
  body:
    fontFamily: "Barlow, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: 1.4
    fontFeature: "tnum"
  label:
    fontFamily: "Barlow, sans-serif"
    fontSize: "13px"
    fontWeight: 500
  tag:
    fontFamily: "Barlow, sans-serif"
    fontSize: "11px"
    fontWeight: 600
  terminal:
    fontFamily: "JetBrains Mono, monospace"
    fontSize: "14px"
    fontWeight: 400
rounded:
  key: "3px"
  sm: "4px"
spacing:
  xs: "8px"
  sm: "16px"
  md: "20px"
  lg: "30px"
  page: "40px"
components:
  button-primary:
    backgroundColor: "{colors.signal-yellow}"
    textColor: "{colors.board}"
    rounded: "{rounded.sm}"
    padding: "0 16px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.signal-yellow-hover}"
  button-board:
    backgroundColor: "{colors.board}"
    textColor: "{colors.on-board}"
    rounded: "{rounded.sm}"
    padding: "0 16px"
    height: "44px"
  tag-master:
    backgroundColor: "{colors.rail-red}"
    textColor: "#ffffff"
    rounded: "{rounded.key}"
    padding: "1px 7px"
  tag-source:
    backgroundColor: "{colors.tag-neutral}"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "1px 7px"
  key-cap:
    backgroundColor: "#ffffff"
    textColor: "{colors.ink}"
    rounded: "{rounded.key}"
    padding: "0 4px"
  cover:
    backgroundColor: "{colors.board}"
    textColor: "{colors.on-board}"
    rounded: "{rounded.sm}"
    padding: "12px 14px 16px"
    width: "254px"
    height: "143px"
  board-panel:
    backgroundColor: "{colors.board}"
    textColor: "{colors.on-board}"
    rounded: "{rounded.sm}"
    padding: "22px 30px 16px"
---

# Design System: Learning Tracker

## Overview

**Creative North Star: "Tablero de salidas" (the departure board)**

What to study next reads like a Swiss railway timetable. The course in progress is the next stop; the wishlist is a list of departures whose dates come from the user's own weekly pace; every lesson is a station on a line. The system borrows the signage world wholesale: a pale platform ground, black departure boards, one signal yellow that always means "now", and condensed lettering that reads at a glance.

Density is low and the voice is factual. Numbers carry the interface (minutes left, departure dates, lesson counts), so they are always tabular and always the largest thing in their row. Nothing is gamified: no streaks, badges or celebrations. Everything is reachable from the keyboard, and the keys are printed on screen as key caps.

The world refuses the generic SaaS dashboard of progress cards and rounded shadows. Surfaces are flat; structure comes from 1px rules, black boards and type scale.

**Key Characteristics:**
- Pale ground, black boards, one signal yellow for "now".
- Barlow Condensed for names and figures, Barlow for UI text, tabular numerals everywhere.
- Flat: 1px rules, 4px radii, no shadows.
- The lesson stop-line: lesson length proportional to duration, sections as named stretches.
- Keyboard first, with visible key caps.

## Colors

A near-monochrome signage palette with one signal color and one brand red, both rationed.

### Primary
- **Signal Yellow** (`signal-yellow`): the single meaning "now". Current lesson on the stop-line, the remaining minutes of the current lesson, the in-progress bar at the foot of a cover, the active tab underline, the focus ring and the selected cover ring, the primary Retomar button, text selection.

### Secondary
- **Rail Red** (`rail-red`): brand only. The square app mark in the top bar and the master.dev source tag. Never a status, never an error.

### Neutral
- **Platform Ground** (`ground`): page background, sticky footer background, the "done" lessons on the stop-line (they read as lit stations on the black board).
- **Board Black** (`board`): departure boards (resume panel, covers) and primary text on the ground (`ink`).
- **Platform Grey** (`ink-secondary`): secondary text on the ground (meta lines, counts, notes). 4.5:1+ on the ground; the older #6b7378 fails AA there and is not used on light surfaces.
- **Board Grey** (`on-board-secondary`): secondary text on boards; `on-board-status` for the status line.
- **Rank Grey** (`rank-numeral`): the large wish rank numerals on covers.
- **Track Grey** (`track-pending`): pending lessons and the empty part of progress rails.
- **Rules**: `rule-light` for 1px rules on the ground, `rule-board` for rows inside a board, `stroke-board` for ghost buttons and section rules on a board, `rule-key` for key-cap borders.

### Named Rules
**The One Signal Rule.** Yellow means "now" and nothing else. If an element is not the current lesson, the current focus or the primary resume action, it is not yellow.

**The Red Is The Brand Rule.** Rail red appears only on the app mark and the master.dev tag.

## Typography

**Display Font:** Barlow Condensed (fallback sans-serif)
**Body Font:** Barlow (fallback sans-serif)
**Label/Mono Font:** JetBrains Mono, TUI only

**Character:** a DIN-like signage pairing: the condensed cut names courses and states figures like a timetable; the regular cut handles controls and running text.

### Hierarchy
- **Display** (700, 56px, 0.95): the resumed course title on the resume board.
- **Headline** (700, 34px): list tab page titles.
- **Figure** (600, 30px, tabular): the remaining-time column (lesson, chapter, course).
- **Now line** (600, 27px): current lesson and minute, in signal yellow.
- **Cover title** (700, 26px, 1.02, balanced): course names on covers.
- **Title** (700, 22px): shelf headings.
- **Body** (400, 15px, 1.4, tabular): UI text and buttons (buttons 600).
- **Label** (500, 13px): counts, key hints, meta lines, captions.
- **Tag** (600, 11px): source tags on covers (12px on the resume board).

### Named Rules
**The Timetable Figures Rule.** Every number is tabular (`font-variant-numeric: tabular-nums`) so minutes and dates line up down a column.

## Layout

Single column desktop window, 40px page gutters. A top bar (brand, list tabs with counts, key hints) over a full-width resume board, then horizontal shelves of 254×143 covers with 16px gaps and x-scroll snapping; catalog shelves are grouped by topic. A sticky footer shows the selected cover's detail on one line. List tabs replace the shelves with a wrapping grid of the same covers.

The resume board is two flexible columns (resume column ≥380px, remaining-time table 400–480px) that sit side by side from about 1000px wide; the stop-line spans the full board width underneath. Vertical rhythm: 18–20px between board and shelves, 20px between shelves, 8px between a shelf heading and its covers. The selected cover scrolls into view with room for the sticky footer (`scroll-padding-bottom: 64px`).

## Elevation & Depth

Flat by construction: no shadows anywhere. Depth comes from tone (black boards on a pale ground) and 1px rules. The only motion is a 2px lift of a cover on hover (180ms, `cubic-bezier(.16,1,.3,1)`), removed under `prefers-reduced-motion`.

### Named Rules
**The Signage Is Flat Rule.** Boards are painted, not raised. Separation is a rule line or a tone change, never a shadow.

## Shapes

Square-ish: 4px radius on boards, covers and buttons; 3px on tags and key caps; 2px on stop-line segments and the app mark. Borders are 1px. The progress rail at the foot of a cover is a 5px full-width band, not a side stripe.

## Components

### Buttons
- **Shape:** 4px radius, 44px minimum height, 16px side padding, Barlow 600 15px.
- **Primary (Retomar ↵):** signal yellow fill, board-black text, 700 weight; hover lightens to `signal-yellow-hover`.
- **Board ghost (Marcar hasta acá, Marcar una lección):** transparent on the board, 1px `stroke-board` border, ground-colored text; hover brightens the border to board grey.
- **Focus:** 2px signal-yellow outline, 2px offset, on every focusable element.

### Chips (source tags)
- **master.dev:** rail red fill, white text. **Others** (YouTube, libro, codecrafters, local): `tag-neutral` fill, ink text. 11px 600, 3px radius, top-left of the cover.

### Cards / Containers (covers)
- **Corner Style:** 4px. **Background:** board black. **Border:** none. **Internal Padding:** 12px 14px 16px.
- Contents: source tag top-left, rank numeral top-right on wishes (52px condensed, rank grey), course title bottom-left, optional 5px progress rail at the foot (track grey with signal-yellow fill).
- Below the cover, a meta line: secondary left (lesson and %, teacher and length), bold right (time left or departure date).
- Selected: 2px signal-yellow outline, 3px offset. Real course image replaces the board fill when one exists; the typographic board is the fallback.

### Navigation
- Text tabs in Barlow 500 15px, platform grey, count in 13px after the label. Current tab: ink, 600, 3px signal-yellow underline. Key hints on the right as key caps (white, 1px `rule-key` border, 3px radius) followed by a lowercase action.

### Resume board (signature)
Board black panel: course title (display), source tag + teacher + totals, the now line in yellow, arrival estimate, the three buttons; on the right a "Lo que falta" table with Lección / Capítulo / Curso and their figures (lesson figure in yellow); underneath, the stop-line and a status line of the last recorded session.

### Lesson stop-line (signature)
One segment per lesson, flex-grown by its duration, 3px gaps. Done = ground color, current = 14px tall with a yellow partial fill up to the position, pending = track grey, 8px tall. Section names sit under 1px rules spanning their lessons.

## Do's and Don'ts

### Do:
- **Do** keep yellow for "now": current lesson, focus, the primary resume action.
- **Do** set every number in tabular figures and give remaining time the largest type in its row.
- **Do** print the keyboard shortcut next to the action it triggers, as a key cap.
- **Do** keep nothing hidden: done lessons stay visible on the stop-line, dropped courses keep their progress.
- **Do** label synthetic demo data on screen.

### Don't:
- **Don't** add shadows, glows or raised cards; the world is flat signage.
- **Don't** use rail red for status, warnings or errors.
- **Don't** gamify: no streaks, badges, confetti or progress rings.
- **Don't** put a label above a heading (eyebrow); the source tag and meta line go under the course title.
- **Don't** use #6b7378 for text on the light ground (fails AA); use platform grey (#5d656a).
