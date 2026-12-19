package cmd

import (
	"fmt"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

func PrintProject(k string, e database.Editor, p database.Project) {
	fmt.Printf("ID:           \t%s\n", k)
	fmt.Printf("| Name:       \t'%s'\n", p.Name)
	fmt.Printf("| Alias:      \t'%s'\n", p.Alias)
	fmt.Printf("| Path:       \t'%s'\n", p.Path)
	fmt.Printf("| Editor:  \t'%s' (%s)\n", e.Name, p.EditorID)
}

var infoCmd = &cobra.Command{
	Use:     "info <keyword>",
	Short:   "Show information about project",
	Args:    cobra.ExactArgs(1),
	Aliases: []string{"get"},
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		keyword := args[0]

		k, p, err := db.FindProject(keyword)
		if err != nil {
			return err
		}

		_, e, err := db.FindEditor(p.EditorID)
		if err != nil {
			return err
		}

		PrintProject(k, e, p)

		return nil
	},
}
