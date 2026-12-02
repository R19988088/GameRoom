package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClearNP2HDDLeavesNoStaleDisk(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "np2kai"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "[NekoProjectIIkai]\r\nHDD1FILE = E:\\games\\NANPA2.hdi\r\nHDD2FILE = E:\\games\\old.hdi\r\nfontfile = font.bmp\r\n"
	if err := os.WriteFile(filepath.Join(dir, "np2kai", "np2kai.cfg"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	clearNP2HDD(dir)

	data, err := os.ReadFile(filepath.Join(dir, "np2kai", "np2kai.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, line := range strings.Split(got, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "HDD1FILE") || strings.HasPrefix(trimmed, "HDD2FILE") {
			if strings.TrimSpace(strings.SplitN(trimmed, "=", 2)[1]) != "" {
				t.Fatalf("stale disk left in config: %q", trimmed)
			}
		}
	}
	if !strings.Contains(got, "fontfile = font.bmp") {
		t.Fatalf("the rest of the config was lost: %q", got)
	}
}
