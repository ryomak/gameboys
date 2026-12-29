package battle

// EventKind は出来事の種類。
type EventKind uint8

const (
	MoveUsed         EventKind = iota // Side が Move を使った
	Damaged                           // Side が技で Damage を受け、残りが HP になった。Affinity は受けた技の相性
	Fainted                           // Side の場の個体がひんしになった
	Won                               // Side が勝った
	Switched                          // Side が手持ちの Member 番の個体を場に出した。HP は出たときの残り
	StageChanged                      // Side の Stat が StageChange 段階変わった。下がったときは負
	AilmentStarted                    // Side が Ailment になった
	AilmentHurt                       // Side が Ailment で Damage を受け、残りが HP になった
	AilmentEnded                      // Side の Ailment が治った
	Immobilized                       // Side が Ailment で技を使えなかった
	NoEffect                          // 直前の技の効果が、Side に対して何も起きなかった
	ItemUsed                          // Side が Item を使った。味方に使う道具なら、相手は手持ちの Member 番の個体
	Healed                            // Side の手持ちの Member 番の個体が回復し、残りが HP になった
	Cured                             // Side の手持ちの Member 番の個体の Ailment が、道具で治った
	Caught                            // Side の場の個体が捕まった
	BrokeFree                         // Side の場の個体が、捕まらずに抜け出した
	Fled                              // Side が逃げた
	Observing                         // Side の Member が相手の技をみやぶろうとした
	MoveUnderstood                    // Side の Member が Move をみやぶった
	InsightFailed                     // Side の Member が Move をみやぶる判定に失敗した
	MoveUnreadable                    // Move は Side の Member がみやぶれない大技だった
	MoveAlreadyKnown                  // Side の Member は Move を覚えているか、この戦闘でみやぶっている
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
	Item        Item
}
