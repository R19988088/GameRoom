// Command dosboxart copies SimUI's DOS&PC98 box covers into the launcher's
// 数据/covers tree and records them in the library's boxart column.
//
// The shelf was imported with SimUI's title screens only, and the box covers
// are the second picture the cards can show. The files keep their own
// extensions and get ".box" before it, so a box never sits on the title
// screen's name. Running it again is harmless: existing copies are left alone,
// and the column is written with the same paths.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/R19988088/GameRoom/internal/library"
)

type art struct {
	file string
	ext  string
}

func main() {
	root := flag.String("root", `E:\game\Sim ui_D`, "launcher root (holds 数据 and rom)")
	src := flag.String("src", `E:\game\0_GALGAMEonDOSUI`, "old SimUI root (holds theme/boxart.dos and boxart.PC98)")
	dry := flag.Bool("dry", false, "list what would be copied, change nothing")
	flag.Parse()

	db, err := library.Open(filepath.Join(*root, "数据", "launcher.db"))
	if err != nil {
		fail(err)
	}
	defer db.Close()

	sets := map[string]map[string]art{
		library.DOSKey:  scan(filepath.Join(*src, "theme", "boxart.dos")),
		library.PC98Key: scan(filepath.Join(*src, "theme", "boxart.PC98")),
	}

	rows, err := db.Query(`SELECT id, platform_key, rom_path FROM game WHERE platform_key IN (?, ?)`, library.DOSKey, library.PC98Key)
	if err != nil {
		fail(err)
	}
	// The library opens one connection, so the rows have to be read out before
	// the column is written.
	var games []struct {
		id  int
		key string
		rom string
	}
	for rows.Next() {
		var g struct {
			id  int
			key string
			rom string
		}
		if err := rows.Scan(&g.id, &g.key, &g.rom); err != nil {
			rows.Close()
			fail(err)
		}
		games = append(games, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		fail(err)
	}
	rows.Close()

	var copied, kept, missing, failed int
	for _, g := range games {
		stem := stemOf(g.key, g.rom)
		a, ok := sets[g.key][stem]
		if !ok {
			fmt.Printf("missing box art: %s/%s\n", g.key, stem)
			missing++
			continue
		}
		rel := "covers/" + g.key + "/" + stem + ".box" + a.ext
		dst := filepath.Join(*root, "数据", filepath.FromSlash(rel))
		if _, err := os.Stat(dst); err == nil {
			kept++
		} else if *dry {
			fmt.Printf("would copy %s -> %s\n", a.file, rel)
			copied++
			continue
		} else {
			data, err := os.ReadFile(a.file)
			if err != nil {
				fmt.Printf("read %s: %v\n", a.file, err)
				failed++
				continue
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				fmt.Printf("mkdir %s: %v\n", filepath.Dir(dst), err)
				failed++
				continue
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				fmt.Printf("write %s: %v\n", dst, err)
				failed++
				continue
			}
			copied++
		}
		if *dry {
			fmt.Printf("would record %s -> %s\n", stem, rel)
			continue
		}
		if err := library.SetBoxArt(db, g.id, rel); err != nil {
			fmt.Printf("record %s: %v\n", stem, err)
			failed++
		}
	}
	fmt.Printf("copied %d, already there %d, no box %d, failed %d\n", copied, kept, missing, failed)
}

func scan(dir string) map[string]art {
	out := map[string]art{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("read %s: %v\n", dir, err)
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		stem := strings.TrimSuffix(e.Name(), ext)
		out[stem] = art{file: filepath.Join(dir, e.Name()), ext: strings.ToLower(ext)}
	}
	return out
}

// stemOf is the game's name as SimUI's art files spell it: the zip's name for
// DOS, the folder's name for a PC-98 game (whose rom_path ends in the image).
func stemOf(key, rom string) string {
	parts := strings.Split(filepath.ToSlash(rom), "/")
	if key == library.PC98Key && len(parts) >= 2 {
		return parts[1]
	}
	base := parts[len(parts)-1]
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
