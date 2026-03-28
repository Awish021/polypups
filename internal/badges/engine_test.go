package badges

import "testing"

func TestEngineAwardsSniperOnThreeStreak(t *testing.T) {
	engine := NewEngine(DefaultDefinitions())
	defs, err := engine.Evaluate(Stats{SnipeStreak: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasBadge(defs, "the-sniper") {
		t.Fatalf("the-sniper badge expected")
	}
}

func TestEngineAwardsSniperOnRate(t *testing.T) {
	engine := NewEngine(DefaultDefinitions())
	defs, err := engine.Evaluate(Stats{SnipeAttempts: 6, SnipeSuccesses: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasBadge(defs, "the-sniper") {
		t.Fatalf("the-sniper badge expected")
	}
}

func TestEngineRespectsSniperAttemptThreshold(t *testing.T) {
	engine := NewEngine(DefaultDefinitions())
	defs, err := engine.Evaluate(Stats{SnipeAttempts: 4, SnipeSuccesses: 4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasBadge(defs, "the-sniper") {
		t.Fatalf("the-sniper should not trigger without 6 attempts or streak")
	}
}

func TestEngineAwardsAllDirectFlags(t *testing.T) {
	engine := NewEngine(DefaultDefinitions())
	defs, err := engine.Evaluate(Stats{
		HasBigSpender:     true,
		HasLoneWolf:       true,
		HasInstigator:     true,
		HasProphet:        true,
		HasCaptainObvious: true,
		HasPhilanthropist: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	required := []string{
		"big-spender",
		"lone-wolf",
		"the-instigator",
		"the-prophet",
		"captain-obvious",
		"the-philanthropist",
	}
	for _, id := range required {
		if !hasBadge(defs, id) {
			t.Fatalf("expected badge %s", id)
		}
	}
}

func hasBadge(defs []BadgeDefinition, id string) bool {
	for _, def := range defs {
		if def.ID == id {
			return true
		}
	}
	return false
}
