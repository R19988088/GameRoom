package app

import (
	"testing"

	"github.com/egoist/mygo/ui/shader"
)

func TestMBZScreenCompiles(t *testing.T) {
	if _, err := shader.Compile(mbzScreenSrc); err != nil {
		t.Fatalf("%v", err)
	}
}
