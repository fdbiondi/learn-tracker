# Learning Tracker — decisiones y plan

> Documento de continuidad. Resume todo lo decidido en las sesiones del 2026-12-09, 2026-12-10 (dos sesiones), 2026-12-11 (tres sesiones), 2026-12-12 (dos sesiones) y 2026-12-13 (madrugada, sesión de YouTube; tarde, hallazgos del dry-run).
> Para retomar en una nueva sesión: usar `CONTINUE.md`.
> Estado (2026-12-13, tarde): diseño cerrado. **F0 validada**. **F1, F2, F3, F4 cerradas**. **YouTube cerrado** (sección 9.7): hallazgos del dry-run resueltos, prueba guiada OK (con un bug de permisos de la extensión corregido en la prueba). 2026-12-24: corregido el error `Unsupported language code: en-US` al importar playlists, registro de `add` fallidos (sección 9.7) y paso a uso real: el vault tiene 28 cursos reales, sin notas de prueba.
> Próxima sesión: a definir por el usuario (pendientes en 9.6).

---

## 1. Contexto y alcance

Idea original: una app para trackear aprendizaje (cursos, libros, progreso general), proyectos personales y tareas pendientes.

### Decisión: separar por objetivo (no una sola app)

| Objetivo | Qué hacemos | Estado |
|---|---|---|
| **Learning Tracker** (cursos, libros, YouTube, wishlist) | App propia (este proyecto) | **Objetivo actual** |
| Proyectos personales / trabajo | Sin app. Estándar `PROGRESO.md` + prompts de continuación por repo (patrón de `~/dev/harness`), notas índice en el vault que enlazan a los repos | Más adelante |
| Tareas / pendientes | Sin app. Plugins Obsidian ya instalados (`obsidian-kanban`, `task-list-kanban`), opcional plugin Tasks | Acordado |

- El vault **no** se mueve a `~/dev`. Cada repo mantiene su `PROGRESO.md`; el vault tiene notas índice (o symlinks).
- Todo converge como **markdown con frontmatter en el vault**, así Obsidian (y agentes de IA) ven todo.

### Objetivo actual (alcance del MVP)

Tracking de progreso de cursos de **master.dev** + listas de qué ver a futuro. YouTube, cursos descargados, libros y proyectos de práctica (rustlings, codecrafters) vienen después.

### Migración pendiente

El tracking de cursos hoy está a mano en el Kanban de Obsidian `0 Inbox/_0_Everyday_Kanban.md` (tarjetas `[Course] - ...`, ej. "Claude FM — lesson - permissions (-3:45)"). Cuando el Learning Tracker funcione, **sacar las tarjetas `[Course]` del Kanban y migrarlas** a notas en `Courses/`. Las tarjetas de Rust Practice / Reading quedan donde están por ahora.

---

## 2. Almacenamiento

- **Fuente de verdad: archivos markdown en el vault de Obsidian.** No SQLite (solo como caché futura para stats, si hace falta).
- Vault: `/home/fdbiondi/Documentos/Obsidian Vault/` (default; **configurable**, ver sección 2b)
- Ubicación de las notas: **`4 Resources/Learning/Courses/`** (confirmado).
- Una nota por curso. Lecciones como checkboxes agrupadas por capítulo.
- **Carpeta única y configurable** (2026-12-10, 2ª sesión): todo lo del tracker vive bajo `<vault_path>/<courses_dir>`: las notas, `Courses.base` y `_templates/course.md`. Nada fuera de esa carpeta, salvo `.obsidian/templates.json` (ver sección 2c).

### Listas / estados (definidos por el usuario)

| Estado (`status`) | Lista en la UI | Significado |
|---|---|---|
| `catalog` | **Catálogo** | Lista general tipo Netflix: cursos registrados que podría hacer, sin decidir todavía |
| `wishlist` | **Mis deseos** | Los próximos que quiero ver, ordenados por `priority` (ranking reordenable) |
| `in-progress` | **En curso** | Los que estoy haciendo ahora |
| `done` | Terminados | |
| `dropped` | Abandonados | Nada se borra; queda con su avance |

Un curso solo cambia de `status`; nunca se mueve de archivo.

### Formato de nota

El formato aprobado está en la **sección 2b** (reemplaza la propuesta inicial del 2026-12-09).

Requisito surgido del Kanban actual: registrar **en qué minuto de la lección quedé** (`current_lesson` + `position`).

En el Kanban la notación es `lesson - permissions (-3:45)` = **tiempo restante**. Decidido (2026-12-10): se puede registrar **cualquiera de los dos** (minuto transcurrido `9:15` o restante `-3:45`). La nota guarda la posición; el restante se calcula. El sistema muestra **tiempo restante de la lección, del capítulo y hasta el final del curso**.

---

## 2b. Formato de nota (D4, aprobado 2026-12-10)

Principios: el **cuerpo** es la verdad de las lecciones (editable a mano en Obsidian); el **frontmatter** tiene metadatos + un **resumen calculado** que la app reescribe en cada escritura (para que Bases pueda filtrar y ordenar, porque Bases no lee el cuerpo). Si edito el cuerpo a mano, `learn sync` (o cualquier lectura) recalcula el resumen. Duraciones en `m:ss` / `h:mm:ss` (el video da la duración exacta).

Archivo: `4 Resources/Learning/Courses/claude-code.md` (slug) con `aliases: [Claude Code]` para que funcionen los `[[wikilinks]]`.

```markdown
---
type: course
source: master.dev
url: https://master.dev/courses/claude-code/
title: Claude Code
aliases: [Claude Code]
teacher: Lydia Hallie
cover: https://...                # imagen para la vista estilo Netflix
status: in-progress               # catalog | wishlist | in-progress | done | dropped
priority:                         # solo en wishlist (1 = próximo)
tags: [ai, tooling]
added: 2026-12-01
started: 2026-12-05
finished:
# ── resumen calculado por la app (no editar a mano) ──
chapters: 4
lessons: 16
done_lessons: 4
duration_min: 231
remaining_min: 179
progress: 22                      # % por tiempo visto, no por cantidad de lecciones
current_lesson: 5                 # última lección tocada
position: "9:15"
lesson_left: "3:45"
last_session: 2026-12-09
---

## 1 · Introduction · 16:00
- [x] 01 [Introduction](https://master.dev/courses/claude-code/introduction/) · 7:00 ✅ 2026-12-05
- [x] 02 [Setup](https://master.dev/courses/claude-code/setup/) · 9:00 ✅ 2026-12-05

## 2 · Permissions, Skills & Hooks · 1:11:00
- [x] 03 [Context y CLAUDE.md](...) · 12:00 ✅ 2026-12-06
- [x] 04 [Slash commands](...) · 11:00 ✅ 2026-12-09
- [/] 05 [Permissions](...) · 13:00 ⏸ 9:15
- [ ] 06 [Skills](...) · 17:00
- [x] 07 [Hooks](...) · 18:00 ✅ 2026-12-08      ← lección suelta (progreso aislado)

## Sesiones
- 2026-12-09 21:12–21:40 · ext · L4 ✅ · L5 → 9:15
- 2026-12-08 · manual · L7 ✅
```

- Estados de lección: `[ ]` pendiente, `[/]` empezada (con `⏸ posición`), `[x]` vista (con `✅ fecha`). `[/]` lo renderizan Obsidian/Tasks.
- Entrada de posición: se acepta `9:15` (transcurrido) o `-3:45` (restante); se guarda transcurrido.
- Restantes que muestra el sistema: lección (`duración − posición`), capítulo y curso (suma de lecciones no vistas − avance parcial).
- Lecciones no contiguas permitidas: "marcar hasta acá" marca todas las anteriores; "marcar lección" marca una sola.
- Sesiones dentro de la nota (`ext` = extensión con registro activo, `manual` = CLI/TUI/UI). Base para ritmo semanal y ETA.
- Configuración fuera del vault: `~/.config/learn/config.toml`. **La ruta del vault es configurable** (`vault_path`, default `/home/fdbiondi/Documentos/Obsidian Vault/`) y también la carpeta de cursos dentro del vault (`courses_dir`, default `4 Resources/Learning/Courses`). Overrides: flag `--vault` y variable `LEARN_VAULT`. Otros: `auto_mark = true`, umbral de "terminado" 90%.

## 2c. Plantilla, `Courses.base` y `learn init` (decidido 2026-12-10, 2ª sesión)

- Config: **`vault_path` + `courses_dir`**, con default (`/home/fdbiondi/Documentos/Obsidian Vault/` y `4 Resources/Learning/Courses`). Overrides `--vault` y `LEARN_VAULT` (sección 2b).
- La plantilla de nota (formato 2b) y `Courses.base` **viven en el código** (Go `embed`).
- Solo **`learn init`** (comando explícito) escribe en la carpeta lo que falte: `<courses_dir>/_templates/course.md`, `<courses_dir>/Courses.base`, y configura `.obsidian/templates.json` con `folder = <courses_dir>/_templates` para que funcione "Insertar plantilla" de Obsidian (`{{title}}`, `{{date}}`). Ningún otro comando crea archivos que no se pidieron.
- Si la plantilla o el `.base` ya existen y difieren de la versión del código: **no los toca**; `learn init --force` los reescribe.
- La app ignora `_templates/` al leer cursos; `Courses.base` la excluye con un filtro.
- Si `.obsidian/templates.json` ya apunta a otra carpeta (Obsidian admite una sola): **no se toca y se muestra un aviso**; `learn init --force` la reescribe (conserva las demás claves del JSON). Decidido 2026-12-11.
- `learn init` falla si el vault no tiene `.obsidian/`. Tiene `--dry-run`.

## 3. Dashboard en Obsidian: Bases

