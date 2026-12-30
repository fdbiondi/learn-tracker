# Learning Tracker

Seguimiento de cursos online. Los datos son las notas `.md` de cada curso dentro de un vault de Obsidian: no hay base de datos.

Partes:

- **`learn`**: la terminal (agregar, listar, marcar lecciones, etc.).
- **`learn tui`**: la interfaz de texto, dentro de la terminal.
- **`learn-desktop`**: la app de escritorio (Wails).
- **`extension/`**: la extensión de Chrome, que habla con `learn` por native messaging.

El detalle de diseño y el historial están en [`PLAN.md`](PLAN.md).

## Requisitos

- Go 1.25.6 (ver `go.mod`).
- Escritorio: cgo, webkit2gtk-4.1 y el tag de build `webkit2_41`.
- YouTube: `yt-dlp` en el `PATH`, o la clave `yt_dlp` en `config.toml`.
- Aviso diario (`learn reminder`): `notify-send` y systemd de usuario.
- Extensión: Google Chrome.

## Compilar, instalar y actualizar

```sh
go build ./cmd/learn                # compila ./learn en el directorio actual
go install ./cmd/learn              # instala learn en $(go env GOPATH)/bin
go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop
```

Opcionales:

```sh
learn desktop-entry install   # lanzador «Learning» en el menú de aplicaciones
learn native-host install     # registra el host nativo para Chrome
```

Para la extensión: en `chrome://extensions` activá el modo desarrollador y usá «Cargar descomprimida» con la carpeta `extension/`.

Para actualizar: `git pull` y repetí los `go install`.

Para abrir cada parte: `learn <comando>`, `learn tui`, `learn-desktop` o el lanzador «Learning». Asegurate de que `$(go env GOPATH)/bin` esté en el `PATH`.

## Configuración

El archivo es `~/.config/learn/config.toml` (respeta `$XDG_CONFIG_HOME`) y es opcional: si no existe se usan los valores por defecto.

- `vault_path`: ruta de tu vault de Obsidian (el valor por defecto es la ruta del autor, `/home/fdbiondi/Documentos/Obsidian Vault/`, así que seguramente tengas que cambiarlo).
- `courses_dir`: carpeta de cursos, relativa al vault (por defecto `4 Resources/Learning/Courses`).

Para cambiar el vault: editá `vault_path`, o pisalo con la variable `LEARN_VAULT` o con `--vault <ruta>` (en `learn` y en `learn-desktop`). `learn config` muestra la configuración efectiva y de dónde sale cada valor.

## Tests y vault temporal

```sh
go vet ./...
gofmt -l .
go test ./...
go build -o /dev/null ./cmd/learn
go build -tags desktop,production,webkit2_41 -o /dev/null ./cmd/learn-desktop
```

Para probar un cambio sin tocar tu vault real:

```sh
export LEARN_VAULT="$(mktemp -d)"
mkdir -p "$LEARN_VAULT/.obsidian"
go run ./cmd/learn init
go run ./cmd/learn config
go run ./cmd/learn ls --all
```

`learn init` exige que el vault tenga la carpeta `.obsidian/` (por eso el `mkdir`); después crea la carpeta de cursos y las plantillas. Lo mismo vale si usás `--vault <ruta>` en vez de `LEARN_VAULT`.

## Uso básico

El curso se indica por su slug o por un prefijo único.

```sh
learn add <url>                  # agrega un curso (master.dev o YouTube)
learn ls                         # lista; también --catalog, --wish, --done, --dropped, --all
learn start <curso>              # pasa a En curso
learn mark <curso> <lección>     # marca una lección (--to: también las anteriores, --undo: la desmarca)
learn done <curso>               # pasa a Terminados
learn remove <curso>             # pide confirmación y manda la nota a <vault>/.trash
```

Otros: `learn wish`, `learn drop`, `learn catalog`, `learn stats`, `learn stale` y `learn reminder install` (aviso diario de cursos quietos).

`learn --help` y `learn <comando> --help` tienen el detalle; en el escritorio, la tecla `?` muestra las teclas (la TUI las lista en pantalla).
