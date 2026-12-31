package runtime

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/Nwflower/reims-go/internal/envutil"
	"github.com/Nwflower/reims-go/internal/host"
)

// BuildChildEnv returns an environment isolated under cfg.DataRoot for invoking runtime tools.
func BuildChildEnv(cfg *config.Config, rt Installed) []string {
	_ = os.MkdirAll(cfg.TempDir(), 0o755)
	return BuildChildEnvReadOnly(cfg, rt)
}

// BuildChildEnvReadOnly preserves the edition's isolated tool paths without
// creating the library's temporary directory on an inspection.
func BuildChildEnvReadOnly(cfg *config.Config, rt Installed) []string {
	binDir := filepath.Join(rt.Dir, "bin")
	tmpDir := cfg.TempDir()
	// Redirect TEMP/TMP/TMPDIR into DataRoot so QEMU's snapshot=on temporary
	// overlay does not write into C:\Users\<non-ASCII>\AppData\Local\Temp
	// (MinGW QEMU's open() fails with ENOENT on non-ASCII Windows usernames).
	overrides := map[string]string{
		"XDG_CONFIG_HOME": cfg.XDGConfigDir(),
		"XDG_DATA_HOME":   cfg.XDGDataDir(),
		"XDG_CACHE_HOME":  cfg.XDGCacheDir(),
		"TEMP":            tmpDir,
		"TMP":             tmpDir,
		"TMPDIR":          tmpDir,
	}
	// reims-ctl gives these overrides precedence over XDG. An inherited
	// development environment must never redirect an edition VM to another tree.
	if runtime.GOOS == "windows" && rt.Manifest.Publisher == "tamseno" && rt.Manifest.EffectiveKind() == DefaultKind {
		overrides["REIMS_CTL_CONFIG_DIR"] = filepath.Join(cfg.XDGConfigDir(), "reims-ctl")
		overrides["REIMS_CTL_DATA_DIR"] = filepath.Join(cfg.XDGDataDir(), "reims-ctl")
		overrides["REIMS_CTL_UTIL"] = rt.ReimsUtilPath()
	}
	if envName := rt.runtimeSpec().ControlQemuEnv; envName != "" {
		overrides[envName] = rt.QemuPath()
	}
	if rt.BundledWith != "" {
		overrides["REIMS_CTL_UTIL"] = rt.ReimsUtilPath()
	}
	if libDir := filepath.Join(rt.Dir, "lib"); runtime.GOOS != "windows" {
		if st, err := os.Stat(libDir); err == nil && st.IsDir() {
			if current := os.Getenv("LD_LIBRARY_PATH"); current != "" {
				overrides["LD_LIBRARY_PATH"] = libDir + string(os.PathListSeparator) + current
			} else {
				overrides["LD_LIBRARY_PATH"] = libDir
			}
		}
	}
	host.ConfigureVulkanDrivers()
	return envutil.MergeEnv(os.Environ(), overrides, binDir)
}
