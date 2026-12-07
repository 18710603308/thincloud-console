package config

import (
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	t.Setenv("THINCLOUD_CONFIG_DIR", t.TempDir())
	return New()
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := newTestStore(t)
	p := Profile{Kind: "mysql", Host: "127.0.0.1", Port: 3306, User: "dev", Password: "secret", Database: "app"}
	if err := s.Save("dev-mysql", p); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded := s.Load()
	got, ok := loaded["dev-mysql"]
	if !ok {
		t.Fatal("profile missing after save")
	}
	if got.Password != "secret" || got.Host != "127.0.0.1" || got.Port != 3306 {
		t.Errorf("roundtrip mismatch: %+v", got)
	}
}

func TestMaskRedactsPassword(t *testing.T) {
	s := newTestStore(t)
	_ = s.Save("a", Profile{User: "u", Password: "secret"})
	masked := Mask(s.Load())
	if masked["a"].Password != Redacted {
		t.Errorf("password not redacted: %q", masked["a"].Password)
	}
	// Original store keeps the real password.
	if s.Load()["a"].Password != "secret" {
		t.Error("store password was mutated by mask")
	}
}

func TestDeleteProfile(t *testing.T) {
	s := newTestStore(t)
	_ = s.Save("a", Profile{User: "u"})
	if !s.Delete("a") {
		t.Error("Delete reported false for existing profile")
	}
	if s.Delete("a") {
		t.Error("Delete reported true for already-deleted profile")
	}
}
