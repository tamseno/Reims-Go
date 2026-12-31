package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Nwflower/reims-go/internal/config"
)

func TestCompanionFreshAndExisting(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{DataRoot: t.TempDir(), RuntimeChannel: "alpha"}
	if err := cfg.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	const rev = "123456abc"
	bad := strings.Repeat("0", 64)
	seed := func(hash string) error {
		release, err := LockSelection(t.Context(), cfg.RuntimesDir())
		if err != nil {
			return err
		}
		defer release()
		return seedCompanionLocked(t.Context(), cfg, dir, rev, hash)
	}
	if err := seed(bad); err != nil || cfg.ActiveRuntime != "" {
		t.Fatal("standalone exe should allow online install", err)
	}
	m := Manifest{SchemaVersion: 2, Commit: rev, Publisher: "tamseno", Platform: HostRuntimePlatform(),
		Capabilities: []string{"windows-dcomp-high-refresh"},
		SHA256:       map[string]string{testQemuRel(): sha256Hex("qemu"), testControlRel(): sha256Hex("ctl")}}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, HostRuntimeArchiveName(rev))
	writeTestTarZst(t, path, []tarEntry{
		{name: "manifest.json", body: string(data)},
		{name: testQemuRel(), body: "qemu"},
		{name: testControlRel(), body: "ctl"},
	})
	if err := seed(bad); err == nil || IsInstalled(cfg, rev) {
		t.Fatal("untrusted archive was accepted")
	}
	hash, err := fileSHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := seed(hash); err != nil {
		t.Fatal(err)
	}
	inst, err := ResolveActive(cfg)
	if err != nil || inst == nil || inst.Commit != rev || !inst.Active || cfg.ActiveRuntime != rev {
		t.Fatalf("not activated: %+v %v", inst, err)
	}
	t.Setenv("REIMS_CTL_CONFIG_DIR", "inherited")
	t.Setenv("REIMS_CTL_DATA_DIR", "inherited")
	env := BuildChildEnv(cfg, *inst)
	if !slices.Equal(env, BuildChildEnvReadOnly(cfg, *inst)) {
		t.Fatal("runtime inspection and launch must resolve the same edition paths")
	}
	for key, value := range map[string]string{
		"REIMS_CTL_CONFIG_DIR": filepath.Join(cfg.XDGConfigDir(), "reims-ctl"),
		"REIMS_CTL_DATA_DIR":   filepath.Join(cfg.XDGDataDir(), "reims-ctl"),
		"REIMS_CTL_UTIL":       inst.ReimsUtilPath(),
	} {
		if !slices.Contains(env, key+"="+value) || slices.Contains(env, key+"=inherited") {
			t.Errorf("missing isolated %s", key)
		}
	}
	cfg.ActiveRuntime = ""
	if err := seed(bad); err != nil || cfg.ActiveRuntime != "" {
		t.Fatal("existing folder must skip the bundled installer", err)
	}
	if items, err := os.ReadDir(cfg.TempDir()); err != nil || len(items) != 0 {
		t.Fatalf("temporary file leaked: %v %v", items, err)
	}
}
