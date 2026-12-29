package cmd

import (
	"github.com/spf13/cobra"
)

var editorCmd = &cobra.Command{
	Use:   "editor",
	Short: "Managing editors",
}

func init() {
	editorCmd.AddCommand(
		editorListCmd,
		editorAddCmd,
		editorRmCmd,
		editorInfoCmd,
		editorEditCmd,
	)
}
