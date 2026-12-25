package battle

// Element は、技とモンスターの属性。
type Element uint8

const (
	Fire Element = iota
	Grass
	Earth
	Wind
	Water
	elementCount
)

var elementNames = [elementCount]string{
	Fire: "ひ", Grass: "くさ", Earth: "つち", Wind: "かぜ", Water: "みず",
}

// Name は、画面に出す名前を返す。
func (e Element) Name() string {
	return elementNames[e]
}

// Affinity は、技の属性と受ける側の属性の相性。
type Affinity uint8

const (
	Normal Affinity = iota
	Strong
	Weak
)

// Against は、属性 e の技が属性 target の相手に当たるときの相性を返す。
// 定数の並び順で、次の属性に有利、前の属性に不利になる。最後の次は最初に戻る。
func (e Element) Against(target Element) Affinity {
	switch target {
	case (e + 1) % elementCount:
		return Strong
	case (e + elementCount - 1) % elementCount:
		return Weak
	}
	return Normal
}