- El vault tiene el plugin core **Bases** activo (`bases: true` en `.obsidian/core-plugins.json`).
- **Bases**: plugin core; archivos `.base` con vistas tabla/tarjetas que filtran notas por frontmatter. Sin código, editable inline.
- **Dataview**: plugin comunitario, lenguaje tipo SQL/JS, solo lectura. No lo usamos.
- Uso: un `Courses.base` con vistas En curso / Mis deseos / Catálogo / Terminados. Sirve para ver cursos sin abrir la app, desde el celular (Obsidian Sync) y para agentes de IA. Es un extra de costo cero, no la pieza central.

---

## 4. Automatización de progreso (master.dev)

### Restricciones (decididas por el usuario)

- La cuenta de master.dev es **compartida**: **NO** leer el progreso del sitio (engaña). El tracking tiene que pasar **en mi máquina mientras hago el curso**.
- **NO** usar la API interna de master.dev.
- Del DOM se lee **solo la estructura** (capítulos, lecciones, duraciones, URLs).
- **Evitar un servidor local corriendo** si es posible.

### Solución elegida

- **Extensión Chrome (MV3)** sobre `master.dev/courses/*`:
  - Toggle **"Registrando esta sesión"**: solo cuenta lo que se mira con el toggle activo.
  - Detecta `ended` del `<video>` (o >90%) y **pregunta** "¿Marco L4 como vista?" (o auto-marca, configurable).
  - Popup **"Marcar hasta acá"**: lista de lecciones, elegir hasta cuál llegué + minuto actual (tomado de `video.currentTime`), botón guardar.
  - Lee la lista de lecciones del DOM (sidebar del player, logueado).
- **Escritura vía Chrome Native Messaging**: Chrome ejecuta el binario recién cuando la extensión manda un mensaje; escribe el `.md` y termina. Sin proceso residente.
  - Alternativa descartada: File System Access API (vuelve a pedir permiso cada sesión).

### Datos verificados de master.dev

- master.dev = ex Frontend Masters. Cursos en `/courses/{slug}/`, primera lección `/courses/{slug}/introduction/`, paths en `/learn/{slug}/`.
- ~~La página pública no muestra el listado de lecciones~~ **Corregido 2026-12-11**: la página pública de un curso **normal** (ej. Kubernetes) sí lista todas las lecciones sin login: "Table of Contents" con `.Course-Lesson-Group` (h3 + `data-group-duration` en segundos exactos) y `.Course-Lesson-List-Item` (`h3.title > a[href]` + `.timestamp` "00:06:48 - 00:15:07"). Hay JSON-LD `@type: Course` (name, author.name, image) y "Topics" (`a[href^=/topics/x/]`). Solo las **landings de cursos gratis** (ej. Claude Code) no tienen lecciones: `.course-item` (`.course-title`, `.course-duration` redondeada "1 hour, 11 minutes"), el último capítulo sin duración propia, `.total-time-duration`, título en `<h1>` "Free … Course", docente en `.instructor-secondary strong`. `learn add` usa esto (sección 9.3).
- Ej. real: Claude Code — Lydia Hallie — 4 secciones (Introduction 16:07, Permissions, Skills, & Hooks 1:11:19, Plugins & Claude Desktop 28:53, Wrapping Up 0:20) — 16 lecciones — total 1:56:54. (Corregido el 2026-12-10, 2ª sesión: "1h56" era el total del curso, no la sección Wrapping Up.)
- **Verificado en el player logueado (2026-12-10, 2ª sesión)**, resuelve lo pendiente de F2: la barra lateral "Lessons" del player (`/courses/{slug}/{lección}/`) lista capítulos con su duración (`16m 7s`) y cada lección con título y rango de tiempo dentro del curso (`00:16:09 - 00:25:22`). **Duración de la lección = fin − inicio** (las sumas coinciden con las de los capítulos). URLs de lección: `/courses/{slug}/{lesson-slug}/` (en `a[href]`). Portada: `og:image` (`https://cdn.master.dev/assets/courses/{fecha}-{slug}/posterframe.jpg`). Docente: `og:description` / texto de la página. Selectores definidos en F2 (sección 9.3b).
- Ojo: la misma página muestra el progreso de la cuenta compartida ("Course Progress", tildes en las lecciones). **No leerlo** (sección 4, restricciones).
- Kubernetes real: `master.dev/courses/kubernetes/` — "Kubernetes: Production-Grade Container Orchestration" — Erik Reinert — 11 capítulos — 46 lecciones — 7:56:50. El dato del Kanban ("video 7 … Gateway API (-00:37:31)") era del workshop viejo de Frontend Masters y no coincide con este curso.
- Sin API pública.

### Otras fuentes (después)

- YouTube: playlist = curso; `yt-dlp --flat-playlist -J` da títulos y duraciones sin API key. La misma extensión puede trackear.
- Cursos descargados: escanear directorio + `ffprobe`.
- Libros: carga manual de capítulos/páginas.

---

## 5. Tecnología

### Componentes

1. **Core** (parsear/escribir notas `.md` con frontmatter, importar URL, cálculo de ETA/ritmo).
2. **CLI** — `learn add <url>`, `learn ls --wish`, `learn done`, `learn mark`, etc.
3. **TUI**.
4. **Host de Native Messaging** (mismo binario, subcomando).
5. **Extensión Chrome** — JS/TS plano, sin framework (~150 líneas).
6. **Desktop** — ventana completa (dashboard). UI web dentro de Tauri/Wails, así el diseño sirve igual con cualquiera de los dos lenguajes.

### Lenguaje: **Go** (decidido 2026-12-10, D1)

Stack: **Wails** (desktop) + **bubbletea** (TUI) + **cobra** (CLI). La comparación queda como registro:

| | Desktop | TUI | CLI |
|---|---|---|---|
| **Rust** | Tauri 2 | ratatui | clap |
| **Go** | Wails | bubbletea | cobra |

Descartados: **Zig** (ecosistema 0.x inmaduro para GUI/TUI, cambios que rompen), **C++** (lento de desarrollar, sin ganancia acá).

- **Go a favor**: 2-3x más rápido de desarrollar, bubbletea es la mejor librería de TUI. En contra: menos librerías para leer y escribir markdown con frontmatter sin romperlo; Wails menos maduro.
- **Rust a favor**: Tauri 2 más maduro (bandeja, atajos globales, updater), ratatui muy bien, `serde` + `comrak` para frontmatter/markdown. El usuario está aprendiendo Rust (`~/dev/rust-prj/`, existe `hera`, CLI de tracking en Rust) → proyecto real que enseña más que rustlings. En contra: borrow checker + async suman fricción; MVP más lento.
- El núcleo es chico; sale con cualquiera.
- **Recomendación**: Rust si el proyecto también es para aprender; Go si la prioridad es usarlo ya.
- Estructura (Go): un módulo en `~/dev/learning-tracker/`, paquete `core` compartido + binario único `learn` (subcomandos `tui`, `native-host`, ...) + app Wails.
- Riesgo conocido de Go (markdown/frontmatter): se mitiga con una gramática de nota estricta y propia (parser por líneas para el cuerpo) y `yaml.v3` con `yaml.Node` para el frontmatter (conserva orden y comentarios).

Toolchains disponibles en la máquina: cargo, go, node (nvm v22), python3, sqlite3.

---

## 6. Diseño (hecho)

Proceso con la skill `impeccable` (modo Operate). Se compararon 4 direcciones en bocetos; **el usuario eligió "Tablero de salidas"**.

### Dirección elegida: Tablero de salidas (horario ferroviario suizo)

- **Tesis**: qué estudiar se lee como un horario de trenes. El curso en curso es la "próxima parada"; Mis deseos son las "salidas" con **llegada estimada** calculada con mi ritmo semanal.
- **Paleta**: fondo `#f4f4f1`, tablero `#14181c`, amarillo de señal `#ffd200` (= "ahora"/en curso), rojo `#e2231a` solo para la marca y el tag de master.dev, gris `#6b7378` / texto secundario `#5d656a`.
  - Ajuste 2026-12-10: sobre el fondo claro, el texto secundario va en `#5d656a` (`#6b7378` da 4.4:1, no llega a AA). Los números de orden de Mis deseos sobre el tablero usan `#7d868b`.
- **Tipografía**: Barlow (UI) + Barlow Condensed (títulos, nombres de curso), cifras tabulares. JetBrains Mono solo en la TUI.
- **Movimiento distintivo**: **línea de estaciones**: cada lección es una estación; el largo de cada tramo = duración de la lección; vistas en blanco, actual en amarillo con el avance parcial; secciones como tramos con nombre. Más las **llegadas estimadas**.
- Filetes de 1px, radios de 4px, sin sombras. Sin gamificación (sin rachas, badges, confetti).
- Totalmente operable con teclado: `↵` retomar, `a` agregar URL, `m` marcar hasta acá, `J/K` reordenar deseos, `d` pasar a deseos, `/` buscar, `o` abrir en Obsidian.

Mejoras tomadas de las direcciones descartadas (aplicar en la implementación): largo de lección = duración; todos los números en cifras tabulares; estados como marcas (vista = tachada, nada desaparece); un único sistema de líneas de 1px; Mis deseos como ranking finito con datos fijos por curso.

### Vista principal estilo Netflix (D2, 2026-12-10)

