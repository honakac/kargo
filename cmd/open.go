package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
)

var openCmd = &cobra.Command{
	Use:   "open <keyword>",
	Short: "Open project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		i, p := db.FindProject(args[0])
		if i == -1 {
			fmt.Fprintf(os.Stderr, "Project not found by keyword '%s'\n", args[0])
			os.Exit(1)
		}

		i, e := db.FindEditor(p.EditorID)
		if i == -1 {
			fmt.Fprintf(os.Stderr, "Editor not found by keyword '%s'\n", args[0])
			os.Exit(1)
		}

		execArgs := slices.Clone(e.Args)
		for i, arg := range execArgs {
			execArgs[i] = strings.ReplaceAll(arg, "{PROJECT_PATH}", p.Path)
		}

		exe := exec.Command(e.Exec, execArgs...)
		if err := exe.Start(); err != nil {
			log.Fatal(err)
		}

		return nil
	},
}
