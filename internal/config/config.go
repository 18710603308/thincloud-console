// Package config persists local connection profiles under ~/.thincloud.
//
// The file is written owner-only (0600 on POSIX). Passwords are redacted
// whenever profiles are returned to the web UI. The on-disk JSON layout is
// kept compatible with the legacy Python console so older profile files keep
// working.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// Redacted replaces a password when profiles are handed to the browser.
const Redacted = "********"

// Profile describes one datasource connection.
type Profile struct {
	Kind           string `json:"kind"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	User           string `json:"user"`
	Password       string `json:"password"`
	Database       string `json:"database"`
	Charset        string `json:"charset,omitempty"`
	ConnectTimeout int    `json:"connect_timeout,omitempty"`
	ReadTimeout    int    `json:"read_timeout,omitempty"`
}

// Store reads/writes profiles.json.
type Store struct {
	dir string
}

// New returns a Store rooted at THINCLOUD_CONFIG_DIR or ~/.thincloud.
func New() *Store {
	dir := os.Getenv("THINCLOUD_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		dir = filepath.Join(home, ".thincloud")
	}
	return &Store{dir: dir}
}

// path returns the profiles.json file path, creating the directory first.
func (s *Store) path() (string, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(s.dir, "profiles.json"), nil
}

// Load returns all profiles; a missing or corrupt file yields an empty map.
func (s *Store) Load() map[string]Profile {
	path, err := s.path()
	if err != nil {
		return map[string]Profile{}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]Profile{}
	}
	out := map[string]Profile{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]Profile{}
	}
	return out
}

// Save upserts one profile.
func (s *Store) Save(name string, p Profile) error {
	profiles := s.Load()
	profiles[name] = p
	return s.write(profiles)
}

// Delete removes a profile; reports whether it existed.
func (s *Store) Delete(name string) bool {
	profiles := s.Load()
	if _, ok := profiles[name]; !ok {
		return false
	}
	delete(profiles, name)
	return s.write(profiles) == nil
}

func (s *Store) write(profiles map[string]Profile) error {
	path, err := s.path()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return err
	}
	// Best-effort permission tightening on systems where chmod applies.
	_ = os.Chmod(path, 0o600)
	return nil
}

// Mask returns a copy with passwords replaced by Redacted for UI display.
func Mask(profiles map[string]Profile) map[string]Profile {
	masked := make(map[string]Profile, len(profiles))
	for name, p := range profiles {
		if p.Password != "" {
			p.Password = Redacted
		}
		masked[name] = p
	}
	return masked
}

// Names returns sorted profile names (useful for tests and diagnostics).
func Names(profiles map[string]Profile) []string {
	names := make([]string, 0, len(profiles))
	for n := range profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