Se eligió la estructura **"Cartelera ancha"** entre 3 opciones (bocetos en `docs/design/.impeccable/mocks/decision/`). Estilo "Tablero de salidas" sin cambios.
- Barra superior: Inicio / En curso / Mis deseos / Catálogo / Terminados / Abandonados con contadores, y la lista de atajos.
- Tablero de ancho completo para retomar: curso, lección y minuto, llegada estimada, botones Retomar ↵ / Marcar hasta acá / Marcar una lección. A la derecha, la tabla **Lo que falta**: Lección 3:45 · Capítulo 38:45 · Curso 3h03. Debajo, la línea de estaciones.
- Filas de portadas: En curso (barra amarilla de avance + restante), Mis deseos (número de orden grande + fecha de salida; J/K reordena), Catálogo por tema (Rust, Arquitectura y backend, Seguridad y redes).
- Portadas: imagen real del curso; si no hay, portada tipográfica (tablero negro, título condensado, etiqueta de la fuente).
- Teclado: flechas para moverse entre portadas, ↵ retomar, m marcar hasta acá, J/K mover deseo. Barra inferior con el detalle de la portada seleccionada.
- Las pestañas que no son Inicio muestran la grilla de portadas de esa lista.
- Brief de la superficie (contrato de dirección): `docs/design/.impeccable/surfaces/canvas-main-dc-html.md`.
- Respuestas del usuario: hero = Retomar; portadas = imagen real + portada tipográfica de reemplazo; filas = En curso, Mis deseos, Catálogo por tema (Terminados/Abandonados solo como pestañas).
- Capturas de revisión (render local, no el runtime real del canvas): `docs/design/.impeccable/review/`. Shim para renderizar los tableros fuera del canvas: `docs/design/.impeccable/preview/` (ver su README).
- Vista anterior (barra lateral + tabla horario) guardada en `docs/design/sketches/Main-anterior.dc.html` y en el historial del canvas.
- El canvas publicado se actualizó (versión `1796879516-090c`, etiqueta "D2: inicio estilo cartelera"). La copia local de `docs/design/canvas/` es igual a la publicada.

### Pantallas diseñadas

- **Escritorio** (ventana completa, interactivo): vista principal "Cartelera ancha" (ver arriba). La versión anterior (barra lateral + tabla horario) quedó reemplazada.
- **TUI**: Salidas, próximos deseos, sellos de la semana, detalle del curso con lecciones, barra de atajos.
- **Popup de la extensión**: toggle de registro, aviso de "video terminado", lista "marcar hasta acá", campo de minuto, guardar en el vault.

### Dónde está

- Canvas publicado (privado): https://claude.ai/artifact/ATLaiDBvmQ4bTJi4XUc6qp
- Copia local: `docs/design/canvas/` (Main / TUI / Extension `.dc.html`)
- Bocetos de las 4 direcciones comparadas: `docs/design/sketches/` (`model-pick.html` = elegida)
- Contexto de producto: `docs/design/PRODUCT.md`; contrato de dirección: `docs/design/DIRECTION.md`
- **Cierre del diseño (2026-12-10, 2ª sesión)**: revisión final hecha en el mismo hilo con el pase degradado de la skill (**el usuario no permite subagentes**). Veredicto inicial `fix` (5 arreglos: pie en pestañas de lista, tabla "Lo que falta" al lado a 1024px, títulos de Mis deseos tapados por el pie y título a 56px, metadatos debajo del título en vez de "eyebrow", teclado en pestañas de lista + desplazamiento de la portada seleccionada); después de los arreglos: `ship`. Informe y capturas: `docs/design/.impeccable/review/finish-review.md`. Canvas republicado (versión `1796933091-305b`). Escritos `docs/design/DESIGN.md` y `docs/design/.impeccable/design.json` (tokens, componentes, reglas). Después, con `/impeccable doctor` y OK del usuario: `DESIGN.md` compactado a su resumen (4.7 KB; el texto completo quedó en `docs/design/.impeccable/design-full.md`), `design.json` regenerado (contenido verificado igual, solo cambió la fecha) y `buildPath` guardado en `docs/design/.impeccable/config.json`. El doctor quedó sin pendientes. Deuda para F4: el mockup no muestra una portada con imagen real.
- Datos del mockup: solo son reales el curso Claude Code (Lydia Hallie, 4 secciones, 16 lecciones) y el "-3:45" del Kanban. Nombres/duraciones de cada lección, fechas, ritmo y los demás cursos son inventados.
- Preferencia de impeccable registrada: `buildPath: code` (construir directo desde código, sin comp de imagen previa). Guardada en `docs/design/.impeccable/config.json` (2026-12-10, 2ª sesión; antes solo estaba en este plan).

Requisitos UX del usuario: abre el dashboard para retomar antes de estudiar, planificar la semana, cargar un curso nuevo y revisar avance. Evitar: gamificación, demasiada densidad, look SaaS genérico, depender del mouse.

---

## 7. Plan por fases

| Fase | Qué | Resultado |
|---|---|---|
| **F0** | Plantilla de nota (formato 2b) + `Courses.base` + 2-3 cursos cargados a mano (incluye migrar los del Kanban). Detalle en la sección 9 | Valida el modelo de datos sin código |
| **F1** | Core + CLI: `learn add <url master.dev>` importa la estructura pública; comandos de estado (catalog/wishlist/in-progress/done/dropped), prioridad, marcar lección/minuto | Uso diario desde la terminal |
| **F2** | Extensión Chrome + host de Native Messaging: lectura de lecciones del DOM, toggle de sesión, detección de fin de video, "marcar hasta acá" | Progreso automático/asistido |
| **F3** | TUI + stats (horas/semana, ritmo, ETA de Mis deseos) | |
| **F4** | App de escritorio (Wails) con el diseño elegido: vista principal "Cartelera ancha" | |
| Después | YouTube / local / libros; estándar de proyectos con Obsidian + IA (por separado) | |

---

## 8. Decisiones (todas cerradas al 2026-12-10)

| # | Decisión | Opciones | Recomendación | Bloquea |
|---|---|---|---|---|
| D1 | **Lenguaje** | ✅ **Go** (Wails + bubbletea + cobra) | — | — |
| D2 | **Diseño** | ✅ "Tablero de salidas" sigue como estilo; la **vista principal pasa a ser estilo Netflix**, estructura "Cartelera ancha" (sección 6), publicada en el canvas. Falta el cierre formal (revisión + `DESIGN.md`) | — | — |
| D3 | **Marcado al terminar un video** | ✅ **Auto-marcar** por defecto, configurable. Además, en cualquier momento (extensión, UI o TUI) se puede: marcar **hasta dónde** llegué, o marcar una **lección suelta** (progreso aislado, no contiguo) | — | — |
| D4 | **Formato de nota** | ✅ Aprobado (sección 2b). Ruta del vault configurable | — | — |
| D5 | **Ubicación del código** | ✅ `~/dev/learning-tracker/` | — | — |
| D6 | **Cuándo arrancar F0** | ✅ En la próxima sesión, después del cierre del diseño (orden del usuario, 2026-12-10) | — | — |
| D7 | **Carpeta, plantilla y `.base`** | ✅ Carpeta única configurable (`vault_path` + `courses_dir`, con default); plantilla y `Courses.base` embebidos en el código, escritos solo por `learn init` dentro de la carpeta (`_templates/`, `Courses.base`) + `.obsidian/templates.json`; si existen no se tocan (`--force`). Sección 2c | — | — |

Ya decidido (no reabrir): separar objetivos, md en el vault como fuente de verdad, `4 Resources/Learning/Courses/`, Bases (no Dataview), sin API ni progreso del sitio de master.dev, extensión + Native Messaging sin servidor residente, listas Catálogo / Mis deseos / En curso / Terminados / Abandonados, desktop = ventana completa, dirección visual "Tablero de salidas", Zig y C++ descartados, Go (D1), vista principal "Cartelera ancha" (D2), auto-marcar configurable + marcar hasta acá + lección suelta (D3), formato 2b con vault configurable (D4), código en `~/dev/learning-tracker/` (D5), posición registrable como transcurrido o restante y restantes de lección/capítulo/curso, carpeta única + `learn init` (D7).

**Reglas de trabajo del usuario** (2026-12-10, 2ª sesión): todas las decisiones las toma el usuario; cualquier duda o cuestión abierta se le pregunta. No usar subagentes. No crear nada por defecto (ni notas de prueba que no pidió); en el vault se pueden crear archivos **solo de prueba**, que él después limpia.

## 9. Próximos pasos (orden de la próxima sesión)

### 9.1 Cierre del diseño — ✅ hecho (2026-12-10, 2ª sesión)

Ver sección 6 ("Cierre del diseño").

### 9.2 F0 — modelo de datos sin código — ✅ validada (2026-12-11)

Creado en el vault **como prueba** (el usuario lo limpia después):
- `4 Resources/Learning/Courses/claude-code.md`: datos reales del player (16 lecciones con duración y URL), `in-progress`, L1–L3 vistas sin fecha, L4 Permissions `[/]` en `4:08` (del Kanban: `-3:45`).
- `4 Resources/Learning/Courses/kubernetes.md`: datos reales (46 lecciones), `wishlist` con `priority: 1`, L1–L18 vistas sin fecha, lección actual 19 (Gateway API) sin minuto, sección `## Links` con las slides del workshop viejo.
- `4 Resources/Learning/Courses/Courses.base`: vistas En curso (tabla), Mis deseos (tarjetas con `cover`, orden `priority`), Catálogo (tarjetas, agrupado por `tags`), Terminados, Abandonados. Excluye `_templates/`.
- `4 Resources/Learning/Courses/_templates/course.md` + `.obsidian/templates.json` (`folder: 4 Resources/Learning/Courses/_templates`). Si Obsidian estaba abierto, recargarlo para que tome la carpeta de plantillas.
- No hay notas de deseo/catálogo de prueba (el usuario no las quiere). Kanban sin tocar.
- Generadas con un script desde los datos del player (copia en el scratchpad de la sesión, no persistente): fórmulas de 2b (duración = fin − inicio, `remaining`, `progress` por tiempo).
- Campos vacíos a propósito (no hay dato): `tags`, `added`, `started`, `last_session`, fechas de vista.

**Validación del usuario en Obsidian (2026-12-11): todo OK, 2b sin cambios.** Propiedades legibles (la línea `# ── resumen… ──` no se ve en la UI y se conserva en el archivo), `[/]` se ve bien, links de lecciones funcionan, `Courses.base`: En curso (tabla) y Mis deseos (tarjetas con portada, orden por `priority`) bien, Catálogo agrupado por `tags` OK (probado con una nota de prueba del usuario, `prueba.md`), `_templates/` queda afuera, sin errores. "Insertar plantilla" crea la nota bien.

