// Package cli implements the "learn" command (cobra).
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/config"
	"github.com/fdbiondi/learning-tracker/internal/core"
)

// Now is the clock (replaced in tests).
var Now = time.Now

type app struct {
	vaultFlag string
	cfg       *config.Config
	cfgErr    error // only native-host tolerates a config error
	out       io.Writer
}

// NewRoot builds the command tree.
func NewRoot() *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use:           "learn",
		Short:         "Learning Tracker: cursos como notas markdown en el vault de Obsidian",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			a.out = cmd.OutOrStdout()
			cfg, err := config.Load(a.vaultFlag)
			if err != nil {
				return err
			}
			a.cfg = cfg
			return nil
		},
	}
	root.PersistentFlags().StringVar(&a.vaultFlag, "vault", "", "ruta del vault (pisa config y "+config.EnvVault+")")
	root.AddCommand(
		a.initCmd(), a.addCmd(), a.nativeHostCmd(), a.lsCmd(), a.markCmd(), a.syncCmd(), a.configCmd(), a.prioCmd(), a.statsCmd(), a.tuiCmd(), a.desktopEntryCmd(), a.removeCmd(), a.staleCmd(), a.reminderCmd(),
		a.statusCmd("wish", "wishlist", "Pasar a Mis deseos ([n] = lugar, 1 = próximo; sin n va al final)", true),
		a.statusCmd("start", "in-progress", "Pasar a En curso (pone started si está vacío)", false),
		a.statusCmd("done", "done", "Pasar a Terminados (pone finished si está vacío)", false),
		a.statusCmd("drop", "dropped", "Pasar a Abandonados", false),
		a.statusCmd("catalog", "catalog", "Volver al Catálogo", false),
	)
	return root
}

// Execute runs the CLI.
func Execute() {
	root := NewRoot()
	root.SetArgs(hostArgs(os.Args[1:]))
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// hostArgs maps Chrome's invocation of the native host to "native-host".
// The manifest "path" cannot carry arguments, so Chrome runs
// "learn chrome-extension://<id>/" (the origin is always the first argument).
func hostArgs(args []string) []string {
	if len(args) > 0 && strings.HasPrefix(args[0], "chrome-extension://") {
		return append([]string{"native-host"}, args...)
	}
	return args
}

func (a *app) today() string { return Now().Format("2006-01-02") }

func (a *app) store() core.Store { return core.Store{Dir: a.cfg.CoursesPath()} }

// load lists the courses and resolves query.
func (a *app) load(query string) (*core.Note, []*core.Note, error) {
	if _, err := os.Stat(a.cfg.CoursesPath()); err != nil {
		return nil, nil, fmt.Errorf("no existe la carpeta de cursos %s (ver `learn config`)", a.cfg.CoursesPath())
	}
	notes, errs := a.store().List()
	for _, e := range errs {
		fmt.Fprintln(a.out, "aviso:", e)
	}
	if query == "" {
		return nil, notes, nil
	}
	n, err := core.Find(notes, query)
	return n, notes, err
}

// save recalculates and writes notes, printing each path.
func (a *app) save(notes ...*core.Note) error {
	for _, n := range notes {
		if _, err := n.Recalc(); err != nil {
			return fmt.Errorf("%s: %w", n.Slug(), err)
		}
		if err := core.Write(n); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "escrito:", a.rel(n.Path))
	}
	return nil
}

func (a *app) rel(path string) string {
	if r, err := filepath.Rel(a.cfg.VaultPath, path); err == nil {
		return r
	}
	return path
}
