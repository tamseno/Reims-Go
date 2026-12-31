package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Nwflower/reims-go/internal/config"
)

// The edition build pins both fields in the executable. A random archive
// next to an upstream or development build is never considered for setup.
var (
	CompanionCommit string
	CompanionSHA256 string
)

// InstallCompanionLocked installs an edition's pinned companion while the
// caller holds the target's selection lock across first-launch setup.
func InstallCompanionLocked(ctx context.Context, cfg *config.Config) error {
	if CompanionCommit == "" || HostRuntimePlatform() != "windows-x86_64" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return seedCompanionLocked(ctx, cfg, filepath.Dir(exe), CompanionCommit, CompanionSHA256)
}

func unconfigured(cfg *config.Config, staging string) (bool, error) {
	if cfg.ActiveRuntime != "" || cfg.QEMUASLR {
		return false, nil
	}
	for _, name := range []string{"reims-go.json", MultiKindStateFile} {
		_, err := os.Lstat(filepath.Join(cfg.DataRoot, name))
		if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
	}
	entries, err := os.ReadDir(cfg.RuntimesDir())
	if err != nil {
		return false, err
	}
	for _, item := range entries {
		if item.Name() == staging {
			continue
		}
		if item.IsDir() || item.Type()&os.ModeSymlink != 0 {
			return false, nil
		}
	}
	return true, nil
}

func seedCompanionLocked(ctx context.Context, cfg *config.Config, dir, commit, digest string) error {
	if !isSafeRuntimeSegment(commit) || len(digest) != 2*sha256.Size {
		return errors.New("invalid runtime build pin")
	}
	name := HostRuntimeArchiveName(commit)
	src, err := os.Open(filepath.Join(dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil // Standalone EXE, continue through the online wizard.
	}
	if err != nil {
		return err
	}
	defer src.Close()
	if ok, err := unconfigured(cfg, ""); !ok || err != nil {
		return err
	}
	// Hash a private snapshot, then extract that same snapshot. Never trust
	// a checksum supplied alongside the archive.
	tmp, err := os.CreateTemp(cfg.TempDir(), "companion-*.tar.zst")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(tmp, h), src)
	if err := errors.Join(copyErr, tmp.Close()); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != digest {
		return fmt.Errorf("%s: SHA256 mismatch", name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err = installArchive(cfg, tmp.Name(), commit, nil)
	return err
}
