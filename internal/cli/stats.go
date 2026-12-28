package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/fdbiondi/learning-tracker/internal/core"
)

func (a *app) statsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Horas de los últimos 7 días, ritmo de 4 semanas y llegada estimada de En curso y Mis deseos",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, notes, err := a.load("")
			if err != nil {
				return err
			}
			st := core.ComputeStats(notes, Now())
			fmt.Fprintf(a.out, "últimos 7 días: %s · ritmo 4 sem: %s/sem\n", core.FormatShort(st.Week), core.FormatShort(st.Pace))

			fmt.Fprintf(a.out, "\nSellos de la semana (%d)\n", len(st.Stamps))
			w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
			for _, s := range st.Stamps {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Date, s.Note.Slug(), strings.Join(s.Items, " · "), timeOrDash(s.Sec))
			}
			w.Flush()

			arrivals := func(label string, list []*core.Note, rank bool) {
				fmt.Fprintf(a.out, "\n%s (%d)\n", label, len(list))
				w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
				for i, n := range list {
					ar := st.Arrivals[n]
					when := "–"
					if !ar.Date.IsZero() {
						when = core.FormatArrival(ar.Date, Now(), true)
					}
					row := fmt.Sprintf("%s\tfalta %s\tllega %s", n.Slug(), core.FormatShort(ar.Remaining), when)
					if rank {
						row = fmt.Sprintf("%d\t%s", i+1, row)
					}
					fmt.Fprintln(w, row)
				}
				w.Flush()
			}
			arrivals("En curso", st.Salidas, false)
			arrivals("Mis deseos", core.Wishlist(notes), true)
			return nil
		},
	}
}

func timeOrDash(sec int) string {
	if sec <= 0 {
		return "–"
	}
	return core.FormatShort(sec)
}
