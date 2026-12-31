package host

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/Nwflower/reims-go/internal/dataroot"
	"github.com/Nwflower/reims-go/internal/host"
	"github.com/Nwflower/reims-go/internal/i18n"
)

func TestValidateAndCheckDataRoot(t *testing.T) {
	if err := ValidateDataRoot("", i18n.EnUS); err == nil {
		t.Fatal("expected error for empty path")
	}
	if err := ValidateDataRoot("relative/path", i18n.EnUS); err == nil {
		t.Fatal("expected error for relative path")
	}
	dir := t.TempDir()
	if err := ValidateDataRoot(filepath.Join(dir, "a,b"), i18n.EnUS); err == nil {
		t.Fatal("expected error for comma in path")
	}
	if err := ValidateDataRoot(dir, i18n.EnUS); err != nil {
		t.Fatalf("valid dir rejected: %v", err)
	}
	if err := CheckWritable(dir); err != nil {
		t.Fatalf("CheckWritable failed: %v", err)
	}
	check := CheckDataRoot(dir, i18n.EnUS)
	if check.Error != "" || check.HasConfig {
		t.Fatalf("unexpected initial CheckDataRoot: %+v", check)
	}
	if err := os.WriteFile(filepath.Join(dir, "reims-go.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if check = CheckDataRoot(dir, i18n.EnUS); !check.HasConfig {
		t.Fatal("expected HasConfig=true when reims-go.json exists")
	}
}

func TestBuildHostFactsAndDoctorSnapshot(t *testing.T) {
	rep := host.Report{
		OS:             "windows",
		Arch:           "amd64",
		WHPX:           host.WHPXReady,
		RecommendedGPU: &host.GPUInfo{Kind: "discrete"},
		MemorySpec:     &host.HostMemorySpec{SpeedMHz: 5600, MemoryType: 34},
	}
	facts := BuildHostFacts(rep, []string{"vgpu"})
	if facts["host.gpu_kind"] != "discrete" || facts["host.memory_speed_mhz"] != 5600 {
		t.Fatalf("unexpected facts: %+v", facts)
	}

	cfg := &config.Config{DataRoot: t.TempDir()}
	snap := InspectDoctor(context.Background(), cfg, dataroot.Status{Dir: cfg.DataRoot}, func(context.Context) *host.AppleVirtualizationStatus {
		return &host.AppleVirtualizationStatus{Ready: true}
	})
	if snap.Host.AppleVirtualization == nil || !snap.Host.AppleVirtualization.Ready {
		t.Fatalf("expected probed AppleVirtualization status, got %+v", snap.Host.AppleVirtualization)
	}
}

func TestReadTargetConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reims-go.json")
	prev := config.Default()
	prev.Locale, prev.QEMUASLR = i18n.EnUS, true
	cfg, old, fresh, err := ReadTargetConfig(path, prev)
	if err != nil || !fresh || old != "" || cfg.Locale != prev.Locale || !cfg.QEMUASLR {
		t.Fatalf("new profile first read failed, fresh=%v err=%v", fresh, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("inspection wrote a configuration")
	}
	cfg.DataRoot = filepath.Join(t.TempDir(), "original")
	cfg.ActiveRuntime, cfg.QEMUASLR = "pinned", false
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	current, root, fresh, err := ReadTargetConfig(path, prev)
	if err != nil || fresh || root != cfg.DataRoot || current.QEMUASLR || current.ActiveRuntime != "pinned" {
		t.Fatalf("existing selection not preserved, fresh=%v err=%v", fresh, err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, fresh, err := ReadTargetConfig(path, prev); fresh || err == nil {
		t.Fatal("a broken existing profile must not be treated as a new installation")
	}
}
