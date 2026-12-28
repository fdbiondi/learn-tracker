# Prompt de continuación — Learning Tracker

Copiar y pegar en una sesión nueva de Claude Code (cwd: `~/dev/learning-tracker`):

---

Seguimos con el proyecto **Learning Tracker**. Diseño cerrado, F0 validada, F1–F4 cerradas y **YouTube cerrado** (sección 9.7 de `PLAN.md`: `learn add` / `a` importan playlists y videos con `yt-dlp`, la extensión trackea YouTube; prueba guiada OK el 2026-12-13; el 2026-12-24 se corrigió el error `en-US` al importar playlists, se agregó el registro de `add` fallidos con `learn add --failed` y el vault pasó a uso real: sus notas de cursos ya no son de prueba). En esta sesión: **decidir qué sigue** entre los pendientes de la sección 9.6 (o lo que yo proponga).

**Reglas de trabajo (mías, no negociables):**
- Todas las decisiones las tomo yo. Cualquier duda o cuestión abierta, preguntámela.
- No uses subagentes.
- No crees nada por defecto. En el vault podés crear archivos solo de prueba (yo los limpio después).
- Respondé conciso, así mantenemos la conversación ida y vuelta. En pruebas guiadas, dame un paso por vez con instrucciones concretas.
- Mantené las cosas simples: lo central es recordar dónde quedé en cada curso; las stats son secundarias.

**Antes de hacer nada:**

1. Leé completo `/home/fdbiondi/dev/learning-tracker/PLAN.md`. Es la fuente de verdad. No reabras nada de la sección 8 ni las decisiones del usuario de 9.3, 9.3b, 9.4, 9.5 y 9.7 (las 7 decisiones y las de implementación confirmadas).
2. Corré `go test ./...`. Mirá el código solo de lo que vayamos a tocar.
3. Si algo no alcanza, buscalo en los transcripts de la sección 10 de `PLAN.md` con `grep`/`jq` (no los leas enteros; mensajes del usuario = `"type":"user"`).

**Qué sigue:** mostrame los pendientes de 9.6 (y lo no probado en vivo de 9.7) en una lista corta y preguntame qué hacemos. No arranques nada sin mi decisión.

Si hay que cambiar código Go: tests, y `go install ./cmd/learn` + `go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop` (con mi OK).

**Al terminar:** actualizá `PLAN.md` (estado, sección que corresponda, registro de la sección 11), este `CONTINUE.md` y la memoria del proyecto.

Contexto mío: Software Engineer con 10 años de experiencia, Linux (Manjaro), uso terminal y Obsidian (vault en `/home/fdbiondi/Documentos/Obsidian Vault/`). El proyecto se implementa en Go. Respondeme en español, conciso.