### 9.3 F1 — core + CLI en Go — ✅ implementada (2026-12-11)

**Decisiones del usuario (2026-12-11):**
- `learn init` con `templates.json` apuntando a otra carpeta: no tocar + aviso; `--force` reescribe (sección 2c).
- Fixtures de tests: **sintéticos** (no se copian las notas de F0 al repo).
- Módulo `github.com/fdbiondi/learning-tracker`: `cmd/learn/` + `internal/{core,config,cli,assets,importer/masterdev}`.
- `learn add <url>`: importa metadatos + capítulos + **lecciones si la página las tiene**; en landings sin lecciones crea capítulos y avisa. Duraciones de landing **redondeadas; el último capítulo = total − suma de los demás** (vacío si ≤ 0). Tags = "Topics" en **minúsculas con guiones**. Estado inicial `catalog`, `added` = hoy.
- Identificar un curso: **slug o prefijo único** (ambiguo = error con la lista).
- `learn mark <curso> <n>` con **flags**: sin flags = lección suelta vista (✅ hoy); `--to` = hasta acá; `--at 9:15` / `--at -3:45` = queda `[/]` en ese minuto (combinable con `--to`); `--undo` = vuelve a `[ ]`.
- Estados: **un comando por estado** `learn wish <c> [n] | start | done | drop | catalog`, y `learn prio <c> <n>` (corre a los demás; Mis deseos siempre numerado 1..k sin huecos; salir de wishlist borra `priority`).
- Fechas automáticas sí, estado automático no: `add` → `added`, `start` → `started` si vacío, `done` → `finished` si vacío. Marcar lecciones nunca cambia `status`.
- Sesiones: **una línea `manual` por día** en `## Sesiones` (la más nueva arriba); cada `mark` suma ítems (`- 2026-12-11 · manual · L3 ✅ · L4 → 5:53`). `last_session` = fecha más nueva de `## Sesiones`.
- `learn ls` sin flags = **solo En curso**; `--wish`, `--catalog`, `--done`, `--dropped`, `--all`.
- `--at` aunque pase el umbral del 90%: **queda `[/]`** (el umbral es de la extensión).
- Sin `~/.config/learn/config.toml`: **defaults, no se crea**. `learn config` muestra la config efectiva y el origen de cada valor.

**Decisiones de implementación propuestas por Claude, confirmadas una por una por el usuario sin cambios (2026-12-11, sesión de F2) — pasan a ser decisiones del usuario:**
- `current_lesson` = última lección `[/]`; si no hay, la primera pendiente después de la última vista (curso nuevo = L1). `position`/`lesson_left` solo si la actual es `[/]` con `⏸`.
- Ítems de sesión: rangos `L1–L3 ✅`; `--undo` no se registra. Si la nota no tiene `## Sesiones`, se agrega al final.
- Título de landing: `<h1>` sin "Free " ni " Course".
- `learn add` falla si la nota existe; tiene `--dry-run`. `learn sync` tiene `--dry-run`.
- Frontmatter: lectura con `yaml.v3` (`yaml.Node`); escritura **parcheando solo las líneas de la clave que cambia** (orden, comentario, comillas y espacios intactos). Cuerpo: parser por líneas; solo se reescriben las lecciones modificadas. Escritura atómica (temp + rename).
- Go: `go 1.25.6` (toolchain local) con `golang.org/x/net v0.47.0` (la última pide Go 1.26). Deps: cobra, yaml.v3, BurntSushi/toml, x/net/html.

**Verificación:** `go test ./...` verde en los 5 paquetes. Contra el vault real: `sync --dry-run` da 0 cambios en las notas de F0 (el resumen de Go coincide con el de F0); `add --dry-run` de Kubernetes genera un cuerpo idéntico al de F0 (salvo `## Links`, agregada a mano); Claude Code sale como landing (16:00 / 1:11:00 / 28:00 / 1:00). Escrituras reales con OK del usuario: `learn mark claude-code 4 --at -2:00` y `learn sync` (solo cambió `prueba.md`); diffs mínimos y correctos.

**Prueba de `learn add` en el vault (2026-12-11):** `ai-agent-workflows` (6 cap., 29 lecciones, 4:25:33), `agent-harness` (6 cap., 27 lecciones, 5:04:58), `ai-engineering` (9 cap., 49 lecciones, 9:05:05), los tres en `catalog` con tags de Topics. Bug encontrado y corregido: el JSON-LD trae entidades HTML (`&amp;` en el título de `agent-harness`); ahora se decodifican (test incluido) y la nota se reimportó.

**F1 cerrada** (decisiones de implementación confirmadas). El binario no se instaló (`go install ./cmd/learn` cuando el usuario quiera).

### 9.3b F2 — extensión Chrome + Native Messaging — ✅ cerrada (2026-12-11, 3ª sesión)

0. ✅ Decisiones de implementación de F1 revisadas y confirmadas sin cambios (2026-12-11).

**Decisiones del usuario (2026-12-11, 2ª sesión):**
- Selectores: los define Claude inspeccionando el player logueado (solo estructura, nunca progreso). Resultado abajo.
- Mensaje extensión → host: **por URL** (`course_url`, `lesson_url`); el host busca la nota por `url` del frontmatter y la lección por su link (comparación por path).
- Manifest del host: **subcomando `learn native-host install`** (`--dry-run`, `--force`), **solo Google Chrome** (`~/.config/google-chrome/NativeMessagingHosts/`). Apunta al binario de **`go install`** (`~/go/bin/learn`). Nombre del host: **`dev.fdbiondi.learn`**.
- Extensión: **unpacked + `key` fija** en `manifest.json` ⇒ ID estable `jkdbbiaamjgnmcjlionmkepmkhngjnbd`. Lenguaje: **JS plano + `// @ts-check`** (sin build; se compararon TS+esbuild, WXT y Go/Rust→WASM).
- La extensión **importa cursos**: si no hay nota, "Importar curso" (crea desde el player, `catalog`); si la nota es de landing sin lecciones, "Completar lecciones". Lecciones del player + **tags y metadatos faltantes de la página pública** (si falla la red, crea sin tags y avisa).
- Sesión `ext`: **línea viva** (`- fecha HH:MM–HH:MM · ext · …`): se crea al activar el toggle, cada marca suma ítems y corre la hora de fin; al apagar se cierra; sin ítems se borra.
- `auto_mark` y umbral: **del host** (`config.toml`), vuelven en cada respuesta.
- Posición automática: **solo al apagar el toggle o al cambiar de lección** (no en cada pausa).

**Decisiones de implementación propuestas por Claude, confirmadas una por una por el usuario sin cambios (2026-12-11, 3ª sesión) — pasan a ser decisiones del usuario:**
- El player abre cada lección en el minuto que guardó el sitio (progreso de la cuenta compartida). Por eso la posición y el auto-marcado solo cuentan si la lección **se reprodujo durante la sesión** (suma de avances chicos entre ticks de 2 s; saltos/seek no suman; > 2 s).
- El guardado automático de posición **no toca lecciones ya vistas** ni posición 0 (`if_unwatched`).
- Con `auto_mark = false`: aviso "¿Lo marco como visto?" en el popup + badge `?` rojo; "Ahora no" no vuelve a preguntar en esa lección. Badge `●` amarillo mientras se registra.
- Marcas desde el popup con sesión activa del mismo curso van a la línea `ext`; sin sesión, a la línea `manual` del día.
- `FillLessons`: conserva los títulos de capítulo de la nota, duraciones exactas del player, exige igual cantidad de capítulos.
- Cerrar la pestaña o salir del curso cierra la sesión (con la última posición conocida). Una sola sesión activa a la vez.
- Fuentes del popup: Barlow si está instalada, si no la sans del sistema (no se bajan de Google; hoy Barlow no está instalada).
- Tests: Go (core, nativehost, cli). El smoke test del service worker (con `chrome` simulado) quedó fuera del repo; `tsc --noEmit` no se corre (faltan `@types/chrome`).

**Selectores del player** (verificados en Claude Code, 2026-12-11): lista plana `ul[data-lessons-list]` que alterna `li.lesson-group` (`.title-text`, `.lesson-group-duration` "1h 11m 19s") y `li.lesson[data-lesson]` → `a.lesson-body[data-lesson-link][href]` (`.title-text`, `[data-timestamp]` "00:16:09 - 00:25:22", duración = fin − inicio). Video: `<video>` (video.js). Curso: `.FMPlayer2-CourseTitle`, docente `.instructor-details h2`, portada `og:image`. Sin JSON-LD ni Topics en el player. La lección actual sale de la URL (`/courses/{slug}/{lección}/`). Validado: 4 capítulos, 16 lecciones, sumas = duración de cada capítulo.

**Protocolo v1** (`internal/nativehost`): request `{v:1, op, course_url, lesson_url?, to?, at_sec?, undo?, if_unwatched?, session?:{date,start}, time?, course?}`; ops `status | mark | session_start | session_end | import`. Respuesta `{ok, error?, warning?, config:{auto_mark, done_threshold}, course?:{slug,title,status,path,has_lessons,current,progress,lessons[{num,title,url,chapter,dur_sec,state,pos_sec}]}, items?, written?}`. Errores de config se responden como JSON (stdout solo lleva el protocolo).

**Código:** `internal/core/{session.go,match.go}` + `FillLessons`/`renderChapters` en `newnote.go`; `internal/nativehost/{protocol,handler,install}.go`; `internal/cli/nativehost.go`; `extension/` (`manifest.json`, `background.js`, `content.js`, `common.js`, `popup.{html,css,js}`).

**Instalado con OK del usuario (2026-12-11):** `~/go/bin/learn` (`go install ./cmd/learn`) y `~/.config/google-chrome/NativeMessagingHosts/dev.fdbiondi.learn.json`. Verificado: `status` por el host instalado contra el vault real (solo lectura) responde bien (`claude-code`, 16 lecciones, actual L4).

