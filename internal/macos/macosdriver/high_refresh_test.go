package macosdriver

import (
	"errors"
	"io"
	"testing"

	"github.com/Nwflower/reims-go/internal/macos/reims"
	"github.com/Nwflower/reims-go/internal/vmstart"
)

func TestHighRefreshSettingsRoundTrip(t *testing.T) {
	cur := reims.VMDetail{Name: "test", State: "running", Directory: t.TempDir(), Graphics: "reims-vgpu"}
	initial := vmstart.VMDisplayConfig{TargetDisplay: "secondary", AutoResolution: true, LockAspectRatio: true}
	if _, err := vmstart.SaveVMDisplay(cur.Directory, initial); err != nil {
		t.Fatal(err)
	}
	c := &reims.Client{HighRefreshSupported: true}
	var outcome SettingsOutcome
	ctx := WithSettingsOutcome(t.Context(), &outcome)
	save := func(value bool, fail error) error {
		opts := reims.SetOpts{Name: cur.Name, HighRefresh: &value}
		if reims.HasCtlSetChanges(opts) {
			t.Fatal("preset must never generate a reims-ctl set command")
		}
		return ApplyVMOptions(ctx, c, cur, opts, io.Discard, io.Discard, func(reims.VMDetail) error { return fail })
	}
	if err := save(true, nil); err != nil {
		t.Fatal(err)
	}
	enabled := initial
	enabled.HighRefresh = true
	if got := vmstart.ReadVMDisplay(cur.Directory); got != enabled ||
		!outcome.Running || !outcome.Valid || outcome.Before.HighRefresh || !outcome.After.HighRefresh {
		t.Fatalf("saved %v, outcome %+v", got, outcome)
	}
	errApply := errors.New("batch failed")
	if err := save(false, errApply); !errors.Is(err, errApply) || vmstart.ReadVMDisplay(cur.Directory) != enabled {
		t.Fatalf("failed batch did not restore previous display preferences: %v", err)
	}
	c.HighRefreshSupported = false
	if err := save(false, nil); err != nil || vmstart.ReadVMDisplay(cur.Directory) != initial {
		t.Fatalf("switching off on an older runtime did not restore the initial settings: %v", err)
	}
}
