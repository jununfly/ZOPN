//go:build zopntest

package handler

import (
	_ "embed"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// devTestAllowlistYAML is the embedded device→username allowlist. It ships only
// in the -tags zopntest build; a release build excludes both this variable and
// the file's contents.
//
//go:embed testallowlist.yaml
var devTestAllowlistYAML []byte

// devTestAllowlistFile mirrors the on-disk YAML shape. A top-level "allowlist"
// mapping keeps room to grow (versioning, defaults) without changing the loader
// contract for device_id → usernames.
type devTestAllowlistFile struct {
	Allowlist map[string][]string `yaml:"allowlist"`
}

// devTestAllowlist is the validated, normalized form the login handler queries.
type devTestAllowlist struct {
	// byDevice maps a device_id to the set of test usernames it may use.
	byDevice map[string]map[string]bool
}

// allows reports whether deviceKey is permitted to sign in as username. Both
// arguments are expected to be already trimmed/lowercased by the caller, but we
// normalize here too so a forgotten trim can never widen access.
func (a devTestAllowlist) allows(deviceKey, username string) bool {
	deviceKey = strings.TrimSpace(deviceKey)
	if deviceKey == "" {
		return false
	}
	users, ok := a.byDevice[deviceKey]
	if !ok {
		return false
	}
	return users[strings.ToLower(strings.TrimSpace(username))]
}

// parseDevTestAllowlist decodes and validates the embedded YAML. It is pure (no
// globals) so it can be unit-tested directly. Rules, enforced at load:
//   - device_id must be non-empty after trimming;
//   - every username must be non-empty and one of test0..test9;
//   - a device may not have an empty username list.
//
// Any violation is returned as an error; the package-level init converts that
// into a panic so a malformed allowlist refuses to start the dev server rather
// than silently granting nothing.
func parseDevTestAllowlist(raw []byte) (devTestAllowlist, error) {
	var f devTestAllowlistFile
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return devTestAllowlist{}, fmt.Errorf("parse test allowlist: %w", err)
	}
	out := devTestAllowlist{byDevice: make(map[string]map[string]bool, len(f.Allowlist))}
	for device, usernames := range f.Allowlist {
		key := strings.TrimSpace(device)
		if key == "" {
			return devTestAllowlist{}, fmt.Errorf("test allowlist: empty device_id")
		}
		if _, dup := out.byDevice[key]; dup {
			// YAML normally rejects dup keys, but a trimmed collision (e.g. " a "
			// and "a") would otherwise silently drop one side.
			return devTestAllowlist{}, fmt.Errorf("test allowlist: duplicate device_id %q", key)
		}
		if len(usernames) == 0 {
			return devTestAllowlist{}, fmt.Errorf("test allowlist: device %q has an empty username list", key)
		}
		set := make(map[string]bool, len(usernames))
		for _, u := range usernames {
			name := strings.ToLower(strings.TrimSpace(u))
			if !isDevTestUsername(name) {
				return devTestAllowlist{}, fmt.Errorf("test allowlist: device %q lists unknown test account %q", key, u)
			}
			set[name] = true
		}
		out.byDevice[key] = set
	}
	return out, nil
}

// devTestDeviceAllowlist is loaded once at init. A parse/validation failure
// panics: in a -tags zopntest build the allowlist is checked into the repo, so a
// bad file is a programming error that must surface immediately, exactly like the
// reserved-slugs embed precedent.
var devTestDeviceAllowlist = mustLoadDevTestAllowlist(devTestAllowlistYAML)

func mustLoadDevTestAllowlist(raw []byte) devTestAllowlist {
	a, err := parseDevTestAllowlist(raw)
	if err != nil {
		panic(err)
	}
	return a
}

// devTestDeviceAllowed is the accessor the dev login handler uses to enforce the
// server-side device↔account mapping (design plan §4.3, decision Q4=A).
func devTestDeviceAllowed(deviceKey, username string) bool {
	return devTestDeviceAllowlist.allows(deviceKey, username)
}