**Cierre de F2 (2026-12-11, 3ª sesión):**
- Las 8 decisiones de implementación de arriba, confirmadas sin cambios.
- **Bug corregido**: Chrome ejecuta el `path` del manifest con el origen como único argumento (`learn chrome-extension://<id>/`), sin `native-host` → "Native host has exited" (visto en `~/.xsession-errors`: `unknown command`). Decisión del usuario: **`learn` detecta el origen** (`hostArgs` en `internal/cli/root.go`: si el primer argumento empieza con `chrome-extension://`, corre `native-host`); el manifest no cambia. Test en `cli_test.go`. Reinstalado `~/go/bin/learn`.
- Logs de depuración `[learn]` en la consola del service worker (sesión iniciada, cierre y motivo). Decisión del usuario: **se quedan**.
- Pruebas sin navegador (OK del usuario): el host real recibiendo los mensajes de la extensión con el framing de Chrome (`session_start`, cambio de lección con `if_unwatched`, auto-mark, marca suelta, `session_end`, sesión vacía borrada, errores como JSON, `import` de curso nuevo con tags de la página pública, completar landing) y un smoke test de `background.js` con `chrome` simulado (10 casos) + `common.js`. Scripts en el scratchpad de la sesión (fuera del repo, no persistentes).
- **E2E en Chrome (usuario, extensión unpacked, ID verificado):** B) `claude-code.md`: toggle → línea `ext`; L4 reproducida y cambio a L5 → `L4 → 2:37`; L5 adelantada y terminada → `L5 ✅` (auto); L7 desde el popup → a la línea `ext`; toggle apagado → `- 2026-12-11 18:03–18:13 · ext · L4 → 2:37 · L5 ✅ · L7 ✅`; L6 (autoplay en 0:00, sin reproducir) no guardó posición. C) importado `backend-system-design.md` desde el player (9 cap., 41 lecciones, 7:17, tags `system-design, interviewing, databases`, sumas por capítulo OK). D) landing de Claude Code (`learn add`) + "Completar lecciones" → cuerpo idéntico al de F0; después se restauró la `claude-code.md` post-B.
- No probado en Chrome: `auto_mark = false` (aviso + badge `?`); solo en el smoke test. Decisión del usuario: alcanza.
- Nota: la primera vez la sesión se cortó sin dejar rastro; después de recargar la extensión y la pestaña anduvo siempre. Si vuelve a pasar, mirar los logs `[learn]`.

### 9.4 F3 — TUI + stats — ✅ cerrada (2026-12-12)

**Decisiones del usuario (2026-12-12):**
- Alcance: **canvas TUI completo** (pestañas, Salidas, Próximos deseos, Sellos de la semana, ritmo, detalle del curso con línea de estaciones y lecciones, barra de atajos) **+ pestaña 5 Abandonados** (nada oculto). Pestañas 1–5 cambian la lista del panel izquierdo.
- Acciones: las del canvas (↵ retomar, m marcar hasta acá, a agregar URL, d a deseos, J/K reordenar, o abrir en Obsidian, q salir) + marcar suelta / minuto (`--at`) / deshacer + cambiar estado + buscar con `/`. Todo con el mismo core que la CLI; las marcas van a la línea `manual` del día.
- Tiempo de estudio **por contenido** (todas las sesiones): `Ln ✅` suma la duración de la lección menos el avance ya contado en sesiones anteriores; `Ln → 9:15` suma 9:15 menos el avance ya contado (nunca < 0); los rangos (`--to`) cuentan todas; lecciones sin duración suman 0. El usuario aclaró que **las stats son secundarias**: el objetivo es recordar dónde quedó en cada curso.
- Ritmo = tiempo de las últimas 4 semanas (hoy + 27 días) ÷ 4. Llegadas: En curso en el orden de Salidas, después Mis deseos por prioridad, en fila (restante acumulado ÷ ritmo); sin ritmo, sin fecha (–).
- CLI: **`learn stats`** (últimos 7 días, ritmo, sellos, llegadas de En curso y Mis deseos).
- Código: stats en `internal/core/stats.go` (puro); TUI en `internal/tui` (bubbletea + lipgloss + bubbles, colores del canvas en true color); se abre con **`learn tui`** (`learn` solo sigue mostrando la ayuda).
- Tests: core (stats) + modelo TUI (teclas a `Update`, revisando `View` y los archivos de un vault temporal) + `learn stats` en `cli_test.go`.
- Refresco: **cada acción relee la nota del disco antes de escribir** (no pisa lo que escribió la extensión) + `r` recarga todo. Sin watcher.
- Sellos de la semana y "esta semana" = **últimos 7 días** (hoy + 6).

**Decisiones de implementación propuestas por Claude, confirmadas por el usuario sin cambios (2026-12-12):**
- Orden de Salidas: sesión más reciente (`last_session`) primero; empate por título.
- Teclas: `x` suelta, `p` minuto (acepta 9:15 o -3:45), `u` deshacer, `s/t/b/c` = en curso / terminado / abandonado / catálogo, `tab` o `←/→` alterna lista ↔ lecciones, `j/k` o flechas mueven, `esc` borra el filtro. Sin confirmaciones.
- `m/x/p/u` actúan sobre el cursor de lecciones (`›`), que arranca en la lección actual; `↵` abre la lección actual (o la del cursor si el foco está en lecciones) con `xdg-open`; `o` abre `obsidian://open?vault=<nombre>&file=<ruta>`.
- Llegadas fuera del año actual muestran el año (`15 feb 2028`).
- Mismo día: la línea `manual` (sin hora) cuenta antes que la `ext`.
- `a` importa en segundo plano y deja seleccionado el curso nuevo en Catálogo.

**Código:** `internal/core/stats.go` (`Stamps`, `Salidas`, `ComputeStats`, `FormatShort`, `FormatDay`, `FormatArrival`), `internal/tui/{tui,view}.go`, `internal/cli/{stats,tui}.go`. Deps nuevas: `charmbracelet/bubbletea v1.3.11`, `lipgloss v1.1.1`, `bubbles v1.0.1` (Go sigue en 1.25.6). `go test ./...` verde (7 paquetes). Reinstalado `~/go/bin/learn` con OK del usuario.

**Prueba guiada (usuario, 2026-12-12, terminal Alacritty):** vista igual al canvas contra el vault real; `p 4:00` sobre L4 de `claude-code.md` (nota, frontmatter y línea `- 2026-12-12 · manual · L4 → 4:00` correctos; sello 1m = 4:00 − 2:37); `↵` abre la lección en Chrome y `o` la nota en Obsidian; `d` desde Catálogo, `K` en Mis deseos y `c` de vuelta, con dos cursos (`ai-agent-workflows`, `agent-harness`), prioridades restauradas (Kubernetes 1). Después, en la misma sesión: `m` (hasta L6: `L4 · L6 ✅`, próxima parada L8), `x` en L9 (parada salta a L10, regla de F1) y `u` (vuelve a L8; el sello no baja porque deshacer no se registra, decisión de F1), `/` filtrando el Catálogo y `esc`. Un primer intento de `m` se mezcló con otras teclas; la nota se restauró a mano y se repitió. `a` con `https://master.dev/courses/frontend-architecture/` (5 cap., 25 lecciones, 3:32, Maxi Ferreira, `catalog`, queda seleccionado en Catálogo). El `✅` del mensaje de estado se ve como un cuadrado en Alacritty (fuente de emoji, no la app).

### 9.5 F4 — app de escritorio (Wails) — ✅ cerrada (2026-12-12, 2ª sesión)

**Wails verificado (2026-12-12):** **v2.17.0** es la última que compila con Go 1.25.6 sin subir el toolchain (v2.17.1+ piden `go 1.26.0`; v3 sigue en alpha). En Manjaro solo hay `webkit2gtk-4.1` (2.52.6) ⇒ tag obligatorio `webkit2_41`. Build: `-tags desktop,production,webkit2_41` (cgo). Suma `x/net v0.56.0` (pide Go 1.25.0, OK). Probado con una app mínima en el scratchpad (~2,5 min la primera compilación).

**Decisiones del usuario (2026-12-12):**
- Alcance: **Cartelera completa** como el canvas: barra superior (pestañas Inicio/En curso/Mis deseos/Catálogo/Terminados/Abandonados con contadores + atajos), tablero Retomar con "Lo que falta" y línea de estaciones, filas En curso / Mis deseos / Catálogo por tema, pestañas de lista con grilla, pie con el detalle de la portada seleccionada.
- Catálogo por tema: **primer tag = tema** (un curso en una sola fila); sin tags → fila "Sin tema".
- Acciones: **las mismas que la TUI** (↵ retomar, m hasta acá, x una lección, p minuto, u deshacer, a agregar URL, d a deseos, J/K reordenar, s/t/b/c estados, / buscar, o Obsidian, r recargar), mismas teclas + botones para las principales; mismo core; marcas a la línea `manual` del día.
- Elegir lección: **panel de lecciones** (agrupadas por capítulo, como el popup de la extensión): m/x/p/u o los botones lo abren, cursor en la lección actual, ↑/↓, ↵ confirma, p pide el minuto, Esc cierra.
- Tablero: **sigue a la selección**: arranca en el primero de Salidas; al seleccionar otra portada de En curso pasa a ese curso. Las acciones actúan sobre el curso seleccionado (cualquier fila o pestaña).
- Binario **aparte**: `cmd/learn-desktop` (mismo módulo, reusa `core`). `learn` sigue sin cgo.
- Frontend: **JS plano + `@ts-check`**, sin build ni npm, embebido con `go:embed`; llama a Go por `window.go`.
- Refresco: como la TUI (releer antes de escribir + `r`) **+ recarga al volver el foco a la ventana**. Sin watcher.
- Portadas: imagen de `cover` **directo de la URL**; sin `cover` o si falla, portada tipográfica. Sobre la imagen: etiqueta de fuente + barra de avance; el título va debajo.
- Fuentes: **Barlow y Barlow Condensed embebidas** (woff2, OFL, con su licencia).
- Instalación: **`go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop`** + subcomando **`learn desktop-entry install`** (`--dry-run`, `--force`) que escribe el `.desktop` y el ícono en `~/.local/share/`. Sin CLI de Wails.
- Tests: **Go de la capa App** (sin ventana, vault temporal). El JS se prueba en la prueba guiada.
- Mis deseos muestra la **fecha de salida** como el canvas (= llegada del anterior en la fila; el primero sin nada en curso sale hoy; sin ritmo "–"); el pie muestra salida y llegada.

