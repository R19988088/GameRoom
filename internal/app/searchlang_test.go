package app

import (
	"testing"

	"github.com/R19988088/GameRoom/internal/library"
)

// TestSearchFindsEveryNameAndRom: a card answers to its Chinese title, the
// English or Japanese name it is also known by, and the rom written on disk.
func TestSearchFindsEveryNameAndRom(t *testing.T) {
	l := &library.Library{
		Platforms: []library.Platform{{Key: "arc", Name: "ARCADE", Group: "arcade"}},
		Games: []library.Game{
			{ID: 1, PlatformKey: "arc", Title: "恶魔战士 3 吸血皇族 2 Arrange (RC5)",
				Alt:     "Vampire Savior 2 Arrange|ヴァンパイアセイヴァー2 アレンジ",
				RomPath: "arc/CAPCOM/VAMPIRE SAVIOR/vsav2arj.zip"},
			{ID: 2, PlatformKey: "arc", Title: "1997 改造町人シュビビンマン零",
				RomPath: "arc/others/sfc/sfc.smc"},
		},
	}
	a := testApp(l, "arcade", "arc")
	a.buildVersions()

	cases := []struct {
		query string
		want  int
	}{
		{"恶魔战士", 1},
		{"vampire savior 2", 1},
		{"VAMPIRE SAVIOR 2 ARRANGE", 1},
		{"ヴァンパイア", 1},
		{"しゅびびん", 2}, // 片假名与平假名是同一个音节
		{"vsav2arj", 1},
		{"vsav2arj.zip", 1},
	}
	for _, c := range cases {
		a.query = c.query
		a.refilter()
		if len(a.shown) != 1 || a.shown[0].ID != c.want {
			t.Errorf("search %q shown = %v, want id %d", c.query, titles(a.shown), c.want)
		}
	}
}

// TestSearchLooksPastTheChip: a search is not limited to the maker or machine
// the bar happens to be on, or a rom filed under CAPCOM could never be found
// while browsing SNK.
func TestSearchLooksPastTheChip(t *testing.T) {
	l := &library.Library{
		Platforms: []library.Platform{{Key: "arc", Name: "ARCADE", Group: "arcade"}},
		Games: []library.Game{
			{ID: 1, PlatformKey: "arc", Title: "恶魔战士 3 吸血皇族 2 Arrange (RC5)",
				RomPath: "arc/CAPCOM/VAMPIRE SAVIOR/vsav2arj.zip"},
		},
	}
	a := testApp(l, "arcade", "arc")
	a.buildVersions()
	a.menu = "SNK"
	a.query = "vsav2arj"
	a.refilter()
	if len(a.shown) != 1 || a.shown[0].ID != 1 {
		t.Errorf("search under the SNK chip shown = %v, want the CAPCOM card", titles(a.shown))
	}
}
