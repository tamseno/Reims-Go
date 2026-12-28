package reims

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Nwflower/reims-go/internal/config"
	"github.com/pelletier/go-toml/v2"
)

// VMTomlDoc holds a loosely-typed read-only representation of upstream
// reims-ctl's vm.toml so an unexpected type in one unrelated section never
// masks valid fields in another section. This decoded view is never written back.
type VMTomlDoc struct {
	root map[string]any
}

// ParseVMToml decodes a vm.toml payload into a read-only document.
func ParseVMToml(raw []byte) (VMTomlDoc, error) {
	var root map[string]any
	if err := toml.Unmarshal(raw, &root); err != nil {
		return VMTomlDoc{}, err
	}
	return VMTomlDoc{root: root}, nil
}

// ReadVMToml reads and parses <vmDir>/vm.toml in read-only mode.
func ReadVMToml(vmDir string) (VMTomlDoc, error) {
	if strings.TrimSpace(vmDir) == "" {
		return VMTomlDoc{}, os.ErrNotExist
	}
	raw, err := os.ReadFile(filepath.Join(vmDir, "vm.toml"))
	if err != nil {
		return VMTomlDoc{}, err
	}
	return ParseVMToml(raw)
}

// lookupCaseInsensitive rejects ambiguous case variants, even for an exact match.
func lookupCaseInsensitive(m map[string]any, name string) (any, bool) {
	var value any
	found := false
	for k, v := range m {
		if strings.EqualFold(k, name) {
			if found {
				return nil, false
			}
			value, found = v, true
		}
	}
	return value, found
}

func (d VMTomlDoc) section(name string) map[string]any {
	v, _ := lookupCaseInsensitive(d.root, name)
	tbl, _ := v.(map[string]any)
	return tbl
}

// NetworkEnabled returns [network].enabled (case-insensitive section & key
// matching) if present, unambiguous, and boolean.
func (d VMTomlDoc) NetworkEnabled() (bool, bool) {
	v, _ := lookupCaseInsensitive(d.section("network"), "enabled")
	b, ok := v.(bool)
	return b, ok
}

// NetworkMAC returns [network].mac (case-insensitive section & key matching)
// if present, unambiguous, and a string.
func (d VMTomlDoc) NetworkMAC() (string, bool) {
	v, _ := lookupCaseInsensitive(d.section("network"), "mac")
	s, ok := v.(string)
	return s, ok
}

// DisplayResolution returns [display].resolution if present and a string.
func (d VMTomlDoc) DisplayResolution() (string, bool) {
	v, _ := lookupCaseInsensitive(d.section("display"), "resolution")
	s, ok := v.(string)
	return s, ok
}

// ExtraEnv returns [extra_env][key] if present and a string.
func (d VMTomlDoc) ExtraEnv(key string) (string, bool) {
	v, ok := d.section("extra_env")[key].(string)
	return v, ok
}

// AuxiliaryFilePaths returns the resolved non-disk files that upstream
// reims-ctl considers owned by a VM during delete's used_inside guard
// (reims-ctl/src/vm.rs: Vm::files).
func (d VMTomlDoc) AuxiliaryFilePaths(vmDir string) []string {
	resolve := func(raw string) string {
		raw = strings.TrimSpace(raw)
		if raw == "" || IsWindowsRawDevicePath(raw) {
			return ""
		}
		raw = config.ExpandHomePath(raw)
		if filepath.IsAbs(raw) {
			return raw
		}
		if strings.TrimSpace(vmDir) == "" {
			return ""
		}
		return filepath.Join(vmDir, raw)
	}
	var out []string
	add := func(raw string) {
		if p := resolve(raw); p != "" {
			out = append(out, p)
		}
	}
	if q35 := d.section("q35"); q35 != nil {
		for _, key := range []string{"opencore", "firmware_code", "firmware_vars", "installer"} {
			if v, ok := lookupCaseInsensitive(q35, key); ok {
				if s, ok := v.(string); ok {
					add(s)
				}
			}
		}
	}
	if vmapple := d.section("vmapple"); vmapple != nil {
		aux := "aux.img"
		if v, ok := lookupCaseInsensitive(vmapple, "aux"); ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				aux = s
			}
		}
		if auxPath := resolve(aux); auxPath != "" {
			out = append(out, auxPath, auxPath+".trimmed", filepath.Join(filepath.Dir(auxPath), "config.cpio"))
		}
	}
	return out
}
