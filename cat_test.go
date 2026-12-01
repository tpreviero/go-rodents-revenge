package main

import (
	"testing"
)

func TestIsWalkable(t *testing.T) {
	walkable := map[Object]bool{
		Empty: true, Rodent: true, AnotherRodent: true, RodentSinkHole: true, AnotherRodentSinkHole: true,
		Wall: false, Obstacle: false, Cat: false, CatResting: false, Cheese: false, SinkHole: false, Trap: false,
	}
	for obj, want := range walkable {
		b := &Board{Objects: [][]Object{{obj}}}
		if got := b.isWalkable(&Position{0, 0}); got != want {
			t.Errorf("isWalkable(%c) = %v, want %v", objectToGlyph[obj], got, want)
		}
	}

	b := boardFrom(t, "..", "..")
	for _, p := range []Position{{-1, 0}, {0, -1}, {2, 0}, {0, 2}} {
		if b.isWalkable(&p) {
			t.Errorf("isWalkable(%v) = true outside the board", p)
		}
	}
}

func TestCatCatchesAdjacentRodent(t *testing.T) {
	b := boardFrom(t, "####", "#CR#", "####")

	b.moveCat(&Position{1, 1})

	assertBoard(t, b, "####", "#.C#", "####")
	if got := deref(b.rodentDeath); len(got) != 1 || got[0] != (Position{1, 2}) {
		t.Errorf("rodentDeath = %v, want one death at {1 2}", got)
	}
}

func TestCatCatchesRodentInSinkHole(t *testing.T) {
	b := boardFrom(t, "####", "#Cr#", "####")

	b.moveCat(&Position{1, 1})

	assertBoard(t, b, "####", "#.C#", "####")
	if len(b.rodentDeath) != 1 {
		t.Errorf("rodentDeath = %v, want one death", deref(b.rodentDeath))
	}
}

func TestCatStepsOneCellCloserOnOpenBoard(t *testing.T) {
	for seed := range uint64(50) {
		b := newTestBoard(SinglePlayer, emptyLevel, seed)
		start := Position{2, 3}
		b.set(&start, Cat)
		rodent := Position{11, 11}

		b.moveCat(&start)

		cats := find(b, Cat)
		if len(cats) != 1 {
			t.Fatalf("found %d cats, want 1", len(cats))
		}
		if stepsBetween(cats[0], start) != 1 {
			t.Fatalf("cat moved from %v to %v, want an adjacent cell", start, cats[0])
		}
		if stepsBetween(cats[0], rodent) != stepsBetween(start, rodent)-1 {
			t.Fatalf("cat moved from %v to %v, not one step closer to the rodent", start, cats[0])
		}
	}
}

func TestCatFollowsShortestPathAroundObstacles(t *testing.T) {
	rows := []string{
		"#######",
		"#C.O..#",
		"#..O..#",
		"#..O.R#",
		"#.....#",
		"#######",
	}
	for range 50 {
		b := boardFrom(t, rows...)
		for step := 1; step <= 5; step++ {
			b.moveCat(&find(b, Cat)[0])
			if step < 5 && b.findRodent() == nil {
				t.Fatalf("rodent caught after %d steps, shortest path is 5", step)
			}
		}
		if b.findRodent() != nil {
			t.Fatalf("rodent not caught after 5 steps:\n%s", render(b))
		}
	}
}

func TestCatWithoutPathMinimisesManhattanDistance(t *testing.T) {
	b := boardFrom(t,
		"#######",
		"#C..OR#",
		"#...OO#",
		"#.....#",
		"#######",
	)

	b.moveCat(&Position{1, 1})

	assertBoard(t, b,
		"#######",
		"#.C.OR#",
		"#...OO#",
		"#.....#",
		"#######",
	)
}

