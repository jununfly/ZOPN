//go:build zopntest

package handler

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// devTestAllowlistEnvVar points the loader at an on-disk allowlist instead of the
// embedded template. A long-lived test box that adds/rotates devices often sets it
// so editing the list is a restart, not a recompile. It is read ONLY in a
// -tags zopntest build (this whole file is tag-gated); a release build neither
// reads it nor embeds the template, so there is nothing to override.
const devTestAllowlistEnvVar = "ZOPN_TEST_ALLOWLIST"

// devTestAllowlistYAML is the embedded device→username allowlist template, used
// when ZOPN_TEST_ALLOWLIST is unset (see loadDevTestAllowlist). It ships only in
// the -tags zopntest build; a release build excludes both this variable and the
// file's contents.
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
// panics: in a -tags zopntest build the allowlist is a checked-in template (or an
// operator-supplied file), so a bad file is a configuration error that must surface
// immediately rather than start the dev server with a silently-wrong allowlist.
var devTestDeviceAllowlist = loadDevTestAllowlist()

// loadDevTestAllowlist resolves the active allowlist:
//   - ZOPN_TEST_ALLOWLIST set → read that file from disk; a missing/unreadable
//     path is a hard error (panic). We deliberately do NOT fall back to the
//     template here: an operator who pointed at a path expects that exact list,
//     and silently loading a different (checked-in) one is a security surprise.
//   - ZOPN_TEST_ALLOWLIST unset/blank → use the embedded template (default, so a
//     plain `make api-dev` still works with zero config).
func loadDevTestAllowlist() devTestAllowlist {
	path := strings.TrimSpace(os.Getenv(devTestAllowlistEnvVar))
	if path == "" {
		return mustLoadDevTestAllowlist(devTestAllowlistYAML)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("test allowlist: %s=%q could not be read: %v", devTestAllowlistEnvVar, path, err))
	}
	return mustLoadDevTestAllowlist(raw)
}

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
