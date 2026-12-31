package host

import (
	"errors"
	"fmt"
	"os"

	"github.com/Nwflower/reims-go/internal/config"
)

// ReadTargetConfig reads a selection while its caller holds the runtime locks.
// Only a missing profile inherits the setup choices. The caller publishes it
// after checking consent and installing any companion for a fresh setup.
func ReadTargetConfig(path string, prev *config.Config) (*config.Config, string, bool, error) {
	cfg, err := config.LoadExisting(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg = config.Default()
		cfg.Locale = prev.Locale
		cfg.QEMUASLR = prev.QEMUASLR
		return cfg, "", true, nil
	}
	if err != nil {
		return nil, "", false, fmt.Errorf("read %s: %w", path, err)
	}
	return cfg, cfg.DataRoot, false, nil
}