func TestCatWithNoMovesRests(t *testing.T) {
	b := boardFrom(t,
		"#####",
		"#OOO#",
		"#OCO#",
		"#OOO#",
		"#R..#",
		"#####",
	)

	b.moveCat(&Position{2, 2})

	if got := b.at(&Position{2, 2}); got != CatResting {
		t.Errorf("cat = %c, want resting cat", objectToGlyph[got])
	}
}

func TestRestingCatWakesUpWhenFreed(t *testing.T) {
	b := boardFrom(t, "#####", "#c.R#", "#####")

	b.moveCat(&Position{1, 1})

	assertBoard(t, b, "#####", "#.CR#", "#####")
}

func TestCatsNeverStepOntoCheeseSinkHolesOrTraps(t *testing.T) {
	b := boardFrom(t,
		"######",
		"#*ST.#",
		"#*C*.#",
		"#TS*R#",
		"######",
	)

	b.moveCat(&Position{2, 2})

	if got := b.at(&Position{2, 2}); got != CatResting {
		t.Errorf("cat = %c, want resting cat", objectToGlyph[got])
	}
}

func TestCatChasesTheNearerRodentInCooperative(t *testing.T) {
	b := boardFrom(t,
		"###########",
		"#A..C....R#",
		"###########",
	)

	b.moveCat(&Position{1, 4})

	assertBoard(t, b,
		"###########",
		"#A.C.....R#",
		"###########",
	)
}

func TestCatCatchesARodentWhenBothRodentsAreReachable(t *testing.T) {
	tests := []struct {
		name        string
		board, want string
		eaten       Position
	}{
		{"the rodent", "#RC..A#", "#C...A#", Position{1, 1}},
		{"the other rodent", "#R..CA#", "#R...C#", Position{1, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := boardFrom(t, "#######", tt.board, "#######")

			b.moveCat(&find(b, Cat)[0])

			assertBoard(t, b, "#######", tt.want, "#######")
			if got := deref(b.rodentDeath); len(got) != 1 || got[0] != tt.eaten {
				t.Errorf("rodentDeath = %v, want one death at %v", got, tt.eaten)
			}
		})
	}
}

func TestCatWithoutPathHeadsForTheNearerRodentInCooperative(t *testing.T) {
	tests := []struct {
		name        string
		board, want string
	}{
		{"the other rodent is nearer", "#A...O.C.O.....R#", "#A...OC..O.....R#"},
		{"the rodent is nearer", "#A.....O.C.O..R.#", "#A.....O..CO..R.#"},
		{"a tie goes to the rodent", "#A....O.C.O..R..#", "#A....O..CO..R..#"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := boardFrom(t, "#################", tt.board, "#################")

			b.moveCat(&find(b, Cat)[0])

			assertBoard(t, b, "#################", tt.want, "#################")
		})
	}
}

func TestCatChasesTheOnlyReachableRodentInCooperative(t *testing.T) {
	b := boardFrom(t,
		"#########",
		"#A.OC..R#",
		"#########",
	)

	b.moveCat(&Position{1, 4})

	assertBoard(t, b,
		"#########",
		"#A.O.C.R#",
		"#########",
	)
}

func TestAllRestingCatsTurnIntoCheese(t *testing.T) {
	b := boardFrom(t, "#####", "#c.c#", "#####")

	b.transformTrappedCatsToCheese()

	assertBoard(t, b, "#####", "#*.*#", "#####")
}

func TestRestingCatsStayWhileAnotherCatIsActive(t *testing.T) {
	b := boardFrom(t, "#####", "#c.C#", "#####")

	b.transformTrappedCatsToCheese()

	assertBoard(t, b, "#####", "#c.C#", "#####")
}

func TestTrappedCatTurnsIntoCheeseOnTheFollowingTick(t *testing.T) {
	b := boardFrom(t,
		"#####",
		"#OOO#",
		"#OCO#",
		"#OOO#",
		"#R..#",
		"#####",
	)
	b.RemainingWaves = 1

	b.updateCats(newSeededRandom(1))
	if got := b.at(&Position{2, 2}); got != CatResting {
		t.Fatalf("after first tick cat = %c, want resting", objectToGlyph[got])
	}

	b.updateCats(newSeededRandom(1))
	if got := b.at(&Position{2, 2}); got != Cheese {
		t.Fatalf("after second tick cell = %c, want cheese", objectToGlyph[got])
	}
	if b.RemainingWaves != 1 {
		t.Errorf("RemainingWaves = %d, want 1 (no new wave in the same tick)", b.RemainingWaves)
	}
}

