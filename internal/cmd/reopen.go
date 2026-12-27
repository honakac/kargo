package cmd

import (
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Open the latest project",
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		_, p, err := db.FindProject(db.LatestProject)
		if err != nil {
			return err
		}

		editorKeyword := p.EditorID
		if s, _ := cmd.Flags().GetString("editor"); s != "" {
			editorKeyword = s
		}

		_, e, err := db.FindEditor(editorKeyword)
		if err != nil {
			return err
		}

		if err := openProject(e, p); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	reopenCmd.Flags().StringP("editor", "e", "", "Open project with another editor")
}
