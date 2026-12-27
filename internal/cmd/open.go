package cmd

import (
	"os/exec"
	"slices"
	"strings"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

func openProject(e database.Editor, p database.Project) error {
	execArgs := slices.Clone(e.Args)
	for i, arg := range execArgs {
		execArgs[i] = strings.ReplaceAll(arg, "{PROJECT_PATH}", p.Path)
	}

	exe := exec.Command(e.Exec, execArgs...)
	if err := exe.Start(); err != nil {
		return err
	}

	return nil
}

var openCmd = &cobra.Command{
	Use:   "open <keyword>",
	Short: "Open project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		pk, p, err := db.FindProject(args[0])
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

		db.LatestProject = pk

		return nil
	},
}

func init() {
	openCmd.Flags().StringP("editor", "e", "", "Open project with another editor")
}