**Decisiones de implementación propuestas por Claude (2026-12-12), presentadas al usuario y no objetadas durante la prueba:** teclas del tablero sobre el curso del tablero, teclas sobre la portada seleccionada; `1`–`6` pestañas, `h/j/k/l` como flechas, doble clic en portada = retomar; filas de tema por cantidad y después nombre, "Sin tema" al final, tag tal cual; errores en negrita en el pie (sin rojo); `a` salta a Catálogo con el curso nuevo; ✅ se muestra ✓ en "Último registro"; `ObsidianURI`/`XDGOpen` reusados de `internal/tui`.

**Cambios pedidos por el usuario durante la prueba (2026-12-12):**
- La recarga al volver el foco **borra el mensaje viejo del pie**.
- **Botón rápido sobre la portada** (al pasar el mouse o con la portada seleccionada): `+` en Catálogo pasa a Mis deseos; `✓` en Mis deseos vuelve al Catálogo. No aparece en En curso. Rehecho con `/impeccable` (pase en el mismo hilo, sin subagentes): tecla cuadrada de 32px, radio 4px, ícono SVG de trazo 2px; `✓` invertido (claro) = activado.
- **Ayuda de atajos**: `?` o el botón "? atajos" de la barra abre un panel con todos los atajos agrupados; `esc`/`?` lo cierran.
- Tablero con **dos botones: Retomar ↵ y "Marcar…"** (abre el panel en "hasta acá"); adentro del panel las acciones m/x/p/u también se clickean.

**Código:** `internal/desktop/app.go` (`State` arma la vista: pestañas, filas de Inicio, listas, por curso portada + pie + tablero + capítulos/lecciones; acciones `Mark`, `SetStatus`, `Reorder`, `Resume`, `OpenObsidian`, `Add`, todas releen la nota antes de escribir) + `internal/desktop/frontend/` (`index.html`, `style.css`, `app.js` con `@ts-check`, `fonts/` Barlow + Barlow Condensed woff2 latin + `OFL.txt`); `cmd/learn-desktop/main.go` (Wails, `--vault`, ventana 1440×900, mín. 1024×640, `ProgramName` = `learn-desktop`); `internal/desktopentry` (`.desktop` + `icon.svg`) + `learn desktop-entry install` (`internal/cli/desktopentry.go`). Deps: `wailsapp/wails/v2 v2.17.0` (suben `x/net v0.56.0`, `x/sys v0.46.0`, `x/crypto v0.53.0`, `x/text v0.39.0`; Go sigue en 1.25.6). `go test ./...` verde (9 paquetes; `internal/desktop` 8 tests, `internal/desktopentry` 1).

**Instalado con OK del usuario (2026-12-12):** `~/go/bin/learn` (reinstalado), `~/go/bin/learn-desktop`, `~/.local/share/applications/learn-desktop.desktop`, `~/.local/share/icons/hicolor/scalable/apps/learn-desktop.svg`. Reinstalar la app: `go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop` (~5 s con caché; ~2,5 min la primera vez).

**Prueba guiada (usuario, 2026-12-12):** vista igual al canvas contra el vault real; `↵` abre L8 en Chrome; `p` 2:00 en L8 (tablero, Lo que falta y línea de estaciones correctos); `learn mark claude-code 8 --at 3:00` desde la terminal y volver a la ventana: se actualiza sola; `+`/`✓` y `K` en Mis deseos; "Marcar…" + Deshacer en L8; `/` filtrando y `esc`; lanzador (ícono) y `o` en Obsidian; `a` importando varios cursos y `s/t/b/c`. Verificado antes con renders en Chrome headless (shim de `window.go` en el scratchpad, no persistente).

### 9.7 YouTube — ✅ cerrado (2026-12-13, tarde)

**Decisiones del usuario (2026-12-13):**
1. Estructura: **playlist** = 1 capítulo (título de la playlist) con cada video como lección (capítulos propios de los videos se ignoran); **video con capítulos** = 1 capítulo (título del video) con cada capítulo como lección (URL con `&t=Ns`); **video sin capítulos** = 1 capítulo con una sola lección.
2. Datos: **`yt-dlp` externo** (dependencia de runtime que instala el usuario): `yt-dlp -J --flat-playlist` (playlist), `yt-dlp -J --no-playlist` (video). Tests con JSON fijo, sin correr yt-dlp.
3. Binario: busca **`yt-dlp` en PATH + clave opcional `yt_dlp`** en `config.toml` (se ve en `learn config`). Si falta, error con las formas de instalarlo (paquete de la distro, `pipx`, binario oficial). `learn` nunca lo instala (sirve igual en otra distro).
4. Nota: `source: youtube`; url canónica `https://www.youtube.com/playlist?list=ID` o `https://www.youtube.com/watch?v=ID`; lecciones `watch?v=VID` o `watch?v=VID&t=Ns`; teacher = canal; cover = miniatura; tags vacíos. **Slug del título** (minúsculas, sin acentos, guiones) + **`learn add --slug`**; si existe, error.
5. Entrada: el mismo `learn add <url>` y la `a` de TUI/escritorio detectan la fuente por host (master.dev, youtube.com, youtu.be). `watch?v=X&list=PL…` importa **la playlist** (mixes `RD…` = video).
6. Extensión: **trackea YouTube sin importar** (sesión `ext`, posición, auto-marcado, mismas reglas de F2) en cursos ya importados; el host busca por `list`/`v`/`t`.
7. Tests: Go (fixtures sintéticos de yt-dlp, URLs, match, `learn add`, `a` TUI/escritorio, host) + smoke test de la extensión con `chrome` simulado fuera del repo + prueba guiada.

**Decisiones de implementación confirmadas por el usuario sin cambios (2026-12-13):** títulos limpiados (`[ ]` → `( )`, ` · ` → ` - `); videos privados/borrados de una playlist se omiten con aviso; portada de playlist = miniatura más grande (si no, la del primer video); duración del capítulo = suma (vacía si algún video no tiene); slug ≤ 60 chars cortado en palabra, sin letras latinas → `yt-<id>`; nota de una página = playlist (`list`), si no video suelto (`v`), si no la nota que tiene el video como lección (así anda `↵` que abre sin `list`); lección = la del mismo video con mayor `t` ≤ minuto; extensión en todo `www.youtube.com` (SPA), pregunta al host al cambiar de video (reintenta a los 30 s si no está), sin ticks durante anuncios ni mientras busca, salir del curso se detecta por ticks (no por URL); popup sin "Importar" (mensaje: usar `learn add` o `a`); el popup puede decir "no está en el vault" los primeros ~2 s.

**Código:** `internal/core/youtube.go` (`Imported`, `ParseYouTube`, URLs canónicas) + `match.go` (búsqueda YouTube); `internal/importer/youtube` (yt-dlp, `Parse`, `Slug`, `testdata/*.json`); `internal/importer/importer.go` (`New`, `Check`, `Prepare`, usado por CLI/TUI/escritorio); `masterdev.Result` = alias de `core.Imported`; `config.YtDlp`; `learn add --slug`; `tui.AddedText`; `CourseView.url` en el protocolo (compatible); `extension/youtube.js` (nuevo), `common.js` (`isYouTube`, `sameLesson`), `background.js` (`ytLookup`, sin corte por URL en YouTube), `popup.js`, `manifest.json` 0.2.0. `go test ./...` verde (11 paquetes). Smoke test (`chrome` simulado, mapeo de capítulos, auto-marcado, anuncios, SPA, video desconocido) en el scratchpad, no persistente.

**Instalado con OK del usuario (2026-12-13):** `~/go/bin/learn` y `~/go/bin/learn-desktop` reinstalados. El usuario instaló `yt-dlp 2026.08.19` (pacman, `/usr/bin/yt-dlp`). La extensión **todavía no se recargó** en Chrome (hace falta para la 0.2.0).

**Primer dry-run real (sin escribir en el vault) — 3 hallazgos, resueltos (2026-12-13, tarde). Decisiones del usuario:**
1. **Capítulos desde la descripción** (CS50 `gmuTjeQUbTM`, yt-dlp da `chapters: null`): **sí, como respaldo**. Solo si no hay `chapters`: líneas de la descripción que empiezan con `h:mm:ss`/`m:ss` (con viñeta opcional `- * • ▶ ►`, paréntesis opcional y separador opcional `- – — : |`); la serie arranca en la primera línea en 0:00 y sigue mientras los tiempos crezcan y sean menores que la duración del video; **mínimo 2 entradas** y duración conocida, si no 1 sola lección como antes. Resultado real: CS50 con 12 lecciones (Lecture 0 - Scratch 1:57:40 … Lecture 10 - The End 48:20), total 24:29:14.
2. **Idioma de los títulos** (`--flat-playlist` los da auto-traducidos al inglés): el usuario pidió **títulos en el idioma original si está en una lista, si no traducidos**. Verificado con yt-dlp: un video suelto (`--no-playlist`) trae **siempre el título original** (con `lang=en` el de Scala sigue en español) y su `language`; la playlist plana sale según `--extractor-args youtube:lang=X` y no trae `language`. Implementado: claves nuevas de `config.toml` **`yt_keep_langs`** (default `["es", "en"]`) y **`yt_lang`** (default `es`; vacío = sin `lang`), visibles en `learn config`. Playlist: se pide el idioma original del primer video (`-J --ignore-errors --playlist-items 1`, **llamada extra de ~12 s**); si está en `yt_keep_langs` (comparación por idioma base: `es` = `es-419`) se pasa `lang=<original>`, si no o si no se sabe, `lang=<yt_lang>`. Video suelto: siempre título original, sin llamada extra. Resultado real: Scala sale en español ("Scala – 2. Instalar Scala").
3. **Portada de playlist**: **siempre `https://i.ytimg.com/vi/<primer video disponible>/hqdefault.jpg`** (ya no la miniatura firmada `?sqp=…`). Videos sueltos sin cambios.

