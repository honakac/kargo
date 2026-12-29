package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/honakac/kargo/internal/database"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

var importCmd = &cobra.Command{
	Use:   "import <path to file>",
	Short: "Import database from file (support .json, .yaml, .toml)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db := cmd.Context().Value(dbCtxKey{}).(*database.DB)

		method := strings.TrimPrefix(filepath.Ext(args[0]), ".")

		in, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}

		var out database.DBFile

		switch method {
		case "json":
			err = json.Unmarshal(in, &out)
		case "yaml":
			err = yaml.Unmarshal(in, &out)
		case "toml":
			err = toml.Unmarshal(in, &out)
		default:
			return fmt.Errorf("unknown method '%s'", method)
		}
		if err != nil {
			return err
		}

		db.DBFile = out

		return nil
	},
}
