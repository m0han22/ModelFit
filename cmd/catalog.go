package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"modelpilot/internal/catalog"
)

var (
	dataDir     string
	catalogFile string
	quantsFile  string
)

// AppCatalog is the resolved model + quants catalog: embedded by default, or loaded from disk when
// --data-dir or --catalog/--quants is set. Populated when needsCatalogLoad applies (see persistentPreRun).
var AppCatalog *catalog.Catalog

func init() {
	rootCmd.PersistentFlags().StringVar(&dataDir, "data-dir", "",
		"directory containing models.json and quants.json (overrides embedded catalog; paths relative to CWD or absolute)")
	rootCmd.PersistentFlags().StringVar(&catalogFile, "catalog", "",
		"path to models.json (requires --quants; same schema as embedded; paths relative to CWD or absolute)")
	rootCmd.PersistentFlags().StringVar(&quantsFile, "quants", "",
		"path to quants.json (requires --catalog)")
}

func loadCatalog() error {
	switch {
	case dataDir != "" && (catalogFile != "" || quantsFile != ""):
		return fmt.Errorf("cannot combine --data-dir with --catalog/--quants")
	case dataDir != "":
		c, err := catalog.Load(dataDir)
		if err != nil {
			return err
		}
		AppCatalog = c
		return nil
	case catalogFile != "" || quantsFile != "":
		if catalogFile == "" || quantsFile == "" {
			return fmt.Errorf("--catalog and --quants must both be set when overriding file paths")
		}
		c, err := catalog.LoadFiles(catalogFile, quantsFile)
		if err != nil {
			return err
		}
		AppCatalog = c
		return nil
	default:
		c, err := catalog.OpenDefault()
		if err != nil {
			return fmt.Errorf("embedded catalog: %w", err)
		}
		AppCatalog = c
		return nil
	}
}

func needsCatalogLoad(cmd *cobra.Command) bool {
	if dataDir != "" || catalogFile != "" || quantsFile != "" {
		return true
	}
	return needsConfig(cmd)
}
