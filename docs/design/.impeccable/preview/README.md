# Local preview of the canvas boards

`support.js` here is a minimal shim, written in the 2026-12-10 session, that renders a `.dc.html` board outside the claude.ai canvas (it is NOT the real DC runtime: it handles `{{holes}}`, `<sc-for>`, `<sc-if>`, `<helmet>`, `onX` handlers, `setState` and `componentDidMount`).

Usage (screenshots for review):

```sh
mkdir -p /tmp/dc-prev && cp support.js /tmp/dc-prev/ && cp ../../canvas/Main.dc.html /tmp/dc-prev/main.html
cd /tmp/dc-prev && ~/.claude/skills/impeccable/scripts/impeccable shot main.html --viewport 1440x900,1024x768 --out shots
```

Captures from 2026-12-10 are in `../review/`. Interaction must still be checked with Play in the real canvas.