**Código (hallazgos):** `internal/importer/youtube/youtube.go` (`descChapters`, `clock`, `playlistLang`, `sameLang`, campos `KeepLangs`/`Lang` de `Fetcher`, `description` en el JSON), `internal/config/config.go` (`YtKeepLangs`, `YtLang`, `DefaultYtKeepLangs`, método `Config.YouTube()` que arma el `youtube.Fetcher`), `importer.New(youtube.Fetcher)` (antes `New(ytDlp string)`; CLI y `learn-desktop` pasan `cfg.YouTube()`), `learn config` muestra las dos claves. Tests: `TestParseVideoDescChapters` (fixture nuevo `testdata/video_desc.json`), `TestDescChapters`, `TestFetchPlaylistLang`, portada en `TestParsePlaylist`, defaults y archivo en `config_test.go`, salida de `learn config` en `cli_test.go`. `go test ./...` verde (11 paquetes). Dry-run real de las dos URLs OK. **Reinstalados con OK del usuario** `~/go/bin/learn` y `~/go/bin/learn-desktop` (2026-12-13, tarde).

**Prueba guiada (usuario, 2026-12-13, tarde) — OK:**
1. `learn add` de la playlist de Scala (`https://www.youtube.com/watch?v=t6pl0gacuX0&list=PLTd5ehIj0goOlRPRfwGGu9Bc2ap4bt7wR`) → `scala.md`: 24 lecciones en español, 2:46:06, portada `…/vi/t6pl0gacuX0/hqdefault.jpg` (200).
2. CS50 con `a` en la TUI → `harvard-cs50-2026-full-computer-science-university-course.md`: 12 lecciones desde la descripción, 24h29, queda seleccionado en Catálogo.
3. Extensión 0.2.0 recargada sin errores. **Bug encontrado y corregido**: el popup en YouTube decía "Abrí un curso de master.dev o un video de YouTube" porque `tab.url` llega vacía sin permiso sobre el sitio (`host_permissions` solo tenía master.dev; el content script se cargaba igual y el smoke test simulaba la URL). Decisión del usuario: **agregar `https://www.youtube.com/*` a `host_permissions`** y **etiqueta de fuente dinámica** en el popup (`youtube` / `master.dev` / vacía; antes fija "master.dev"). Cambios en `extension/manifest.json`, `popup.html`, `popup.js` (sin cambios de Go ni de versión).
4. Sesión `ext` en Scala: L2 → `- 2026-12-13 18:05–18:06 · ext · L2 → 1:39` (L2 `[/] ⏸ 1:39`); después auto-marcado y paso automático de YouTube a L3: `- 2026-12-13 18:21–18:22 · ext · L2 ✅ · L3 → 0:31`. Sesión `ext` en CS50 cruzando el capítulo (desde `&t=7030s`): `- 2026-12-13 18:24–18:25 · ext · L1 ✅ · L2 → 0:20` (posición relativa al capítulo, `lesson_left: "2:29:58"`).
5. `↵` en la TUI sobre CS50 abre `watch?v=gmuTjeQUbTM&t=7060s` (inicio de L2) y el popup lo reconoce con L2 actual.

**No probado en vivo** (decisión del usuario: se cierra así; cubierto por tests Go y el smoke test): anuncios durante una sesión, `↵` en Scala (video sin `list`, nota encontrada por lección), `a` en la app de escritorio.

**Bug corregido (2026-12-24):** `learn add` de playlists cuyo primer video declara `en-US` fallaba con `Unsupported language code: en-US` (yt-dlp acepta una lista cerrada de códigos en `lang=`). Decisión del usuario: probar el código original y, solo si yt-dlp lo rechaza por ese motivo, reintentar con el idioma base (`en`) y por último con `yt_lang` (`fetchPlaylist` y `baseLang` en `youtube.go`, test `TestFetchPlaylistLangRetry`). Binarios reinstalados. Agregadas las 3 playlists que habían fallado: `mit-6-622-power-electronics-spring-2023.md` (38 lecciones), `full-algorithmic-trading-course.md` (19), `mit-6-7960-deep-learning-fall-2024.md` (24).

**Registro de `add` fallidos (2026-12-24). Decisiones del usuario:** archivo `~/.local/state/learn/add-failed.log` (`$XDG_STATE_HOME` si está; una línea por fallo: fecha, URL, error; se crea con el primer fallo); se registran todos los fallos de `learn add` y de `a` (TUI y escritorio) menos "ya existe" y `--dry-run`; `learn add --failed` lista los pendientes y un curso sale de la lista cuando se agrega bien (se reintenta con `learn add <url>`, sin `--retry`). Implementación: `internal/importer/failed.go` (`FailLog`: `Track`, `Pending`), `importer.ErrExists`, `Options.Failed` en TUI y escritorio; las URLs de un mismo curso cuentan como una (último error). Tests en `importer`, `cli`, `tui` y `desktop`; probado con el binario real contra un vault temporal. Binarios reinstalados con OK del usuario (2026-12-24).

### 9.6 Después

0. ~~YouTube~~ → sección 9.7.
1. Diseño: probar el teclado de la vista principal con Play en el canvas real (flechas, J/K, ↵, desplazamiento de la portada seleccionada). Se verificó solo con el shim local y Chrome headless. (La app de escritorio de F4 ya implementa y probó ese teclado; este punto queda solo si se quiere validar el canvas en sí.)
2. ~~Borrar las tarjetas `[Course]` del Kanban~~ ✅ hecho (2026-12-24): las 3 tarjetas salieron del Kanban; a `kubernetes.md` se le agregó en `## Links` el workshop viejo con su avance. La nota `0 Inbox/[Course] - Kubernetes FM.md`, ya migrada, se borró con OK del usuario.
3. ✅ Resuelto (2026-12-24, ver el final de este punto; lo que sigue es histórico). El usuario limpia los archivos de prueba en el vault: de F0 (sección 9.2) `claude-code.md`, `kubernetes.md`, `prueba.md`, `Courses.base`, `_templates/course.md`, `.obsidian/templates.json`; de la prueba de `learn add` `ai-agent-workflows.md`, `agent-harness.md`, `ai-engineering.md`; de la prueba de F2 `backend-system-design.md` (y `claude-code.md` quedó con la sesión `ext` de la prueba); de la prueba de F3, `frontend-architecture.md` (importada con `a`) y `claude-code.md` quedó con L4 y L6 vistas el 2026-12-12 (próxima parada L8); de la prueba de F4, `background-ai-agents.md`, `enterprise-ui-dev-v2.md`, `intro-elm.md`, `linux-command-line.md`, `product-management.md` (importados con `a`, en `catalog`) y `claude-code.md` terminó con la línea `- 2026-12-12 · manual · L4 → 4:00 · L4 · L6 ✅ · L9 ✅ · L8 → 2:00 · L8 → 3:00 · L8 → 1:00` (L8 deshecha, vuelve a `[ ]`). De la prueba de YouTube (2026-12-13): `scala.md` (L2 vista, L3 en 0:31, dos líneas `ext`) y `harvard-cs50-2026-full-computer-science-university-course.md` (L1 vista, L2 en 0:20, una línea `ext`). Fuera del vault quedan instalados (no son de prueba) los archivos de F4 de la sección 9.5. Copias previas a la prueba de escritura de F1 quedaron en el scratchpad de la sesión (no persistente). **Ojo (2026-12-24):** el usuario volvió a intentar agregar varios de estos cursos (`agent-harness`, `ai-engineering`, `background-ai-agents`, `enterprise-ui-dev-v2`, `frontend-architecture`, `intro-elm`, `linux-command-line`, `product-management`, `scala`, CS50): el usuario decidió **conservar todas las notas** (también `ai-agent-workflows` y `backend-system-design`), salvo `prueba.md`, borrada con su OK. `scala.md` volvió a cero (sin las sesiones de prueba); `claude-code.md` completada y en Terminados (2026-12-24). CS50 quedó en su minuto real (L1 en 1:57:00) y pasó a En curso (2026-12-24). `Courses.base` y `_templates/` se conservan. `complete-go.md` (58 lecciones) y `mcp.md` (27) se completaron desde el player con "Completar lecciones" (verificadas).
4. Opcional: borrar el toolchain Go 1.26 que se bajó solo a la caché (`~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.0*`).
5. Opcional: actualizar la skill Impeccable (instalada v4.13.0, hay v4.13.8) con `npx impeccable update`, solo si el usuario lo pide.

## 10. Fuente original

