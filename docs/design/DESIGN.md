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

<!-- impeccable:design-map -->
Name: Learning Tracker
Colors: primary: signal-yellow #ffd200; secondary: rail-red #e2231a; neutral: ground #f4f4f1; primary: signal-yellow-hover #ffdf4d; neutral: board #14181c; neutral: ink #14181c (+13 more in the sidecar)
Fonts: Barlow Condensed (display, headline, figure, now-line, cover-title, title); Barlow (body, label, tag); JetBrains Mono (terminal)
Spacing: xs 8px, sm 16px, md 20px, lg 30px, page 40px
Radius: key 3px, sm 4px
North Star: "Tablero de salidas" (the departure board)
Rules:
- The One Signal Rule. Yellow means "now" and nothing else.
- The Red Is The Brand Rule. Rail red appears only on the app mark and the master.dev tag.
- The Timetable Figures Rule. Every number is tabular (`font-variant-numeric: tabular-nums`) so minutes and dates line up down a column.
- The Signage Is Flat Rule. Boards are painted, not raised.
Don't:
- Don't add shadows, glows or raised cards; the world is flat signage.
- Don't use rail red for status, warnings or errors.
- Don't gamify: no streaks, badges, confetti or progress rings.
- Don't put a label above a heading (eyebrow); the source tag and meta line go under the course title.
- Don't use #6b7378 for text on the light ground (fails AA); use platform grey (#5d656a).
Do:
- Do keep yellow for "now": current lesson, focus, the primary resume action.
- Do set every number in tabular figures and give remaining time the largest type in its row.
- Do print the keyboard shortcut next to the action it triggers, as a key cap.
- Do keep nothing hidden: done lessons stay visible on the stop-line, dropped courses keep their progress.
- Do label synthetic demo data on screen.
Full: .impeccable/design-full.md (read a section when you need its detail)
