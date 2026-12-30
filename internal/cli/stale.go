package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/reminder"
)

// notify shows a desktop notification (replaced in tests).
var notify = func(summary, body string) error {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return errors.New("no se encontró notify-send (paquete libnotify)")
	}
	return exec.Command(path, "--app-name=learn", summary, body).Run()
}

// systemctl runs "systemctl --user" (replaced in tests).
var systemctl = func(args ...string) error {
	out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %v: %w: %s", args, err, out)
	}
	return nil
}

// executable is the resolved path of this binary (replaced in tests).
var executable = func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// staleCmd is "learn stale [--notify]": the in-progress courses idle for 3
// days or more.
func (a *app) staleCmd() *cobra.Command {
	var doNotify bool
	c := &cobra.Command{
		Use:   "stale",
		Short: "Cursos En curso quietos (3 días o más sin avance)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, notes, err := a.load("")
			if err != nil {
				return err
			}
			list := core.Stale(notes, Now())
			if doNotify {
				if len(list) == 0 {
					return nil
				}
				summary, body := core.StaleMessage(list)
				return notify(summary, body)
			}
			if len(list) == 0 {
				fmt.Fprintln(a.out, "no hay cursos quietos")
				return nil
			}
			for _, s := range list {
				fmt.Fprintf(a.out, "%s  %s  %s\n", s.Note.Slug(), core.StaleLabel(s.Days), s.Note.Title())
			}
			return nil
		},
	}
	c.Flags().BoolVar(&doNotify, "notify", false, "mandar una notificación de la compu con todos juntos (nada si no hay)")
	return c
}

// reminderCmd is "learn reminder install|uninstall": the daily 9:00 timer.
func (a *app) reminderCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "reminder",
		Short: "Aviso diario de cursos quietos (timer de systemd --user, 9:00)",
	}
	var force, dry bool
	install := &cobra.Command{
		Use:   "install",
		Short: "Escribir learn-stale.service/.timer y activar el timer",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			exe, err := executable()
			if err != nil {
				return err
			}
			dir, err := reminder.UnitDir()
			if err != nil {
				return err
			}
			files, err := reminder.Install(dir, exe, force, dry)
			if err != nil {
				return err
			}
			for _, f := range files {
				fmt.Fprintf(a.out, "%s: %s\n", f.Path, f.Result)
			}
			if dry {
				return nil
			}
			if err := systemctl("daemon-reload"); err != nil {
				return err
			}
			return systemctl("enable", "--now", reminder.TimerName)
		},
	}
	install.Flags().BoolVar(&force, "force", false, "reescribir los archivos si difieren")
	install.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué haría sin escribir")
	uninstall := &cobra.Command{
		Use:   "uninstall",
		Short: "Desactivar el timer y borrar los archivos",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := reminder.UnitDir()
			if err != nil {
				return err
			}
			if !dry {
				// Not enabled / not installed is fine.
				_ = systemctl("disable", "--now", reminder.TimerName)
			}
			files, err := reminder.Uninstall(dir, dry)
			if err != nil {
				return err
			}
			for _, f := range files {
				fmt.Fprintf(a.out, "%s: %s\n", f.Path, f.Result)
			}
			if dry {
				return nil
			}
			return systemctl("daemon-reload")
		},
	}
	uninstall.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué haría sin borrar")
	c.AddCommand(install, uninstall)
	return c
}
