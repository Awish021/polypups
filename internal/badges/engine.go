package badges

import "fmt"

type Stats struct {
	HasBigSpender     bool
	HasLoneWolf       bool
	HasInstigator     bool
	HasProphet        bool
	HasCaptainObvious bool
	HasPhilanthropist bool
	SnipeAttempts     int
	SnipeSuccesses    int
	SnipeStreak       int
}

type BadgeDefinition struct {
	ID          string
	Title       string
	Description string
	Tier        string
	Icon        string
	Predicate   func(Stats) bool
}

type Engine struct {
	definitions []BadgeDefinition
}

func NewEngine(definitions []BadgeDefinition) *Engine {
	defs := append([]BadgeDefinition(nil), definitions...)
	return &Engine{definitions: defs}
}

func (e *Engine) Evaluate(stats Stats) ([]BadgeDefinition, error) {
	if e == nil {
		return nil, fmt.Errorf("badge engine not initialized")
	}
	var result []BadgeDefinition
	for _, def := range e.definitions {
		if def.Predicate == nil {
			continue
		}
		if def.Predicate(stats) {
			result = append(result, def)
		}
	}
	return result, nil
}

func DefaultDefinitions() []BadgeDefinition {
	return []BadgeDefinition{
		{
			ID:          "the-sniper",
			Title:       "The Sniper",
			Description: "Hit 3 snipes in a row or maintain 75% over your last 6 attempts",
			Tier:        "gold",
			Icon:        "🎯",
			Predicate: func(s Stats) bool {
				if s.SnipeStreak >= 3 {
					return true
				}
				if s.SnipeAttempts < 6 {
					return false
				}
				return float64(s.SnipeSuccesses)/float64(s.SnipeAttempts) >= 0.75
			},
		},
		{
			ID:          "big-spender",
			Title:       "Big Spender",
			Description: "Bet the maximum amount on a round",
			Tier:        "bronze",
			Icon:        "💸",
			Predicate: func(s Stats) bool {
				return s.HasBigSpender
			},
		},
		{
			ID:          "lone-wolf",
			Title:       "Lone Wolf",
			Description: "Win when fewer than 20% of bettors guessed correctly",
			Tier:        "gold",
			Icon:        "🐺",
			Predicate: func(s Stats) bool {
				return s.HasLoneWolf
			},
		},
		{
			ID:          "the-instigator",
			Title:       "The Instigator",
			Description: "Create a round where the winner had less than 40% of votes",
			Tier:        "silver",
			Icon:        "🧨",
			Predicate: func(s Stats) bool {
				return s.HasInstigator
			},
		},
		{
			ID:          "the-prophet",
			Title:       "The Prophet",
			Description: "Vote and bet on the winning answer in the same round",
			Tier:        "silver",
			Icon:        "🔮",
			Predicate: func(s Stats) bool {
				return s.HasProphet
			},
		},
		{
			ID:          "captain-obvious",
			Title:       "Captain Obvious",
			Description: "Create a round where 90%+ voted for the same answer",
			Tier:        "bronze",
			Icon:        "🧭",
			Predicate: func(s Stats) bool {
				return s.HasCaptainObvious
			},
		},
		{
			ID:          "the-philanthropist",
			Title:       "The Philanthropist",
			Description: "Run dry and get lifted by the daily allowance",
			Tier:        "bronze",
			Icon:        "🤝",
			Predicate: func(s Stats) bool {
				return s.HasPhilanthropist
			},
		},
	}
}