Transcripts de Claude Code (JSONL, grandes: buscar con `grep`/`jq`, no leer enteros):
- 2026-12-09 (idea, alcance, master.dev, Rust vs Go, dirección "Tablero de salidas"): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/8e3c9633-25ee-4b2f-8625-fa044e6e065c.jsonl`
- 2026-12-10 (D1–D6, formato 2b, vista principal "Cartelera ancha"): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/a32d0326-8f77-4e0d-89fa-3140975721c9.jsonl`
- 2026-12-10, 2ª sesión (cierre del diseño, D7, datos del player de master.dev, F0 de prueba, reglas de trabajo del usuario): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/df3ad525-8716-4dd5-8e8e-5f45abd683e1.jsonl`
- 2026-12-11 (validación de F0, decisiones e implementación de F1, páginas públicas de master.dev): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/e9af217b-2077-41cb-955e-bc14f1b3e3fd.jsonl`
- 2026-12-11, 2ª sesión (cierre de F1, decisiones e implementación de F2, selectores del player): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/09de0318-e3ea-4e99-a7ea-da983e7afdf0.jsonl`
- 2026-12-11, 3ª sesión (confirmación de decisiones de F2, prueba E2E, bug del host, cierre de F2): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/3092bd19-684b-4f4d-8f91-87b36296b56f.jsonl`
- 2026-12-12 (decisiones, implementación y prueba de F3, cierre de F3): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/ab47617f-7fbe-4010-b6ff-27595a4cd60b.jsonl`
- 2026-12-12, 2ª sesión (Wails verificado, decisiones, implementación y prueba de F4, cierre de F4): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev/1619650d-b57d-4ed6-ba51-8e101dffd83a.jsonl`
- 2026-12-13 (YouTube: decisiones, implementación, primer dry-run real): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev-learning-tracker/b49952c5-38fa-4636-9bb1-3f96d3582b6e.jsonl`
- 2026-12-13, tarde (hallazgos del dry-run de YouTube: capítulos de la descripción, idioma de títulos, portada): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev-learning-tracker/c38fbcf9-cca7-4da4-95c3-b256093337cb.jsonl`
- 2026-12-24 (error `en-US`, registro de `add` fallidos, paso a uso real, Kanban): `/home/fdbiondi/.claude/projects/-home-fdbiondi-dev-learning-tracker/05ea04d9-1dcb-46b7-863a-1f166f1dc949.jsonl`

## 11. Registro de sesiones

- **2026-12-09**: alcance, almacenamiento, automatización master.dev, comparación de lenguajes, dirección visual "Tablero de salidas", canvas (escritorio, TUI, extensión).
- **2026-12-10 (1ª)**: D1 Go · D3 auto-marcar configurable + marcar hasta acá + lección suelta · D4 formato 2b aprobado, vault configurable · D5 `~/dev/learning-tracker/` · posición como transcurrido o restante, restantes de lección/capítulo/curso · D2 vista principal estilo Netflix: se eligió "Cartelera ancha" entre 3 estructuras y se publicó en el canvas · D6 F0 arranca en la próxima sesión, después del cierre del diseño.

- **2026-12-10 (2ª)**: cierre del diseño en el mismo hilo (sin subagentes): revisión `fix` → 5 arreglos → `ship`, canvas republicado, `DESIGN.md` + `design.json`; `/impeccable doctor`: `DESIGN.md` compactado (completo en `.impeccable/design-full.md`), `design.json` regenerado, `buildPath: code` en `config.json`, sin pendientes. D7 carpeta única + plantilla/`.base` embebidos + `learn init`. Estructura de lecciones verificada en el player logueado de master.dev (Claude Code y Kubernetes). F0 creada en el vault como prueba; falta validarla en Obsidian.

- **2026-12-11**: F0 validada en Obsidian (todo OK, 2b sin cambios). Descubierto que la página pública de cursos normales de master.dev lista las lecciones (solo las landings gratis no). Decisiones de F1 (sección 9.3) e implementación: módulo `github.com/fdbiondi/learning-tracker`, `core` (parser/escritor 2b, resumen, mark, sesiones, estados/prioridad), `config`, `assets` (`init`), `importer/masterdev`, CLI `learn` (`init`, `add`, `ls`, `wish/start/done/drop/catalog`, `prio`, `mark`, `sync`, `config`). Tests sintéticos verdes; probado contra el vault (lectura + `mark`/`sync` reales). Prueba de `add` en el vault con 3 cursos (bug de entidades HTML en JSON-LD corregido).

- **2026-12-11 (2ª)**: F1 cerrada (las 6 decisiones de implementación confirmadas sin cambios). Decisiones de F2 (sección 9.3b). Selectores del player definidos y validados (solo estructura). Implementado: sesiones `ext` vivas, búsqueda por URL y `FillLessons` en `core`; `internal/nativehost` (protocolo v1, install); `learn native-host [install]`; extensión MV3 en `extension/` (JS + `@ts-check`, key fija). Tests Go verdes (6 paquetes). Instalados `~/go/bin/learn` y el manifest del host en Chrome; `status` verificado contra el vault. Falta la prueba E2E en Chrome.

- **2026-12-11 (3ª)**: las 8 decisiones de implementación de F2 confirmadas sin cambios. Pruebas del host real (framing de Chrome) y smoke test del service worker con `chrome` simulado. E2E en Chrome: bug "Native host has exited" (Chrome corre `learn <origen>`) → `learn` detecta el origen; logs `[learn]` en el service worker (se quedan). Sesión `ext`, posición, auto-marcado, marca del popup, importar (`backend-system-design`) y completar landing: OK. **F2 cerrada**. Próximo: F3.

- **2026-12-12**: decisiones de F3 (sección 9.4): canvas TUI completo + Abandonados, acciones del canvas + marcar suelta/minuto/deshacer + estados + `/`, tiempo por contenido (stats secundarias: lo central es recordar el avance), ritmo 4 sem, llegadas en fila, `learn stats`, `learn tui` con bubbletea, releer antes de escribir + `r`, últimos 7 días. Implementado `core/stats.go`, `internal/tui`, `learn stats`/`learn tui`; 6 decisiones de implementación confirmadas; tests verdes; `~/go/bin/learn` reinstalado. Prueba guiada en la terminal OK (también `m`, `x`, `u`, `/` y `a`). **F3 cerrada**. Próximo: F4.

- **2026-12-12 (2ª)**: Wails v2.17.0 verificado con Go 1.25.6 (tag `webkit2_41`). Decisiones de F4 (sección 9.5): Cartelera completa, temas por primer tag, acciones de la TUI con panel de lecciones, tablero que sigue a la selección, binario aparte `learn-desktop`, JS plano, recarga al enfocar, portadas por URL con reemplazo tipográfico, Barlow embebida, `go install` + `learn desktop-entry install`, tests Go de la capa App, fecha de salida en Mis deseos. Implementado e instalado con OK; render en Chrome headless; prueba guiada OK. Pedidos del usuario en la prueba: limpiar el mensaje al enfocar, botón +/✓ en portadas (pulido con `/impeccable`), ayuda `?`, tablero con Retomar + "Marcar…". **F4 cerrada**. Próximo: YouTube.

- **2026-12-13 (madrugada)**: YouTube planteado (7 decisiones del usuario, sección 9.7) e implementado: `importer` común (master.dev + YouTube) para `learn add` (`--slug`), `a` de TUI y escritorio; `importer/youtube` con yt-dlp externo (PATH o `yt_dlp`); búsqueda por `list`/`v`/`t` en core; extensión 0.2.0 con `youtube.js`. Decisiones de implementación confirmadas. Tests verdes (11 paquetes) + smoke test. Binarios reinstalados; el usuario instaló yt-dlp. Primer dry-run real: 3 hallazgos pendientes (capítulos en la descripción, títulos traducidos, portada firmada). Prueba guiada: próxima sesión.

- **2026-12-13 (tarde)**: los 3 hallazgos del dry-run de YouTube decididos por el usuario e implementados con tests (sección 9.7): capítulos desde la descripción como respaldo; idioma de títulos con `yt_keep_langs` (`es`, `en`) + `yt_lang` (`es`) y consulta del idioma del primer video de la playlist; portada de playlist = `hqdefault.jpg` del primer video. Dry-run real OK (CS50 12 lecciones, Scala en español). Binarios reinstalados. Prueba guiada OK: `learn add` (Scala), `a` en TUI (CS50), sesiones `ext` en playlist (auto-marcado + paso a L3) y en capítulo de video largo (posición relativa), `↵` retomar. Bug de la extensión corregido en la prueba: faltaba `https://www.youtube.com/*` en `host_permissions` (el popup no veía la URL); etiqueta de fuente del popup ahora dinámica. Sin probar en vivo (el usuario cierra así): anuncios, `↵` en Scala, `a` en escritorio. **YouTube cerrado**.

- **2026-12-24**: corregido el error de idioma `en-US` al importar playlists de YouTube (reintento con idioma base, sección 9.7), con tests; binarios reinstalados; agregadas las 3 playlists que fallaban. Revisados el historial de zsh y el scrollback de tmux: los 24 cursos encontrados tienen nota. Agregado el registro de `add` fallidos y `learn add --failed` (sección 9.7); binarios reinstalados. Paso a uso real: notas del vault revisadas (todas se conservan salvo `prueba.md`), CS50 en curso, Claude Code terminado, tarjetas `[Course]` fuera del Kanban. Sigue pendiente decidir qué sigue de 9.6.

## Cursos quietos y aviso diario

- **Qué es «quieto»**: un curso En curso con **3 días o más** desde su última sesión (o desde `started` si todavía no tiene sesiones). Los días se cuentan por fecha de calendario. La regla vive en `internal/core/stale.go`; no hay estado nuevo (todo sale de las notas).
- **Marca**: la TUI y el escritorio muestran «quieto hace N días» en En curso. Se va sola al registrar una sesión o al pasarlo a Mis deseos (`d`) o Abandonados (`b`). Sin rachas, puntos ni medallas.
- **`learn stale`** lista los quietos; **`learn stale --notify`** manda **una** notificación de la compu con todos juntos («2 cursos quietos» / «X (4 días), Y (6 días)») y no hace nada si no hay. Necesita `notify-send` (paquete libnotify).
- **`learn reminder install|uninstall`** (`--dry-run`; `install --force`): escribe/borra `learn-stale.service` y `learn-stale.timer` en `~/.config/systemd/user/` y los activa con `systemctl --user`. El timer corre a las **9:00** todos los días, aunque la app esté cerrada; con `Persistent=true`, si la compu estaba apagada sale al prenderla, una sola vez. Hora y días fijos. Solo en la compu donde se instala.

Prompt de continuación: `CONTINUE.md`.
