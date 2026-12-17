package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm <keyword>",
	Short: "Remove project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		i, _ := db.FindProject(args[0])
		if i == -1 {
			fmt.Fprintf(os.Stderr, "Project not found by keyword '%s'\n", args[0])
			os.Exit(1)
		}

		db.Projects = slices.Delete(db.Projects, i, i+1)

		return nil
	},
}