func TestNewWaveSpawnsOneCatAwayFromTheRodent(t *testing.T) {
	for seed := range uint64(100) {
		b := newTestBoard(SinglePlayer, emptyLevel, seed)
		b.RemainingWaves = 2

		b.respawnCats(newSeededRandom(seed))

		cats := find(b, Cat)
		if len(cats) != 1 {
			t.Fatalf("found %d cats, want 1", len(cats))
		}
		if d := b.distance(&cats[0], b.findRodent()); d <= 5 {
			t.Fatalf("cat spawned at %v, %v cells from the rodent, want more than 5", cats[0], d)
		}
	}
}

func TestNewWaveSpawnsAwayFromBothRodents(t *testing.T) {
	for seed := range uint64(100) {
		b := newTestBoard(Cooperative, emptyLevel, seed)

		b.respawnCats(newSeededRandom(seed))

		cat := find(b, Cat)[0]
		if d := b.distance(&cat, b.findRodent()); d <= 5 {
			t.Fatalf("cat spawned %v cells from the rodent", d)
		}
		if d := b.distance(&cat, b.findAnotherRodent()); d <= 5 {
			t.Fatalf("cat spawned %v cells from the other rodent", d)
		}
	}
}

func TestUpdateCatsStartsTheNextWaveWhenNoCatsAreLeft(t *testing.T) {
	b := newTestBoard(SinglePlayer, emptyLevel, 1)
	b.RemainingWaves = 4

	b.updateCats(newSeededRandom(1))

	if b.RemainingWaves != 3 {
		t.Errorf("RemainingWaves = %d, want 3", b.RemainingWaves)
	}
	if n := len(b.findAllCats()); n != 1 {
		t.Errorf("found %d cats, want 1", n)
	}
}

func TestUpdateCatsDoesNothingWhenAllWavesAreDone(t *testing.T) {
	b := newTestBoard(SinglePlayer, emptyLevel, 1)
	b.RemainingWaves = 0
	before := render(b)

	b.updateCats(newSeededRandom(1))

	if n := len(b.findAllCats()); n != 0 {
		t.Errorf("found %d cats, want 0", n)
	}
	if render(b) != before {
		t.Error("board changed")
	}
}

func TestFindAllCatsIncludesRestingCats(t *testing.T) {
	b := boardFrom(t, "#####", "#C.c#", "#####")

	got := deref(b.findAllCats())

	if len(got) != 2 || got[0] != (Position{1, 1}) || got[1] != (Position{1, 3}) {
		t.Errorf("findAllCats = %v, want [{1 1} {1 3}]", got)
	}
}

func TestSecondCatAfterTheRodentIsEaten(t *testing.T) {
	b := boardFrom(t, "#####", "#CRC#", "#####")

	b.moveCats()

	assertBoard(t, b, "#####", "#.Cc#", "#####")
	if len(b.rodentDeath) != 1 {
		t.Errorf("rodentDeath = %v, want one death", deref(b.rodentDeath))
	}
}

func TestSecondCatChasesTheOtherRodentAfterTheRodentIsEaten(t *testing.T) {
	b := boardFrom(t, "########", "#CRC..A#", "########")

	b.moveCats()

	assertBoard(t, b, "########", "#.C.C.A#", "########")
}

func TestCatWithoutRodentsTakesTheFirstFreeCell(t *testing.T) {
	b := boardFrom(t, "####", "#C.#", "#..#", "####")

	b.moveCat(&Position{1, 1})

	assertBoard(t, b, "####", "#.C#", "#..#", "####")
}
