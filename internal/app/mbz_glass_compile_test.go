package app

import (
	"testing"

	"github.com/egoist/mygo/ui/shader"
)

// Every shader of the glass chain must compile before any of it is drawn.
func TestMBZGlassShadersCompile(t *testing.T) {
	for name, src := range map[string]string{
		"screen":  mbzScreenSrc,
		"linear":  mbzLinearSrc,
		"blur":    mbzBlurSrc,
		"blur9":   mbzBlur9Src,
		"reflect": mbzGlassSrc,
	} {
		if _, err := shader.Compile(src); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
