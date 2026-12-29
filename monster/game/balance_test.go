package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

func TestRivalBalance(t *testing.T) {
	const trials = 300
	for _, match := range []struct {
		id    rivalID
		level int
	}{{champion, 16}, {nagiRematch, 19}, {shidaRematch, 21}, {ruriRematch, 23}, {yomi, 26}} {
		rival := rivals[match.id]
		enemy := rival.party()
		low, high := trials, 0
		for mentor := battle.NoMentor; mentor < battle.MentorCount; mentor++ {
			for _, observed := range []bool{false, true} {
				party := balanceParty(t, match.level, mentor, observed)
				wins := 0
				for seed := 1; seed <= trials; seed++ {
					winner, done := rivalBattleWinner(party, enemy, math.NewSource(uint32(seed)))
					if !done {
						t.Fatalf("battle did not finish: %s Lv%d 師匠=%s みやぶる=%t seed=%d", rival.name, match.level, mentor.Name(), observed, seed)
					}
					if winner == battle.Player {
						wins++
					}
				}
				low, high = min(low, wins), max(high, wins)
				t.Logf("%s Lv%d %s みやぶる=%t %d/%d (%.1f%%)", rival.name, match.level, mentor.Name(), observed, wins, trials, 100*float64(wins)/trials)
			}
		}
		if (high-low)*100 > trials*30 {
			t.Errorf("%s: %d to %d wins in %d trials, spread exceeds 30 points", rival.name, low, high, trials)
		}
	}
}

func balanceParty(t *testing.T, level int, mentor battle.Mentor, observed bool) []battle.Monster {
	var party []battle.Monster
	for _, pair := range []struct{ species, teacher *battle.Species }{
		{&battle.Hidaneko, &battle.Kokedaruma},
		{&battle.Soyosuzume, &battle.Tsuyuimori},
		{&battle.Tsuchikoron, &battle.Kodamamori},
		{&battle.Watapoko, &battle.Kirayadori},
	} {
		m := battle.NewMonster(pair.species, partnerLevel).WithMentor(mentor)
		for m.Level < level {
			m = m.GainExp(battle.ExpToNext(m.Level))
		}
		for _, move := range pair.species.MovesLearned(partnerLevel, level) {
			m, _ = m.Learn(move)
		}
		if observed {
			move := pair.teacher.Moves[0]
			if move.Unobservable || m.Knows(move) {
				t.Fatalf("cannot observe %s", move.Name)
			}
			var ok bool
			m, ok = m.ReplaceMove(2, move)
			if !ok {
				t.Fatalf("cannot learn %s", move.Name)
			}
		}
		party = append(party, m)
	}
	return party
}

func rivalBattleWinner(party, enemy []battle.Monster, rng *math.Source) (battle.Side, bool) {
	b := battle.NewRivalBattle(party, enemy, battle.Bag{})
	for turn := 0; turn < 500; turn++ {
		player := battle.Action{Kind: battle.UseMove, Index: bestMove(b)}
		b, _ = b.Turn([2]battle.Action{player, b.RivalAction(rng)}, rng)
		if winner, done := b.Winner(); done {
			return winner, done
		}
		if b.NeedsReplacement(battle.Enemy) {
			b, _ = b.SendNext()
		}
		if b.NeedsReplacement(battle.Player) {
			b, _ = b.Replace(battle.Player, b.Parties[battle.Player].Active+1)
		}
	}
	return b.Winner()
}
