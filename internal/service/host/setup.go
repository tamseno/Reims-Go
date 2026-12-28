package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/Nwflower/reims-go/internal/i18n"
	rt "github.com/Nwflower/reims-go/internal/runtime"
)

// SetupDataRoot prepares a writable folder and returns its previous recorded
// location for VM relocation. Only a new profile may import a companion.
func SetupDataRoot(ctx context.Context, dir string, locale i18n.Locale) (*config.Config, string, error) {
	cfgPath := filepath.Join(dir, "reims-go.json")
	_, existingCfgErr := os.Stat(cfgPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, "", fmt.Errorf("read %s: %w", cfgPath, err)
	}
	recordedOldRoot := ""
	if existingCfgErr == nil {
		recordedOldRoot = cfg.DataRoot
	}
	cfg.DataRoot = dir
	if existingCfgErr != nil {
		cfg.Locale = locale // a new folder keeps the language picked on this screen
	}
	if err := cfg.EnsureDirs(); err != nil {
		return nil, "", err
	}
	if err := CheckWritable(dir); err != nil {
		return nil, "", err
	}
	if os.IsNotExist(existingCfgErr) {
		if err := rt.InstallCompanion(ctx, cfg); err != nil {
			return nil, "", fmt.Errorf("offline runtime: %w", err)
		}
	}
	if err := rt.SavePreferences(cfg); err != nil {
		return nil, "", err
	}
	return cfg, recordedOldRoot, nil
}
