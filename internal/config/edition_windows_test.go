package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEditionIsNotUpstream(t *testing.T) {
	isolate(t)
	dir := filepath.Join(os.Getenv("APPDATA"), "reims-go")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "location.json"), []byte(`{"data_root":"upstream"}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, setup, err := Resolve()
	if err != nil || !setup || cfg.DataRoot == "upstream" || cfg.AutoPinPCores || cfg.QEMUASLR {
		t.Fatalf("unsafe defaults %+v, setup=%v err=%v", cfg, setup, err)
	}
	if filepath.Base(filepath.Dir(LocationPath())) != WindowsEditionDir {
		t.Fatalf("wrong location: %s", LocationPath())
	}
}
