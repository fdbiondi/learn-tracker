package cli

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/assets"
	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/importer"
	"github.com/fdbiondi/learning-tracker/internal/importer/youtube"
)

// Fetch downloads a course (replaced in tests; nil = importer.New with the
// configured yt-dlp).
var Fetch importer.Func

func (a *app) fetch() importer.Func {
	if Fetch != nil {
		return Fetch
	}
	if a.cfg == nil {
		return importer.New(youtube.Fetcher{})
	}
	return importer.New(a.cfg.YouTube())
}

func (a *app) initCmd() *cobra.Command {
	var force, dry bool
	c := &cobra.Command{
		Use:   "init",
		Short: "Escribir lo que falte: plantilla, Courses.base y .obsidian/templates.json",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			actions, err := assets.Init(a.cfg.VaultPath, a.cfg.CoursesDir, force, dry)
			for _, x := range actions {
				fmt.Fprintf(a.out, "%s: %s\n", a.rel(x.Path), x.Result)
			}
			return err
		},
	}
	c.Flags().BoolVar(&force, "force", false, "reescribir archivos que difieren y la carpeta de plantillas")
	c.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué haría sin escribir")
	return c
}

func (a *app) addCmd() *cobra.Command {
	var dry, failed bool
	var slug string
	c := &cobra.Command{
		Use:   "add <url master.dev | YouTube>",
		Short: "Importar un curso (master.dev, playlist o video de YouTube) como nota nueva en el Catálogo",
		Args: func(cmd *cobra.Command, args []string) error {
			if failed {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			if failed {
				return a.listFailed()
			}
			if !dry {
				defer func() { err = importer.DefaultFailLog().Track(args[0], err, Now()) }()
			}
			// Progress goes to stderr, only on a terminal; it is cleared
			// before anything is printed to stdout and on every exit.
			var sp *spinner
			begin := func() importer.Progress {
				if w := cmd.ErrOrStderr(); isTerminal(w) {
					sp = newSpinner(w)
					return sp.Set
				}
				return nil
			}
			end := func() {
				if sp != nil {
					sp.Stop()
					sp = nil
				}
			}
			defer end()
			n, res, err := importer.Prepare(a.cfg.CoursesPath(), args[0], slug, a.today(), a.fetch(), begin())
			end()
			if err != nil {
				return err
			}
			s := n.Summarize()
			fmt.Fprintf(a.out, "%s — %s · %d capítulos · %d lecciones · %s\n",
				res.Course.Title, res.Course.Teacher, s.Chapters, s.Lessons, core.FormatDuration(s.Total))
			if res.NoLessons {
				fmt.Fprintln(a.out, "aviso: la página no lista lecciones; capítulos con duración aproximada")
			}
			if res.Warning != "" {
				fmt.Fprintln(a.out, "aviso:", res.Warning)
			}
			if dry {
				fmt.Fprintln(a.out, "dry-run: no se escribió", a.rel(n.Path))
				_, err := a.out.Write(n.Bytes())
				return err
			}
			err = importer.Save(n, begin())
			end()
			if err != nil {
				return err
			}
			fmt.Fprintln(a.out, "escrito:", a.rel(n.Path))
			return nil
		},
	}
	c.Flags().BoolVar(&dry, "dry-run", false, "mostrar la nota sin escribirla")
	c.Flags().StringVar(&slug, "slug", "", "nombre del archivo (sin .md); por defecto, el de la fuente")
	c.Flags().BoolVar(&failed, "failed", false, "listar los cursos que fallaron al agregarse y siguen pendientes")
	c.MarkFlagsMutuallyExclusive("failed", "dry-run")
	c.MarkFlagsMutuallyExclusive("failed", "slug")
	return c
}

// listFailed prints the courses whose import failed (`learn add --failed`).
func (a *app) listFailed() error {
	list, err := importer.DefaultFailLog().Pending()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, "no hay cursos fallidos pendientes")
		return nil
	}
	for _, f := range list {
		msg := []rune(f.Err)
		if len(msg) > 160 {
			msg = append(msg[:159], '…')
		}
		fmt.Fprintf(a.out, "%s  %s\n    %s\n", f.Time, f.URL, string(msg))
	}
	return nil
}

