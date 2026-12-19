package cmd

import (
	"fmt"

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

			fmt.Printf("ID:           \t%s\n", k)
			fmt.Printf("| Name:       \t'%s'\n", project.Name)
			fmt.Printf("| Alias:      \t'%s'\n", project.Alias)
			fmt.Printf("| Path:       \t'%s'\n", project.Path)
			fmt.Printf("| Editor:  \t'%s' (%s)\n", editor.Name, project.EditorID)
		}

		return nil
	},
}
