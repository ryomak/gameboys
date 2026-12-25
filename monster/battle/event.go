package battle

// EventKind は出来事の種類。
type EventKind uint8

const (
	MoveUsed       EventKind = iota // Side が Move を使った
	Damaged                         // Side が技で Damage を受け、残りが HP になった。Affinity は受けた技の相性
	Fainted                         // Side の場の個体がひんしになった
	Won                             // Side が勝った
	Switched                        // Side が手持ちの Member 番の個体を場に出した。HP は出たときの残り
	StageChanged                    // Side の Stat が StageChange 段階変わった。下がったときは負
	AilmentStarted                  // Side が Ailment になった
	AilmentHurt                     // Side が Ailment で Damage を受け、残りが HP になった
	AilmentEnded                    // Side の Ailment が治った
	Immobilized                     // Side が Ailment で技を使えなかった
	NoEffect                        // 直前の技の効果が、Side に対して何も起きなかった
)

// Event は、画面が順に表示する出来事。Kind の説明にない項目はゼロ値になる。
type Event struct {
	Kind        EventKind
	Side        Side
	Move        Move
	Affinity    Affinity
	Damage      int // 計算で出た値。受ける前の HP を超えることがある
	HP          int
	Member      int
	Stat        Stat
	StageChange int
	Ailment     Ailment
}