func (a *app) lsCmd() *cobra.Command {
	var wish, catalog, done, dropped, all bool
	c := &cobra.Command{
		Use:   "ls",
		Short: "Listar cursos (por defecto, En curso)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, notes, err := a.load("")
			if err != nil {
				return err
			}
			want := map[string]bool{"wishlist": wish, "catalog": catalog, "done": done, "dropped": dropped}
			if !wish && !catalog && !done && !dropped {
				want["in-progress"] = true
			}
			first := true
			for _, st := range core.Statuses {
				if !all && !want[st] {
					continue
				}
				var group []*core.Note
				if st == "wishlist" {
					group = core.Wishlist(notes)
				} else {
					for _, n := range notes {
						if n.Status() == st {
							group = append(group, n)
						}
					}
				}
				if !first {
					fmt.Fprintln(a.out)
				}
				first = false
				fmt.Fprintf(a.out, "%s (%d)\n", core.StatusLabel(st), len(group))
				if len(group) > 0 {
					a.table(group, st == "wishlist")
				}
			}
			return nil
		},
	}
	c.Flags().BoolVar(&wish, "wish", false, "Mis deseos (por orden)")
	c.Flags().BoolVar(&catalog, "catalog", false, "Catálogo")
	c.Flags().BoolVar(&done, "done", false, "Terminados")
	c.Flags().BoolVar(&dropped, "dropped", false, "Abandonados")
	c.Flags().BoolVar(&all, "all", false, "todas las listas")
	return c
}

func (a *app) table(notes []*core.Note, order bool) {
	w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	head := "CURSO\t%\tLECCIÓN\tFALTA LECCIÓN\tFALTA CAPÍTULO\tFALTA CURSO\tTÍTULO"
	if order {
		head = "#\t" + head
	}
	fmt.Fprintln(w, head)
	for _, n := range notes {
		s := n.Summarize()
		lesson, lessonLeft, chapLeft := "–", "–", "–"
		if c := s.Current; c != nil {
			lesson = fmt.Sprintf("L%d", c.Num)
			if c.State == core.Started && c.Pos >= 0 {
				lesson += " " + core.FormatDuration(c.Pos)
			}
			if s.LessonLeft >= 0 {
				lessonLeft = core.FormatDuration(s.LessonLeft)
			}
			chapLeft = core.FormatHM(s.ChapterLeft)
		}
		row := fmt.Sprintf("%s\t%d%%\t%s\t%s\t%s\t%s\t%s", n.Slug(), s.Progress, lesson, lessonLeft, chapLeft, core.FormatHM(s.Remaining), n.Title())
		if order {
			p := "–"
			if n.Priority() > 0 {
				p = strconv.Itoa(n.Priority())
			}
			row = p + "\t" + row
		}
		fmt.Fprintln(w, row)
		for _, warn := range n.Warnings {
			fmt.Fprintf(w, "\taviso: %s\n", warn)
		}
	}
	w.Flush()
}

func (a *app) statusCmd(name, status, short string, withPos bool) *cobra.Command {
	use, args := name+" <curso>", cobra.ExactArgs(1)
	if withPos {
		use, args = name+" <curso> [n]", cobra.RangeArgs(1, 2)
	}
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  args,
		RunE: func(cmd *cobra.Command, args []string) error {
			pos := 0
			if len(args) == 2 {
				p, err := strconv.Atoi(args[1])
				if err != nil || p < 1 {
					return fmt.Errorf("lugar inválido %q", args[1])
				}
				pos = p
			}
			return a.setStatus(args[0], status, pos)
		},
	}
}

func (a *app) prioCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "prio <curso> <n>",
		Short: "Mover un curso de Mis deseos al lugar n (corre a los demás)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 {
				return fmt.Errorf("lugar inválido %q", args[1])
			}
			n, _, err := a.load(args[0])
			if err != nil {
				return err
			}
			if n.Status() != "wishlist" {
				return fmt.Errorf("%s no está en Mis deseos (usar `learn wish %s %d`)", n.Slug(), n.Slug(), p)
			}
			return a.setStatus(args[0], "wishlist", p)
		},
	}
}

func (a *app) setStatus(query, status string, pos int) error {
	n, notes, err := a.load(query)
	if err != nil {
		return err
	}
	changed, err := core.SetStatus(notes, n, status, pos, a.today())
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		fmt.Fprintf(a.out, "%s ya está en %s\n", n.Slug(), core.StatusLabel(status))
		return nil
	}
	return a.save(changed...)
}

func (a *app) removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <curso>",
		Short: "Quitar un curso del Catálogo que nunca se empezó (va a la papelera de Obsidian)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, _, err := a.load(args[0])
			if err != nil {
				return err
			}
			if err := core.CanRemove(n); err != nil {
				return err
			}
			in := cmd.InOrStdin()
			if !stdinIsTerminal(in) {
				return fmt.Errorf("no se quitó nada: la confirmación necesita una terminal interactiva")
			}
			fmt.Fprintf(a.out, "¿Quitar «%s» (%s) del Catálogo? La nota va a la papelera de Obsidian (.trash). [s/N]: ", n.Title(), n.Slug())
			line, _ := bufio.NewReader(in).ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(line)) {
			case "s", "si", "sí":
			default:
				fmt.Fprintln(a.out, "cancelado: no se quitó nada")
				return nil
			}
			dest, err := core.Remove(n, core.TrashPath(a.cfg.VaultPath))
			if err != nil {
				return err
			}
			fmt.Fprintf(a.out, "quitado: %s → %s\n", n.Slug(), a.rel(dest))
			return nil
		},
	}
}

