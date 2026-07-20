package parser

import "testing"

func TestNormalizeLevel(t *testing.T) {
	cases := []struct {
		in      string
		wantLvl Level
		wantOK  bool
	}{
		{"info", LevelInfo, true},
		{"INFO", LevelInfo, true},
		{" Info ", LevelInfo, true},
		{"warning", LevelWarn, true},
		{"WARN", LevelWarn, true},
		{"err", LevelError, true},
		{"ERROR", LevelError, true},
		{"crit", LevelFatal, true},
		{"critical", LevelFatal, true},
		{"trace", LevelDebug, true},
		{"dbg", LevelDebug, true},
		{"[INFO]", LevelInfo, true},
		{"INFO:", LevelInfo, true},
		{"nope", LevelUnknown, false},
		{"", LevelUnknown, false},
		{"notice", LevelInfo, true},
	}

	for _, c := range cases {
		lvl, ok := NormalizeLevel(c.in)
		if ok != c.wantOK {
			t.Errorf("NormalizeLevel(%q) ok = %v, want %v", c.in, ok, c.wantOK)
			continue
		}
		if ok && lvl != c.wantLvl {
			t.Errorf("NormalizeLevel(%q) = %v, want %v", c.in, lvl, c.wantLvl)
		}
	}
}

func TestValidLevel(t *testing.T) {
	for _, ok := range []string{"debug", "INFO", "Warn", "error", "FATAL"} {
		if !ValidLevel(ok) {
			t.Errorf("ValidLevel(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"trace", "verbose", "", "notalevel"} {
		if ValidLevel(bad) {
			t.Errorf("ValidLevel(%q) = true, want false", bad)
		}
	}
}
