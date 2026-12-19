package cmd

import (
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "Print list of projects",
	Aliases: []string{"ls"},
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		for k, project := range db.Projects {
			_, editor, err := db.FindEditor(project.EditorID)
			if err != nil {
				return err
			}

			PrintProject(k, editor, project)
		}

		return nil
	},
}
