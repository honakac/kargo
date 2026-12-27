package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var pruneCmd = &cobra.Command{
	Use:     "prune all|projects|editors",
	Short:   "Clean up projects/editors whose paths are no longer available.",
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"clean"},
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		cleanProjects := false
		cleanEditors := false

		switch args[0] {
		case "all":
			cleanEditors, cleanProjects = true, true
		case "projects":
			cleanProjects = true
		case "editors":
			cleanEditors = true
		default:
			return fmt.Errorf("unknown target: %s", args[0])
		}

		if cleanProjects {
			c := 0

			for k, p := range db.Projects {
				if _, err := os.Stat(p.Path); errors.Is(err, os.ErrNotExist) {
					delete(db.Projects, k)

					c += 1
				}
			}

			fmt.Printf("%d project records have been deleted\n", c)
		}
		if cleanEditors {
			c := 0

			for k, p := range db.Editors {
				if _, err := os.Stat(p.Exec); errors.Is(err, os.ErrNotExist) {
					delete(db.Editors, k)

					c += 1
				}
			}

			fmt.Printf("%d editor records have been deleted\n", c)
		}

		return nil
	},
}
