package battle

import "github.com/ryomak/gameboys/common/math"

// progress は、進めている途中の戦闘と、そこまでの出来事。
// Battle は呼び出し元から複製したもので、直接書き換える。
type progress struct {
	Battle
	rng    *math.Source
	events []Event
}

func (p *progress) current(side Side) *Combatant {
	party := &p.Parties[side]
	return &party.Members[party.Active]
}

func (p *progress) emit(e Event) {
	p.events = append(p.events, e)
}

func (p *progress) run(actions [2]Action) {
	first := p.firstSide(actions)
	for _, side := range [...]Side{first, first.Opponent()} {
		if p.current(side).Fainted() {
			continue
		}
		p.act(side, actions[side])
		if p.finish() {
			return
		}
	}
	for _, side := range sides {
		p.endTurn(side)
	}
	p.finish()
}

// firstSide は先に行動する側を返す。交代は技より先。どちらも同じなら素早さで、それも同じなら乱数で決める。
func (p *progress) firstSide(actions [2]Action) Side {
	if actions[Player].Kind != actions[Enemy].Kind {
		if actions[Player].Kind == SwitchTo {
			return Player
		}
		return Enemy
	}
	player, enemy := p.current(Player).speed(), p.current(Enemy).speed()
	switch {
	case player > enemy:
		return Player
	case player < enemy:
		return Enemy
	}
	return Side(p.rng.Intn(2))
}

// speed は、変化を含めた素早さの 100 倍を返す。
func (c Combatant) speed() int {
	return c.Stats.Speed * c.Stages.percent(SpeedStat)
}

// finish は、決着していれば勝ちを記録して true を返す。
func (p *progress) finish() bool {
	winner, over := p.Winner()
	if over {
		p.emit(Event{Kind: Won, Side: winner})
	}
	return over
}

func (p *progress) act(side Side, action Action) {
	if action.Kind == SwitchTo {
		p.switchTo(side, action.Index)
		return
	}
	user := p.current(side)
	// 続けて失敗させないのは、かけ直されても行動できないままにしないため。
	user.Faltered = user.Ailment == Numbed && !user.Faltered && p.rng.Intn(100) < numbFailurePercent
	if user.Faltered {
		p.emit(Event{Kind: Immobilized, Side: side, Ailment: user.Ailment})
		return
	}
	p.useMove(side, user.Moves[action.Index])
}

func (p *progress) switchTo(side Side, index int) {
	p.current(side).Stages = Stages{}
	p.Parties[side].Active = index
	p.emit(Event{Kind: Switched, Side: side, Member: index, HP: p.current(side).HP})
}

func (p *progress) useMove(side Side, move Move) {
	p.emit(Event{Kind: MoveUsed, Side: side, Move: move})
	opponent := side.Opponent()
	target := p.current(opponent)
	if move.Power > 0 {
		damage := Damage(*p.current(side), *target, move, p.rng)
		p.hurt(opponent, damage, Event{Kind: Damaged, Affinity: move.Element.Against(target.Species.Element)})
		if target.Fainted() {
			return
		}
	}
	switch {
	case move.StageChange > 0:
		p.changeStage(side, move.Stat, move.StageChange)
	case move.StageChange < 0:
		p.changeStage(opponent, move.Stat, move.StageChange)
	}
	if move.Inflicts != Healthy {
		p.inflict(opponent, move.Inflicts)
	}
}

// hurt は HP を減らし、e に結果を足して記録する。HP が 0 になったら、ひんしにする。
func (p *progress) hurt(side Side, damage int, e Event) {
	c := p.current(side)
	c.HP = max(c.HP-damage, 0)
	e.Side, e.Damage, e.HP = side, damage, c.HP
	p.emit(e)
	if c.Fainted() {
		*c = Combatant{Monster: c.Monster}
		p.emit(Event{Kind: Fainted, Side: side})
	}
}

func (p *progress) changeStage(side Side, stat Stat, change int) {
	stages := &p.current(side).Stages
	before := stages[stat]
	stages[stat] = min(max(before+change, MinStage), MaxStage)
	if stages[stat] == before {
		p.emit(Event{Kind: NoEffect, Side: side})
		return
	}
	p.emit(Event{Kind: StageChanged, Side: side, Stat: stat, StageChange: stages[stat] - before})
}

func (p *progress) inflict(side Side, ailment Ailment) {
	c := p.current(side)
	if c.Ailment != Healthy {
		p.emit(Event{Kind: NoEffect, Side: side})
		return
	}
	c.Ailment, c.AilmentTurns = ailment, ailmentTurns
	p.emit(Event{Kind: AilmentStarted, Side: side, Ailment: ailment})
}

// endTurn は、場の個体の異常による HP の減少と、治るまでの回数を進める。
func (p *progress) endTurn(side Side) {
	c := p.current(side)
	if c.Ailment == Poisoned {
		p.hurt(side, max(c.Stats.MaxHP/poisonHPDivisor, 1), Event{Kind: AilmentHurt, Ailment: Poisoned})
	}
	if c.Ailment == Healthy { // ひんしになった個体も、異常が消えている
		return
	}
	c.AilmentTurns--
	if c.AilmentTurns == 0 {
		p.emit(Event{Kind: AilmentEnded, Side: side, Ailment: c.Ailment})
		c.Ailment = Healthy
	}
}
