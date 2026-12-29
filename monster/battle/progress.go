package battle

import (
	"slices"

	"github.com/ryomak/gameboys/common/math"
)

// progress は、進めている途中の戦闘と、そこまでの出来事。
// Battle は呼び出し元から複製したもので、直接書き換える。
type progress struct {
	Battle
	rng       *math.Source
	events    []Event
	observing bool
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

// firstSide は先に行動する側を返す。技でない行動は技より先。どちらも同じなら素早さで、それも同じなら乱数で決める。
func (p *progress) firstSide(actions [2]Action) Side {
	if (actions[Player].Kind == UseMove) != (actions[Enemy].Kind == UseMove) {
		if actions[Player].Kind != UseMove {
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

// finish は、戦闘が終わったかを返す。勝ち負けが決まっていれば、勝ちを記録する。
func (p *progress) finish() bool {
	if winner, won := p.Winner(); won {
		p.emit(Event{Kind: Won, Side: winner})
	}
	return p.Over()
}

func (p *progress) act(side Side, action Action) {
	switch action.Kind {
	case SwitchTo:
		p.switchTo(side, action.Index)
	case Catch:
		p.catch(side)
	case UseItem:
		p.useItem(side, action.Item, action.Index)
	case Flee:
		p.Fled = true
		p.emit(Event{Kind: Fled, Side: side})
	case Observe:
		p.observing = true
		p.emit(Event{Kind: Observing, Side: side, Member: p.Parties[side].Active})
	case UseMove:
		p.tryMove(side, action.Index)
	}
}

func (p *progress) catch(side Side) {
	p.Bag[CatchBell]--
	p.emit(Event{Kind: ItemUsed, Side: side, Item: CatchBell})
	target := side.Opponent()
	p.Caught = p.rng.Intn(CatchChanceScale) < CatchChance(p.current(target).Monster)
	if p.Caught {
		p.emit(Event{Kind: Caught, Side: target})
		return
	}
	p.emit(Event{Kind: BrokeFree, Side: target})
}

func (p *progress) useItem(side Side, item Item, member int) {
	p.Bag[item]--
	p.emit(Event{Kind: ItemUsed, Side: side, Item: item, Member: member})
	c := &p.Parties[side].Members[member]
	switch item {
	case HealBerry:
		c.Monster = c.eatBerry()
		p.emit(Event{Kind: Healed, Side: side, Member: member, HP: c.HP})
	case CureHerb:
		p.emit(Event{Kind: Cured, Side: side, Member: member, Ailment: c.Ailment})
		c.Ailment, c.AilmentTurns = Healthy, 0
	}
}

func (p *progress) tryMove(side Side, index int) {
	user := p.current(side)
	// 続けて失敗させないのは、かけ直されても行動できないままにしないため。
	user.Faltered = user.Ailment == Numbed && !user.Faltered && p.rng.Intn(100) < numbFailurePercent
	if user.Faltered {
		p.emit(Event{Kind: Immobilized, Side: side, Ailment: user.Ailment})
		return
	}
	move := user.Moves[index]
	p.useMove(side, move)
	if side == Enemy && p.observing && !p.current(Player).Fainted() {
		p.resolveInsight(move)
	}
}

const insightSuccessPercent = 40

func (p *progress) resolveInsight(move Move) {
	insight := Insight{Member: p.Parties[Player].Active, Move: move}
	e := Event{Side: Player, Member: insight.Member, Move: move}
	switch {
	case move.Unobservable:
		e.Kind = MoveUnreadable
	case p.current(Player).Knows(move) || slices.Contains(p.Insights, insight):
		e.Kind = MoveAlreadyKnown
	case p.rng.Intn(100) < insightSuccessPercent:
		p.Insights = append(p.Insights, insight)
		e.Kind = MoveUnderstood
	default:
		e.Kind = InsightFailed
	}
	p.emit(e)
}

func (p *progress) switchTo(side Side, index int) {
	p.current(side).Stages = Stages{}
	p.Parties[side].Active = index
	p.current(side).Fought = true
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
		*c = Combatant{Monster: c.Monster, Fought: c.Fought}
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
