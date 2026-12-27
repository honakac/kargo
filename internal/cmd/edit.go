package cmd

import (
	"fmt"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit <keyword>",
	Short: "Edit information about project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		keyword := args[0]

		k, p, err := db.FindProject(keyword)
		if err != nil {
			return err
		}

		if s, _ := cmd.Flags().GetString("name"); s != "" {
			p.Name = s
		}
		if s, _ := cmd.Flags().GetString("alias"); s != "" {
			p.Alias = s
		}
		if s, _ := cmd.Flags().GetString("path"); s != "" {
			p.Path = s
		}
		if s, _ := cmd.Flags().GetString("editor"); s != "" {
			ke, _, err := db.FindEditor(s)
			if err != nil {
				return err
			}

			p.EditorID = ke
		}

		if db.Projects[k] == p {
			fmt.Println("Without changes")
		}

		db.Projects[k] = p

		return nil
	},
}

func init() {
	editCmd.Flags().StringP("name", "n", "", "Name of project")
	editCmd.Flags().StringP("path", "p", "", "Path to project")
	editCmd.Flags().StringP("alias", "a", "", "Alias of project")
	editCmd.Flags().StringP("editor", "e", "", "Project editor (keyword)")
}
