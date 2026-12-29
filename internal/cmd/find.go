package cmd

import (
	"strings"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

func projectContainsWord(k string, p database.Project, w string) bool {
	return strings.Contains(k, w) || strings.Contains(p.Alias, w) || strings.Contains(p.Name, w) || strings.Contains(p.Path, w)
}

var findCmd = &cobra.Command{
	Use:   "find <project word>",
	Short: "Find a project by word from the information (from ID, alias, name, path)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		word := args[0]

		for k, p := range db.Projects {
			if projectContainsWord(k, p, word) {
				_, e, err := db.FindEditor(p.EditorID)
				if err != nil {
					return err
				}

				PrintProject(k, e, p)
			}
		}

		return nil
	},
}