func (a *app) markCmd() *cobra.Command {
	var o core.MarkOptions
	c := &cobra.Command{
		Use:   "mark <curso> <lección>",
		Short: "Marcar una lección: vista (suelta), --to hasta acá, --at minuto, --undo",
		Long: `Marca la lección <n> del curso.

  learn mark kube 19              lección suelta vista (✅ hoy)
  learn mark kube 19 --to         vistas todas las anteriores y la 19
  learn mark kube 19 --at 9:15    queda empezada [/] en el minuto 9:15
  learn mark kube 19 --at -3:45   ídem, con el tiempo restante
  learn mark kube 19 --to --at 9:15
  learn mark kube 19 --undo       vuelve a pendiente [ ]

Cada marca suma a la línea "manual" de hoy en ## Sesiones.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			num, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("número de lección inválido %q", args[1])
			}
			n, _, err := a.load(args[0])
			if err != nil {
				return err
			}
			o.Lesson, o.Date = num, a.today()
			items, err := n.Mark(o)
			if err != nil {
				return err
			}
			n.AddSessionItems(o.Date, items)
			if err := a.save(n); err != nil {
				return err
			}
			if len(items) > 0 {
				fmt.Fprintln(a.out, strings.Join(items, " · "))
			}
			return nil
		},
	}
	c.Flags().BoolVar(&o.To, "to", false, "marcar también todas las anteriores (hasta acá)")
	c.Flags().StringVar(&o.At, "at", "", "posición: 9:15 (transcurrido) o -3:45 (restante)")
	c.Flags().BoolVar(&o.Undo, "undo", false, "volver la lección a pendiente")
	return c
}

func (a *app) syncCmd() *cobra.Command {
	var dry bool
	c := &cobra.Command{
		Use:   "sync",
		Short: "Recalcular el resumen del frontmatter de todas las notas (después de editar a mano)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, notes, err := a.load("")
			if err != nil {
				return err
			}
			count := 0
			for _, n := range notes {
				for _, w := range n.Warnings {
					fmt.Fprintf(a.out, "aviso: %s: %s\n", n.Slug(), w)
				}
				changed, err := n.Recalc()
				if err != nil {
					return fmt.Errorf("%s: %w", n.Slug(), err)
				}
				if !changed {
					continue
				}
				count++
				if dry {
					fmt.Fprintln(a.out, "cambiaría:", a.rel(n.Path))
					continue
				}
				if err := core.Write(n); err != nil {
					return err
				}
				fmt.Fprintln(a.out, "escrito:", a.rel(n.Path))
			}
			fmt.Fprintf(a.out, "%d notas, %d con cambios\n", len(notes), count)
			return nil
		},
	}
	c.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué notas cambiarían sin escribir")
	return c
}

func (a *app) configCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Mostrar la configuración efectiva y de dónde sale cada valor",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := a.cfg
			state := "no existe (se usan los defaults)"
			if c.Loaded {
				state = "leído"
			}
			fmt.Fprintf(a.out, "archivo: %s (%s)\n", c.File, state)
			w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
			fmt.Fprintf(w, "vault_path\t%s\t(%s)\n", c.VaultPath, c.Sources["vault_path"])
			fmt.Fprintf(w, "courses_dir\t%s\t(%s)\n", c.CoursesDir, c.Sources["courses_dir"])
			fmt.Fprintf(w, "auto_mark\t%v\t(%s)\n", c.AutoMark, c.Sources["auto_mark"])
			fmt.Fprintf(w, "done_threshold\t%d\t(%s)\n", c.DoneThreshold, c.Sources["done_threshold"])
			yt := c.YtDlp
			if yt == "" {
				yt = "(PATH)"
			}
			fmt.Fprintf(w, "yt_dlp\t%s\t(%s)\n", yt, c.Sources["yt_dlp"])
			fmt.Fprintf(w, "yt_keep_langs\t%s\t(%s)\n", strings.Join(c.YtKeepLangs, ", "), c.Sources["yt_keep_langs"])
			fmt.Fprintf(w, "yt_lang\t%s\t(%s)\n", c.YtLang, c.Sources["yt_lang"])
			w.Flush()
			fmt.Fprintf(a.out, "carpeta de cursos: %s\n", c.CoursesPath())
			return nil
		},
	}
}
