package main

import (
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const boardSize = 23

func TestNewBoardSinglePlayer(t *testing.T) {
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	b := NewBoard(SinglePlayer, func(*Position, Random) Object { return Cheese }, newSeededRandom(1), now)

	assertFrame(t, b)
	for i := 1; i < boardSize-1; i++ {
		for j := 1; j < boardSize-1; j++ {
			want := Cheese
			if i == 11 && j == 11 {
				want = Rodent
			}
			if got := b.Objects[i][j]; got != want {
				t.Fatalf("cell (%d,%d) = %c, want %c", i, j, objectToGlyph[got], objectToGlyph[want])
			}
		}
	}
	if b.RemainingWaves != 4 {
		t.Errorf("RemainingWaves = %d, want 4", b.RemainingWaves)
	}
	if !b.LastCatUpdate.Equal(now) {
		t.Errorf("LastCatUpdate = %v, want the creation time", b.LastCatUpdate)
	}
	if len(b.rodentDeath) != 0 {
		t.Errorf("rodentDeath = %v, want empty", deref(b.rodentDeath))
	}
}

func TestNewBoardCooperative(t *testing.T) {
	b := newTestBoard(Cooperative, emptyLevel, 1)

	assertFrame(t, b)
	if got := find(b, Rodent); len(got) != 1 || got[0] != (Position{11, 10}) {
		t.Errorf("rodents = %v, want [{11 10}]", got)
	}
	if got := find(b, AnotherRodent); len(got) != 1 || got[0] != (Position{11, 12}) {
		t.Errorf("other rodents = %v, want [{11 12}]", got)
	}
	if b.at(&Position{11, 11}) != Empty {
		t.Error("centre cell should come from the level in cooperative mode")
	}
}

func TestLevelsAreNumberedContiguouslyFromZero(t *testing.T) {
	for i := range len(levelsToCustomization) {
		if levelsToCustomization[i] == nil {
			t.Errorf("level %d is missing", i)
		}
	}
}

func TestEveryLevelProducesAValidBoard(t *testing.T) {
	for level := range len(levelsToCustomization) {
		for _, mode := range []GameType{SinglePlayer, Cooperative} {
			for seed := range uint64(200) {
				b := newTestBoard(mode, levelsToCustomization[level], seed)

				assertFrame(t, b)
				wantRodents, wantOthers := 1, 0
				if mode == Cooperative {
					wantOthers = 1
				}
				if n := len(find(b, Rodent)); n != wantRodents {
					t.Fatalf("level %d mode %d: %d rodents, want %d", level, mode, n, wantRodents)
				}
				if n := len(find(b, AnotherRodent)); n != wantOthers {
					t.Fatalf("level %d mode %d: %d other rodents, want %d", level, mode, n, wantOthers)
				}
				if n := len(find(b, Cat, CatResting, RodentSinkHole, AnotherRodentSinkHole, Cheese)); n != 0 {
					t.Fatalf("level %d mode %d: %d unexpected cats/cheese/occupied sinkholes", level, mode, n)
				}
				if n := len(find(b, Empty)); n <= 5 {
					t.Fatalf("level %d mode %d: only %d empty cells", level, mode, n)
				}
			}
		}
	}
}

func TestLevelOneIsASquareOfObstacles(t *testing.T) {
	b := newTestBoard(SinglePlayer, levelsToCustomization[0], 1)

	for i := 1; i < boardSize-1; i++ {
		for j := 1; j < boardSize-1; j++ {
			want := Empty
			if i >= 4 && i <= 18 && j >= 4 && j <= 18 {
				want = Obstacle
			}
			if i == 11 && j == 11 {
				want = Rodent
			}
			if got := b.Objects[i][j]; got != want {
				t.Fatalf("cell (%d,%d) = %c, want %c", i, j, objectToGlyph[got], objectToGlyph[want])
			}
		}
	}
}

func TestLevelFourIsACheckerboardWithSinkHoles(t *testing.T) {
	for seed := range uint64(50) {
		b := newTestBoard(SinglePlayer, levelsToCustomization[3], seed)
		for i := 1; i < boardSize-1; i++ {
			for j := 1; j < boardSize-1; j++ {
				got := b.Objects[i][j]
				inner := i > 1 && i < 21 && j > 1 && j < 21
				switch {
				case i == 11 && j == 11:
				case !inner && got != Empty:
					t.Fatalf("cell (%d,%d) = %c, want empty outside the checkerboard", i, j, objectToGlyph[got])
				case inner && got == SinkHole:
				case inner && (i+j)%2 == 1 && got != Obstacle:
					t.Fatalf("cell (%d,%d) = %c, want obstacle", i, j, objectToGlyph[got])
				case inner && (i+j)%2 == 0 && got != Empty:
					t.Fatalf("cell (%d,%d) = %c, want empty", i, j, objectToGlyph[got])
				}
			}
		}
	}
}

func TestOnlyTheLastLevelHasTraps(t *testing.T) {
	for level := range len(levelsToCustomization) - 1 {
		for seed := range uint64(100) {
			if n := len(find(newTestBoard(SinglePlayer, levelsToCustomization[level], seed), Trap)); n != 0 {
				t.Fatalf("level %d has %d traps", level, n)
			}
		}
	}
}

func TestNewGame(t *testing.T) {
	for _, mode := range []GameType{SinglePlayer, Cooperative} {
		g := NewGame(mode, fakePlatform(1))

		if g.GameState != Playing || g.GameType != mode || g.Points != 0 ||
			g.RemainingLives != 2 || g.CurrentLevel != 0 || g.GameSpeed != Slow {
			t.Errorf("NewGame(%d) = %+v", mode, *g)
		}
		if g.Board == nil || g.Board.RemainingWaves != 4 {
			t.Errorf("NewGame(%d) has no fresh board", mode)
		}
	}
}

func TestNextLevelLoadsAFreshBoardAndKeepsProgress(t *testing.T) {
	g := NewGame(Cooperative, fakePlatform(1))
	g.Points, g.RemainingLives, g.GameSpeed = 300, 1, Fast
	old := g.Board

	g.NextLevel()

	if g.CurrentLevel != 1 {
		t.Errorf("CurrentLevel = %d, want 1", g.CurrentLevel)
	}
	if g.Board == old {
		t.Error("board was not replaced")
	}
	if len(find(g.Board, AnotherRodent)) != 1 {
		t.Error("cooperative mode not kept on the new board")
	}
	if g.Points != 300 || g.RemainingLives != 1 || g.GameSpeed != Fast || g.GameState != Playing {
		t.Errorf("progress not kept: %+v", *g)
	}
}

func TestNextLevelAfterTheLastLevelIsAWin(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	g.CurrentLevel = len(levelsToCustomization) - 1
	old := g.Board

	g.NextLevel()

	if g.GameState != Win {
		t.Errorf("GameState = %d, want Win", g.GameState)
	}
	if g.Board != old {
		t.Error("board should stay as it was on a win")
	}
}

func TestPreviousLevel(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	g.CurrentLevel = 3
	g.GameState = Pause
	old := g.Board

	g.PreviousLevel()

	if g.CurrentLevel != 2 || g.GameState != Playing || g.Board == old {
		t.Errorf("after PreviousLevel: level %d state %d, board replaced %v", g.CurrentLevel, g.GameState, g.Board != old)
	}
}

func TestPreviousLevelOnTheFirstLevelDoesNothing(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	old := g.Board

	g.PreviousLevel()

	if g.CurrentLevel != 0 || g.Board != old {
		t.Errorf("first level changed: level %d", g.CurrentLevel)
	}
}

func TestPreviousLevelAfterWinReturnsToTheLastLevel(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	g.CurrentLevel = len(levelsToCustomization) - 1
	g.NextLevel()

	g.PreviousLevel()

	if g.CurrentLevel != len(levelsToCustomization)-1 || g.GameState != Playing {
		t.Errorf("level %d state %d, want the last level, playing", g.CurrentLevel, g.GameState)
	}
}

func TestNextLevelAfterAWinDoesNothing(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	g.CurrentLevel = len(levelsToCustomization) - 1
	g.NextLevel()
	won := g.Board

	g.NextLevel()
	g.NextLevel()

	if g.CurrentLevel != len(levelsToCustomization) || g.GameState != Win || g.Board != won {
		t.Errorf("level %d state %d board replaced %v, want to stay on the win", g.CurrentLevel, g.GameState, g.Board != won)
	}
}

func TestPreviousLevelAfterSkippingPastTheEnd(t *testing.T) {
	g := NewGame(SinglePlayer, fakePlatform(1))
	g.CurrentLevel = len(levelsToCustomization) - 1
	g.NextLevel()
	g.NextLevel()

	g.PreviousLevel()

	if g.CurrentLevel != len(levelsToCustomization)-1 || g.GameState != Playing {
		t.Errorf("level %d state %d, want the last level, playing", g.CurrentLevel, g.GameState)
	}
}

func TestCatUpdateIntervals(t *testing.T) {
	want := map[GameSpeed]time.Duration{
		Snail: 2 * time.Second, Slow: time.Second, Medium: 750 * time.Millisecond,
		Fast: 500 * time.Millisecond, Blazing: 250 * time.Millisecond,
	}
	for speed, d := range want {
		g := &Game{GameSpeed: speed}
		if got := g.catUpdateInterval(); got != d {
			t.Errorf("%v: interval %v, want %v", speed, got, d)
		}
	}
}

func TestGameSpeedNames(t *testing.T) {
	want := []string{"Snail", "Slow", "Medium", "Fast", "Blazing"}
	for speed := Snail; speed <= Blazing; speed++ {
		if got := speed.String(); got != want[speed] {
			t.Errorf("GameSpeed(%d) = %q, want %q", speed, got, want[speed])
		}
	}
}

func TestDistanceIsManhattan(t *testing.T) {
	b := &Board{}
	if d := b.distance(&Position{1, 2}, &Position{4, 0}); d != 5 {
		t.Errorf("distance = %v, want 5", d)
	}
}

func TestFindRodentIncludesSinkHoles(t *testing.T) {
	tests := []struct {
		row        string
		rodent     *Position
		anotherOne *Position
	}{
		{"#R.A#", &Position{1, 1}, &Position{1, 3}},
		{"#r.a#", &Position{1, 1}, &Position{1, 3}},
		{"#...#", nil, nil},
	}
	for _, tc := range tests {
		b := boardFrom(t, "#####", tc.row, "#####")
		if got := b.findRodent(); !samePos(got, tc.rodent) {
			t.Errorf("%s: findRodent = %v, want %v", tc.row, got, tc.rodent)
		}
		if got := b.findAnotherRodent(); !samePos(got, tc.anotherOne) {
			t.Errorf("%s: findAnotherRodent = %v, want %v", tc.row, got, tc.anotherOne)
		}
	}
}

func TestDeathAnimationFinishesAfterEveryFrame(t *testing.T) {
	a := &Animation{texture: rl.Texture2D{Width: int32(3 * config.TextureSquareSize)}}
	for counter, want := range map[int]bool{0: false, 9: false, 10: false, 25: false, 29: false, 30: true} {
		a.frameCounter = counter
		if got := a.Finished(); got != want {
			t.Errorf("Finished() at frame %d = %v, want %v", counter, got, want)
		}
	}
}

func assertFrame(t testing.TB, b *Board) {
	t.Helper()
	if len(b.Objects) != boardSize {
		t.Fatalf("board has %d rows, want %d", len(b.Objects), boardSize)
	}
	for i, row := range b.Objects {
		if len(row) != boardSize {
			t.Fatalf("row %d has %d cells, want %d", i, len(row), boardSize)
		}
		for j, o := range row {
			edge := i == 0 || j == 0 || i == boardSize-1 || j == boardSize-1
			if edge && o != Wall {
				t.Fatalf("frame cell (%d,%d) = %c, want wall", i, j, objectToGlyph[o])
			}
		}
	}
}

func samePos(a, b *Position) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
