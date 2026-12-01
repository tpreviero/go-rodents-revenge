package main

import (
	"math"
	"time"
)

type Object int

const (
	Empty Object = iota
	Rodent
	AnotherRodent
	RodentSinkHole
	AnotherRodentSinkHole
	Obstacle
	Wall
	Cat
	CatResting
	Cheese
	SinkHole
	Trap
)

type Position struct {
	Row    int
	Column int
}

type Move struct {
	Row    int
	Column int
}

func (p *Move) compose(other *Move) *Move {
	return &Move{
		Row:    max(-1, min(1, p.Row+other.Row)),
		Column: max(-1, min(1, p.Column+other.Column)),
	}
}

func (p *Position) after(move *Move) *Position {
	return &Position{
		Row:    p.Row + move.Row,
		Column: p.Column + move.Column,
	}
}

type Board struct {
	Objects                      [][]Object
	LastCatUpdate                time.Time
	RodentInSinkHoleSince        time.Time
	AnotherRodentInSinkHoleSince time.Time
	RemainingWaves               int
	rodentDeath                  []*Position
}

type GameSpeed int

const (
	Snail GameSpeed = iota
	Slow
	Medium
	Fast
	Blazing
)

func (gs GameSpeed) String() string {
	return [...]string{"Snail", "Slow", "Medium", "Fast", "Blazing"}[gs]
}

type BoardCustomization func(position *Position, random Random) Object

func (b *Board) at(p *Position) Object {
	return b.Objects[p.Row][p.Column]
}

func (b *Board) set(p *Position, object Object) {
	b.Objects[p.Row][p.Column] = object
}

func (b *Board) distance(first, second *Position) float64 {
	return math.Abs(float64(first.Row-second.Row)) + math.Abs(float64(first.Column-second.Column))
}

type GameState int

const (
	Playing GameState = iota
	Pause
	GameOver
	Win
)

type GameType int

const (
	SinglePlayer GameType = iota
	Cooperative
)

type Game struct {
	Board          *Board
	GameState      GameState
	GameType       GameType
	Points         int
	RemainingLives int
	CurrentLevel   int
	GameSpeed      GameSpeed
	platform       Platform
}

func (g *Game) PreviousLevel() {
	if g.CurrentLevel > 0 {
		g.CurrentLevel--
		customization := levelsToCustomization[g.CurrentLevel]
		g.GameState = Playing
		g.Board = NewBoard(g.GameType, customization, g.platform.Random, g.platform.Clock.Now())
	}
}

func (g *Game) NextLevel() {
	if g.CurrentLevel >= len(levelsToCustomization) {
		return
	}
	g.CurrentLevel++
	customization := levelsToCustomization[g.CurrentLevel]
	if customization == nil {
		g.GameState = Win
		return
	}
	g.Board = NewBoard(g.GameType, customization, g.platform.Random, g.platform.Clock.Now())
}

func (g *Game) catUpdateInterval() time.Duration {
	return config.CatUpdateIntervals[g.GameSpeed]
}

func NewGame(gameType GameType, platform Platform) *Game {
	return &Game{
		Board:          NewBoard(gameType, levelsToCustomization[0], platform.Random, platform.Clock.Now()),
		GameState:      Playing,
		GameType:       gameType,
		Points:         0,
		RemainingLives: 2,
		CurrentLevel:   0,
		GameSpeed:      Slow,
		platform:       platform,
	}
}

var levelsToCustomization = map[int]BoardCustomization{
	0: func(position *Position, random Random) Object {
		if position.Row >= 4 && position.Row <= 18 && position.Column >= 4 && position.Column <= 18 {
			return Obstacle
		}
		return Empty
	},
	1: func(position *Position, random Random) Object {
		if random.Between(0, 100) < 5 {
			return Wall
		}
		if position.Row >= 4 && position.Row <= 18 && position.Column >= 4 && position.Column <= 18 {
			return Obstacle
		}
		return Empty
	},
	2: func(position *Position, random Random) Object {
		if random.Between(0, 100) < 5 {
			return Wall
		}
		if random.Between(0, 100) < 45 {
			return Obstacle
		}
		return Empty
	},
	3: func(position *Position, random Random) Object {
		if position.Row > 1 && position.Row < 21 && position.Column > 1 && position.Column < 21 {
			if random.Between(0, 100) < 2 {
				return SinkHole
			}
			if (position.Row%2 == 1 && position.Column%2 == 0) || (position.Row%2 == 0 && position.Column%2 == 1) {
				return Obstacle
			}
		}
		return Empty
	},
	4: func(position *Position, random Random) Object {
		if random.Between(0, 100) < 5 {
			return Wall
		}
		if random.Between(0, 100) < 5 {
			return SinkHole
		}
		if random.Between(0, 100) < 45 {
			return Obstacle
		}
		return Empty
	},
	5: func(position *Position, random Random) Object {
		if position.Row > 3 && position.Row < 19 && position.Column > 3 && position.Column < 19 {
			if (position.Row%2 == 1 && position.Column%2 == 0) || (position.Row%2 == 0 && position.Column%2 == 1) {
				return Wall
			}
		}
		if random.Between(0, 100) < 5 {
			return SinkHole
		}
		if random.Between(0, 100) < 25 {
			return Obstacle
		}
		return Empty
	},
	6: func(position *Position, random Random) Object {
		if random.Between(0, 100) < 5 {
			return SinkHole
		}
		if position.Row >= 4 && position.Row <= 18 && position.Column >= 4 && position.Column <= 18 {
			return Obstacle
		}
		if random.Between(0, 100) == 0 {
			return Trap
		}
		return Empty
	},
}

func NewBoard(gameType GameType, customization BoardCustomization, random Random, now time.Time) *Board {
	board := &Board{
		LastCatUpdate:  now,
		RemainingWaves: 4,
		rodentDeath:    make([]*Position, 0),
	}

	board.Objects = make([][]Object, 23)

	for i := range board.Objects {
		board.Objects[i] = make([]Object, 23)
		for j := range board.Objects[i] {
			if i == 0 || i == 22 || j == 0 || j == 22 {
				board.Objects[i][j] = Wall
			} else if gameType == SinglePlayer && i == 11 && j == 11 {
				board.Objects[i][j] = Rodent
			} else if gameType == Cooperative && i == 11 && j == 10 {
				board.Objects[i][j] = Rodent
			} else if gameType == Cooperative && i == 11 && j == 12 {
				board.Objects[i][j] = AnotherRodent
			} else {
				board.Objects[i][j] = customization(&Position{Row: i, Column: j}, random)
			}
		}
	}

	return board
}
