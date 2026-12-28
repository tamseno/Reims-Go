package reims

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Nwflower/reims-go/internal/host"
	rt "github.com/Nwflower/reims-go/internal/runtime"
	"github.com/Nwflower/reims-go/internal/vmstart"
)

func TestHighRefreshRequiresWindowsAndRuntimeCapability(t *testing.T) {
	windows := host.Capabilities{WindowsRuntime: true}
	current := rt.Manifest{Kind: rt.DefaultKind, Capabilities: []string{"windows-dcomp-high-refresh"}}
	legacy := rt.Manifest{Kind: rt.DefaultKind, Capabilities: []string{"display-fixed-mode", "window-aspect-lock"}}
	other := current
	other.Kind = rt.StambhaKind
	if !supportsHighRefresh(windows, current) || supportsHighRefresh(windows, legacy) ||
		supportsHighRefresh(windows, other) || supportsHighRefresh(host.Capabilities{}, current) {
		t.Fatal("high refresh requires both the Windows host facility and the vGPU capability")
	}
}

func TestPrepareHighRefreshPreservesDisplayChoices(t *testing.T) {
	const path = "REIMS_VGPU_DISPLAY_PATH=dcomp"
	const mode = "REIMS_VGPU_KEEP_GUEST_MODE=1"
	const window = "REIMS_VGPU_WINDOW_BORDERLESS=0"
	for _, tc := range []struct {
		name                string
		off, legacy, svga   bool
		borderless          bool
		manual              string
		inherited, appended []string
	}{
		{name: "existing VM or fresh install", off: true},
		{name: "unsupported after runtime switch", legacy: true},
		{name: "VMware", svga: true},
		{name: "standard window", appended: []string{path, window, mode}},
		{name: "fullscreen stays fullscreen", borderless: true, appended: []string{path}},
		{name: "manual VM path", manual: "reims_vgpu_display_path = 'auto'"},
		{name: "manual process path", inherited: []string{"REIMS_VGPU_DISPLAY_PATH=vulkan"}},
		{name: "legacy copy path", manual: "REIMS_VGPU_DESKTOP_COPY = '1'"},
		{name: "manual window", manual: "REIMS_VGPU_WINDOW_BORDERLESS = '0'", appended: []string{path, mode}},
		{name: "explicit empty guest mode", manual: "REIMS_VGPU_KEEP_GUEST_MODE = ''", appended: []string{path, window}},
		{name: "plugin guest mode", inherited: []string{"reims_vgpu_keep_guest_mode=0"}, appended: []string{path, window}},
		{name: "invalid config", manual: "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			vm := VMDetail{Directory: dir, Graphics: "reims-vgpu", Borderless: tc.borderless}
			if tc.svga {
				vm.Graphics = "vmware-svga"
			}
			if !tc.off {
				if _, err := vmstart.SaveVMDisplay(dir, vmstart.VMDisplayConfig{HighRefresh: true}); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(dir, "vm.toml")
			raw := "[display]\nresolution = '2880x1800'\nrefresh_rate = 120\n[extra_env]\n" + tc.manual
			if err := os.WriteFile(file, []byte(raw), 0o600); err != nil {
				t.Fatal(err)
			}
			env := append([]string{"REIMS_VGPU_WINDOW_REFRESH_RATE=120"}, tc.inherited...)
			c := &Client{HighRefreshSupported: !tc.legacy, Env: slices.Clone(env)}
			c.PrepareHighRefresh(vm)
			c.PrepareHighRefresh(vm)
			if want := slices.Concat(env, tc.appended); !slices.Equal(c.Env, want) {
				t.Fatalf("child env = %q, want %q", c.Env, want)
			}
			if got, err := os.ReadFile(file); err != nil || string(got) != raw {
				t.Fatalf("vm.toml was changed: %v", err)
			}
		})
	}
}
