// Package roundtrip は、往復確認で storyd が返し、ROM が期待する文章を決める。
package roundtrip

const suffix = "、と storyd が受け取りました。"

// Reply は text に対する返事を返す。
func Reply(text string) string {
	return text + suffix
}
