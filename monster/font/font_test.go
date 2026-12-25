package font

import (
	"testing"

	"github.com/ryomak/gameboys/common/text/charset"
)

func TestEveryCharacterInTheGameIsInTheFont(t *testing.T) {
	used, err := charset.Collect("..")
	if err != nil {
		t.Fatal(err)
	}
	if len(used) == 0 {
		t.Fatal("no characters collected")
	}
	for r, at := range used {
		if !Font.Has(r) {
			t.Errorf("%v: %q (%U) がフォントにない。monster/ で make font を実行する", at, r, r)
		}
	}
}
