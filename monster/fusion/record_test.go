package fusion

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
)

func TestRecordRemembersTriedPairsInEitherOrder(t *testing.T) {
	a, b := &battle.Soyosuzume, &battle.Tsuchikoron
	var empty Record
	r := empty.Try(a, b)
	if !r.Tried(a, b) || !r.Tried(b, a) {
		t.Error("the tried pair is not recorded in both orders")
	}
	if r.Tried(a, a) || r.Tried(a, &battle.Watapoko) || empty.Tried(a, b) {
		t.Error("a pair that was not tried is recorded")
	}
	for _, s := range battle.AllSpecies() {
		want := s == a || s == b || s == &battle.Sunafukuro
		if r.Found(s) != want {
			t.Errorf("Found(%s) = %v, want %v", s.Name, !want, want)
		}
	}
	if got := r.Try(b, a).Try(a, a).TriedPairs(); !reflect.DeepEqual(got, []Pair{{a, b}, {a, a}}) {
		t.Errorf("tried pairs = %+v", got)
	}
	if again := r.Try(b, a); !reflect.DeepEqual(again, r) {
		t.Errorf("trying again gives %+v, want %+v", again, r)
	}
}

func TestRecordFindsSpeciesWithoutFusion(t *testing.T) {
	var empty Record
	r := empty.Find(&battle.Hidaneko)
	if !r.Found(&battle.Hidaneko) || r.Found(&battle.Watapoko) || empty.Found(&battle.Hidaneko) {
		t.Errorf("record = %+v", r)
	}
	if again := r.Find(&battle.Hidaneko); !reflect.DeepEqual(again, r) {
		t.Errorf("finding again gives %+v, want %+v", again, r)
	}
}

func TestRecordsBranchedFromOneDoNotAffectEachOther(t *testing.T) {
	base := Record{}.Try(&battle.Hidaneko, &battle.Hidaneko).Try(&battle.Watapoko, &battle.Watapoko).Try(&battle.Tsutamaru, &battle.Tsutamaru)
	left := base.Try(&battle.Shizukurage, &battle.Shizukurage)
	right := base.Try(&battle.Soyosuzume, &battle.Soyosuzume)
	if !left.Tried(&battle.Shizukurage, &battle.Shizukurage) || !left.Found(&battle.Shizukurage) ||
		left.Found(&battle.Soyosuzume) || right.Found(&battle.Shizukurage) {
		t.Errorf("left = %+v, right = %+v", left, right)
	}
}
