# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

(Mockup rendered as web. The real product is a desktop app + TUI + CLI + Chrome extension, in Go.)

## Stack

Mockup is static HTML/CSS. Real app: Go (cobra CLI + bubbletea TUI + Wails desktop with a web UI). Decided 2026-12-10.

## Users

One person: a software engineer with 10 years of experience who learns continuously through video courses (master.dev, YouTube, downloaded courses), books and hands-on practice projects. Uses Linux (Manjaro), lives in the terminal and in Obsidian, keyboard-driven.

## Product Purpose

Personal Learning Tracker. Track progress through courses lesson by lesson (including the minute inside a lesson where they stopped), and manage which courses to take next. Success: opening the app answers "where did I leave off and what is next" in seconds, and planning the next courses takes no friction.

## Positioning

Local-first, Obsidian-native: each course is a markdown note with frontmatter in the user's vault (`4 Resources/Learning/Courses/`), so Obsidian Bases, AI agents and git can read it. Progress is recorded on this machine while studying (the master.dev account is shared, so the site's own progress is not trusted and not read).

## Operating Context

- Uses: before studying (resume: course, lesson, minute), weekly planning (order upcoming courses), adding a new course (paste URL, import structure), reviewing progress (hours per week, remaining time, ETA).
- Lists:
  - Catálogo: general list of courses registered as possible, not yet decided (Netflix-like browse).
  - Mis deseos: the next ones the user wants to take, ordered by priority.
  - En curso: currently being taken.
  - Terminados / Abandonados.
- Chrome extension on master.dev: tracking toggle, detects video end, "mark up to here" popup with lesson list and current minute. Writes through Chrome Native Messaging (no long-running local server).
- Currently tracked by hand in an Obsidian Kanban (`0 Inbox/_0_Everyday_Kanban.md`) with notes like "lesson - permissions (-3:45)".

## Capabilities and Constraints

- Course metadata: source, URL, teacher, chapters, lessons, total duration, per-lesson duration, status, priority, current lesson + position, started/finished dates, tags.
- Desktop: full window dashboard. Also TUI and CLI sharing one core.
- Must be fully keyboard operable.
- Remaining time is shown per lesson, per chapter and for the whole course. Position can be entered as elapsed (9:15) or remaining (-3:45).
- Progress can be marked live (extension, auto-mark on video end, configurable), "up to here", or for a single isolated lesson.
- Desktop main view is Netflix-style (decided 2026-12-10): resume hero on top, then rows of course covers: En curso, Mis deseos (ranked), Catálogo split by topic. Covers: real course image (og:image / thumbnail) with a generated typographic fallback.
- YouTube/local/books adapters come later.

## Evidence on Hand

Real courses from the user's history: master.dev "Claude Code" (Lydia Hallie, 4 sections, 16 lessons), master.dev Kubernetes course, Rust practice (codecrafters shell). Any other course data in mockups is synthetic and must be labeled.

## Product Principles

1. Resume first: where I left off is always the first thing visible.
2. Calm, not gamified: no streaks, badges, points or confetti.
3. Low density: few numbers, only the ones that drive a decision.
4. Keyboard first, everything reachable without a mouse.
5. The vault is the source of truth; the app never hides data from Obsidian.
