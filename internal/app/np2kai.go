package app

import (
	"os"
	"path/filepath"
	"strings"
)

// clearNP2HDD empties the two hard-disk slots NP2kai keeps in its own config.
//
// The core mounts the game image handed to retro_load_game as a disk, and it
// also mounts whatever HDD1FILE/HDD2FILE name. A path left in that file from
// the previous run makes the next game mount two disks, and the machine sits
// on a black screen instead of booting. NP2kai writes the mounted image back
// into its config when it closes, so the file has to be cleared again before
// every launch, not just once when the core is installed.
func clearNP2HDD(systemDir string) {
	p := filepath.Join(systemDir, "np2kai", "np2kai.cfg")
	data, err := os.ReadFile(p)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	changed := false
	for i, line := range lines {
		cr := ""
		if strings.HasSuffix(line, "\r") {
			cr, line = "\r", strings.TrimSuffix(line, "\r")
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		if key != "HDD1FILE" && key != "HDD2FILE" {
			continue
		}
		if strings.TrimSpace(line[eq+1:]) == "" && cr == "" {
			continue
		}
		lines[i] = key + " = " + cr
		changed = true
	}
	if !changed {
		return
	}
	os.WriteFile(p, []byte(strings.Join(lines, "\n")), 0o644)
}
