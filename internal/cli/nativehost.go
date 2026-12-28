package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/config"
	"github.com/fdbiondi/learning-tracker/internal/importer/masterdev"
	"github.com/fdbiondi/learning-tracker/internal/nativehost"
)

// nativeHostCmd is "learn native-host": the Native Messaging host Chrome
// starts (it passes the extension origin as argument). Stdout carries only
// the protocol, so config errors are answered as JSON instead of exiting.
func (a *app) nativeHostCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "native-host [origen]",
		Short: "Host de Native Messaging para la extensión (lo ejecuta Chrome)",
		Args:  cobra.ArbitraryArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			a.out = cmd.OutOrStdout()
			a.cfg, a.cfgErr = config.Load(a.vaultFlag)
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			h := &nativehost.Handler{Cfg: a.cfg, CfgErr: a.cfgErr, Now: Now, Fetch: func(u string) (*masterdev.Result, error) { return a.fetch()(u, nil) }}
			return nativehost.Serve(cmd.InOrStdin(), cmd.OutOrStdout(), h)
		},
	}
	c.AddCommand(a.nativeHostInstallCmd())
	return c
}

func (a *app) nativeHostInstallCmd() *cobra.Command {
	var force, dry bool
	c := &cobra.Command{
		Use:   "install",
		Short: "Registrar el host en Google Chrome (manifest en ~/.config/google-chrome/NativeMessagingHosts/)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			if exe, err = filepath.EvalSymlinks(exe); err != nil {
				return err
			}
			dir, err := nativehost.ManifestDir()
			if err != nil {
				return err
			}
			path, result, err := nativehost.Install(dir, exe, force, dry)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.out, "%s: %s\n", path, result)
			fmt.Fprintf(a.out, "binario: %s\nextensión: chrome-extension://%s/\n", exe, nativehost.ExtensionID)
			return nil
		},
	}
	c.Flags().BoolVar(&force, "force", false, "reescribir el manifest si difiere")
	c.Flags().BoolVar(&dry, "dry-run", false, "mostrar qué haría sin escribir")
	return c
}
