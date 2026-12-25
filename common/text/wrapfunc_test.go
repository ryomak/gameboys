package text

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/font"
)

// 折り返しの決まりは TestWrap で確かめる。ここでは common/font の文字幅で決まる例だけを扱う。
func TestWrapFuncWithCommonFont(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  []string
	}{
		{"CR は幅を持たない", "あいうえ\r\nお", 48, []string{"あいうえ\r\n", "お"}},
		{"半角カナの濁点は前の文字と離れない", "ｱｲｳｶﾞ", 24, []string{"ｱｲｳ", "ｶﾞ"}},
		{"収録していない文字は全角の幅", "あ😀い", 24, []string{"あ😀", "い"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WrapFunc(tt.text, tt.width, font.Width); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WrapFunc(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
			}
		})
	}
}
