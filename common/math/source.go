package math

// Source は、独立した状態を持つ乱数生成器。同じ種からは、いつも同じ列を返す。
// 全体で種を共有する Rand と違い、ほかの場所で乱数を使っても結果が変わらない。
type Source struct {
	seed uint32
}

// NewSource は seed を種とする乱数生成器を返す。
func NewSource(seed uint32) *Source {
	return &Source{seed: seed}
}

// Intn は 0 以上 n 未満の乱数を返す。n は 1 以上 65536 以下。
func (s *Source) Intn(n int) int {
	return int(s.next()) % n
}

// next は状態を1つ進め、0 以上 65535 以下の乱数を返す。
func (s *Source) next() uint32 {
	// 線形合同法: X(n+1) = (a * X(n) + c) mod 2^32
	s.seed = s.seed*1103515245 + 12345
	// 下位のビットほど周期が短いので、上位の16ビットを使う。
	return s.seed >> 16
}
