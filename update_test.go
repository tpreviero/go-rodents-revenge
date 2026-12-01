package main

import (
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func press(g *Game, keys ...int32) {
	in := inputOf(g)
	in.press(keys...)
	g.Update()
	in.press()
}

func pressWithShift(g *Game, key int32) {
	in := inputOf(g)
	in.hold(rl.KeyRightShift)
	press(g, key)
	in.hold()
}

func openGame(mode GameType) *Game {
	return gameWith(newTestBoard(mode, emptyLevel, 1))
}

func TestPauseKeyTogglesPause(t *testing.T) {
	g := openGame(SinglePlayer)

	press(g, rl.KeyP)
	if g.GameState != Pause {
		t.Fatalf("GameState = %d after P, want Pause", g.GameState)
	}

	press(g, rl.KeyP)
	if g.GameState != Playing {
		t.Fatalf("GameState = %d after second P, want Playing", g.GameState)
	}
}

func TestPausedGameFreezesCatsAndRodent(t *testing.T) {
	g := openGame(SinglePlayer)
	g.GameState = Pause
	before := render(g.Board)

	clockOf(g).Advance(time.Minute)
	press(g, rl.KeyUp)

	if render(g.Board) != before {
		t.Errorf("board changed while paused:\n%s", render(g.Board))
	}
}

func TestDifficultyKeys(t *testing.T) {
	tests := []struct {
		name string
		from GameSpeed
		key  int32
		want GameSpeed
	}{
		{"faster", Slow, rl.KeyUp, Medium},
		{"no faster than blazing", Blazing, rl.KeyUp, Blazing},
		{"slower", Slow, rl.KeyDown, Snail},
		{"no slower than snail", Snail, rl.KeyDown, Snail},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := openGame(SinglePlayer)
			g.GameSpeed = tc.from
			rodent := *g.Board.findRodent()

			pressWithShift(g, tc.key)

			if g.GameSpeed != tc.want {
				t.Errorf("GameSpeed = %v, want %v", g.GameSpeed, tc.want)
			}
			if *g.Board.findRodent() != rodent {
				t.Error("rodent moved while changing difficulty")
			}
		})
	}
}

func TestLevelSkipKeys(t *testing.T) {
	g := openGame(SinglePlayer)

	pressWithShift(g, rl.KeyRight)
	if g.CurrentLevel != 1 {
		t.Fatalf("CurrentLevel = %d after Shift+Right, want 1", g.CurrentLevel)
	}

	pressWithShift(g, rl.KeyLeft)
	if g.CurrentLevel != 0 {
		t.Fatalf("CurrentLevel = %d after Shift+Left, want 0", g.CurrentLevel)
	}
}

func TestSwitchingToCooperativeAddsTheOtherRodentForFree(t *testing.T) {
	g := openGame(SinglePlayer)

	pressWithShift(g, rl.KeyM)

	if g.GameType != Cooperative {
		t.Errorf("GameType = %d, want Cooperative", g.GameType)
	}
	if n := len(find(g.Board, AnotherRodent)); n != 1 {
		t.Errorf("found %d other rodents, want 1", n)
	}
	if g.RemainingLives != 2 {
		t.Errorf("RemainingLives = %d, want 2", g.RemainingLives)
	}
}

func TestSwitchingToSinglePlayer(t *testing.T) {
	tests := []struct {
		name  string
		setup func(g *Game)
	}{
		{"removes the other rodent", func(*Game) {}},
		{"after the other rodent died", func(g *Game) { g.Board.set(&find(g.Board, AnotherRodent)[0], Empty) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := openGame(Cooperative)
			g.GameType = Cooperative
			tt.setup(g)

			pressWithShift(g, rl.KeyM)

			if g.GameType != SinglePlayer {
				t.Errorf("GameType = %d, want SinglePlayer", g.GameType)
			}
			if n := len(find(g.Board, AnotherRodent)); n != 0 {
				t.Errorf("found %d other rodents, want 0", n)
			}
			if g.RemainingLives != 2 {
				t.Errorf("RemainingLives = %d, want 2", g.RemainingLives)
			}
		})
	}
}

func TestSwitchingToSinglePlayerLeavesTheSinkHoleTheOtherRodentWasIn(t *testing.T) {
	g := openGame(Cooperative)
	g.GameType = Cooperative
	at := find(g.Board, AnotherRodent)[0]
	g.Board.set(&at, AnotherRodentSinkHole)

	pressWithShift(g, rl.KeyM)

	if got := g.Board.at(&at); got != SinkHole {
		t.Errorf("cell = %d, want SinkHole", got)
	}
}

func TestCatsMoveOnceTheIntervalElapses(t *testing.T) {
	for speed, interval := range config.CatUpdateIntervals {
		g := openGame(SinglePlayer)
		g.GameSpeed = speed
		start := g.Board.LastCatUpdate

		clockOf(g).Advance(interval - time.Millisecond)
		press(g)
		if n := len(g.Board.findAllCats()); n != 0 || !g.Board.LastCatUpdate.Equal(start) {
			t.Fatalf("%v: cats updated before the interval elapsed", speed)
		}

		clockOf(g).Advance(time.Millisecond)
		press(g)
		if n := len(g.Board.findAllCats()); n != 1 {
			t.Fatalf("%v: found %d cats once the interval elapsed, want 1", speed, n)
		}
		if g.Board.RemainingWaves != 3 {
			t.Errorf("%v: RemainingWaves = %d, want 3", speed, g.Board.RemainingWaves)
		}
		if !g.Board.LastCatUpdate.Equal(clockOf(g).Now()) {
			t.Errorf("%v: LastCatUpdate = %v, want %v", speed, g.Board.LastCatUpdate, clockOf(g).Now())
		}
	}
}

func TestEatenRodentCostsALifeAndRespawns(t *testing.T) {
	tests := []struct {
		name   string
		mode   GameType
		rodent Object
	}{
		{"rodent", SinglePlayer, Rodent},
		{"other rodent", Cooperative, AnotherRodent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := openGame(tc.mode)
			g.GameType = tc.mode
			g.Board.set(&find(g.Board, tc.rodent)[0], Empty)

			press(g)

			if g.RemainingLives != 1 {
				t.Errorf("RemainingLives = %d, want 1", g.RemainingLives)
			}
			if n := len(find(g.Board, tc.rodent)); n != 1 {
				t.Errorf("found %d after respawn, want 1", n)
			}
			if g.GameState != Playing {
				t.Errorf("GameState = %d, want Playing", g.GameState)
			}
		})
	}
}

func TestEatenRodentWithoutLivesIsGameOver(t *testing.T) {
	tests := []struct {
		name   string
		mode   GameType
		rodent Object
	}{
		{"rodent", SinglePlayer, Rodent},
		{"other rodent", Cooperative, AnotherRodent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := openGame(tc.mode)
			g.GameType = tc.mode
			g.RemainingLives = 0
			g.Board.set(&find(g.Board, tc.rodent)[0], Empty)

			press(g)

			if g.GameState != GameOver {
				t.Errorf("GameState = %d, want GameOver", g.GameState)
			}
			if n := len(find(g.Board, tc.rodent)); n != 0 {
				t.Errorf("found %d after game over, want 0", n)
			}
		})
	}
}

func TestLevelIsClearedWhenNoCatsOrWavesAreLeft(t *testing.T) {
	g := openGame(SinglePlayer)
	g.Board.RemainingWaves = 0

	press(g)

	if g.CurrentLevel != 1 {
		t.Errorf("CurrentLevel = %d, want 1", g.CurrentLevel)
	}
}

func TestClearingTheLastLevelStaysOnTheWinAcrossFrames(t *testing.T) {
	g := openGame(SinglePlayer)
	g.CurrentLevel = len(levelsToCustomization) - 1
	g.Board.RemainingWaves = 0

	press(g)
	press(g)
	press(g)

	if g.CurrentLevel != len(levelsToCustomization) || g.GameState != Win {
		t.Errorf("level %d state %d, want to stay on the win", g.CurrentLevel, g.GameState)
	}
}

func TestLevelIsNotClearedWhileWavesAreLeft(t *testing.T) {
	g := openGame(SinglePlayer)
	g.Board.RemainingWaves = 1

	press(g)

	if g.CurrentLevel != 0 {
		t.Errorf("CurrentLevel = %d, want 0", g.CurrentLevel)
	}
}

func TestMovementKeys(t *testing.T) {
	tests := []struct {
		name string
		mode GameType
		who  Object
		keys []int32
		want Move
	}{
		{"up arrow", SinglePlayer, Rodent, []int32{rl.KeyUp}, Move{-1, 0}},
		{"down arrow", SinglePlayer, Rodent, []int32{rl.KeyDown}, Move{1, 0}},
		{"left arrow", SinglePlayer, Rodent, []int32{rl.KeyLeft}, Move{0, -1}},
		{"right arrow", SinglePlayer, Rodent, []int32{rl.KeyRight}, Move{0, 1}},
		{"keypad 8", SinglePlayer, Rodent, []int32{rl.KeyKp8}, Move{-1, 0}},
		{"keypad 2", SinglePlayer, Rodent, []int32{rl.KeyKp2}, Move{1, 0}},
		{"keypad 4", SinglePlayer, Rodent, []int32{rl.KeyKp4}, Move{0, -1}},
		{"keypad 6", SinglePlayer, Rodent, []int32{rl.KeyKp6}, Move{0, 1}},
		{"keypad 7", SinglePlayer, Rodent, []int32{rl.KeyKp7}, Move{-1, -1}},
		{"keypad 9", SinglePlayer, Rodent, []int32{rl.KeyKp9}, Move{-1, 1}},
		{"keypad 1", SinglePlayer, Rodent, []int32{rl.KeyKp1}, Move{1, -1}},
		{"keypad 3", SinglePlayer, Rodent, []int32{rl.KeyKp3}, Move{1, 1}},
		{"two arrows make a diagonal", SinglePlayer, Rodent, []int32{rl.KeyUp, rl.KeyRight}, Move{-1, 1}},
		{"opposite arrows cancel out", SinglePlayer, Rodent, []int32{rl.KeyUp, rl.KeyDown}, Move{0, 0}},
		{"same direction twice moves one cell", SinglePlayer, Rodent, []int32{rl.KeyUp, rl.KeyKp8}, Move{-1, 0}},
		{"W", Cooperative, AnotherRodent, []int32{rl.KeyW}, Move{-1, 0}},
		{"S", Cooperative, AnotherRodent, []int32{rl.KeyS}, Move{1, 0}},
		{"A", Cooperative, AnotherRodent, []int32{rl.KeyA}, Move{0, -1}},
		{"D", Cooperative, AnotherRodent, []int32{rl.KeyD}, Move{0, 1}},
		{"Q", Cooperative, AnotherRodent, []int32{rl.KeyQ}, Move{-1, -1}},
		{"E", Cooperative, AnotherRodent, []int32{rl.KeyE}, Move{-1, 1}},
		{"Z", Cooperative, AnotherRodent, []int32{rl.KeyZ}, Move{1, -1}},
		{"C", Cooperative, AnotherRodent, []int32{rl.KeyC}, Move{1, 1}},
		{"arrows do not move the other rodent", Cooperative, AnotherRodent, []int32{rl.KeyUp}, Move{0, 0}},
		{"WASD do not move the rodent", Cooperative, Rodent, []int32{rl.KeyW}, Move{0, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := openGame(tc.mode)
			g.GameType = tc.mode
			start := find(g.Board, tc.who)[0]

			press(g, tc.keys...)

			want := Position{start.Row + tc.want.Row, start.Column + tc.want.Column}
			if got := find(g.Board, tc.who); len(got) != 1 || got[0] != want {
				t.Errorf("position = %v, want %v", got, want)
			}
		})
	}
}

func TestRodentCannotMoveOnceTheGameHasEnded(t *testing.T) {
	for _, state := range []GameState{GameOver, Win} {
		g := openGame(SinglePlayer)
		g.GameState = state
		before := render(g.Board)

		press(g, rl.KeyUp)

		if render(g.Board) != before {
			t.Errorf("state %d: rodent moved", state)
		}
	}
}

func TestRaylibRandomStaysWithinBounds(t *testing.T) {
	r := raylibRandom{}
	for range 1000 {
		if v := r.Between(1, 22); v < 1 || v > 22 {
			t.Fatalf("Between(1, 22) = %d", v)
		}
	}
}

func TestSecondRodentKeysDoNothingInSinglePlayer(t *testing.T) {
	for _, key := range []int32{rl.KeyW, rl.KeyA, rl.KeyS, rl.KeyD, rl.KeyQ, rl.KeyE, rl.KeyZ, rl.KeyC} {
		g := openGame(SinglePlayer)
		before := render(g.Board)

		press(g, key)

		if render(g.Board) != before {
			t.Errorf("key %d changed the board in single player", key)
		}
	}
}

func TestPauseKeyDoesNothingOnceTheGameHasEnded(t *testing.T) {
	for _, state := range []GameState{GameOver, Win} {
		g := openGame(SinglePlayer)
		g.GameState = state

		press(g, rl.KeyP)

		if g.GameState != state {
			t.Errorf("GameState = %d after P, want %d", g.GameState, state)
		}
	}
}

func TestHelpIsRequestedByTypingAQuestionMark(t *testing.T) {
	tests := []struct {
		name  string
		chars []int32
		want  bool
	}{
		{"nothing typed", nil, false},
		{"question mark", []int32{'?'}, true},
		{"question mark after other keys", []int32{'w', 'a', '?'}, true},
		{"slash", []int32{'/'}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := &fakeInput{chars: tt.chars}

			if got := helpRequested(in); got != tt.want {
				t.Errorf("helpRequested = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTwoKeysForTheSameDirectionMoveOneCell(t *testing.T) {
	tests := []struct {
		name  string
		board []string
		keys  []int32
		want  []string
	}{
		{"next to the wall", []string{"#####", "#R..#", "#...#", "#####"}, []int32{rl.KeyUp, rl.KeyKp8}, []string{"#####", "#R..#", "#...#", "#####"}},
		{"in front of a wall", []string{"#######", "#R#...#", "#######"}, []int32{rl.KeyRight, rl.KeyKp6}, []string{"#######", "#R#...#", "#######"}},
		{"in the open", []string{"######", "#R...#", "######"}, []int32{rl.KeyRight, rl.KeyKp6}, []string{"######", "#.R..#", "######"}},
		{"other rodent", []string{"######", "#...A#", "#....#", "######"}, []int32{rl.KeyA, rl.KeyQ}, []string{"######", "#...A#", "#....#", "######"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := gameWith(boardFrom(t, tt.board...))
			inputOf(g).press(tt.keys...)

			g.moveRodent()

			assertBoard(t, g.Board, tt.want...)
		})
	}
}

func TestRespawnedRodentsLandAwayFromCats(t *testing.T) {
	cat := Position{15, 15}
	level := func(p *Position, _ Random) Object {
		if p.Row <= 3 && p.Column <= 3 || stepsBetween(*p, cat) <= 2 {
			return Empty
		}
		return Obstacle
	}
	tests := []struct {
		name   string
		mode   GameType
		rodent Object
	}{
		{"rodent", SinglePlayer, Rodent},
		{"other rodent", Cooperative, AnotherRodent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := gameWith(newTestBoard(tc.mode, level, 1))
			for _, p := range find(g.Board, Rodent, AnotherRodent) {
				g.Board.set(&p, Obstacle)
			}
			g.Board.set(&cat, Cat)

			for range 20 {
				g.respawn(tc.rodent)
				got := find(g.Board, tc.rodent)
				if len(got) != 1 {
					t.Fatalf("found %d after respawn, want 1", len(got))
				}
				if d := g.Board.distance(&got[0], &cat); d <= 5 {
					t.Fatalf("respawned at %v, %v steps from the cat", got[0], d)
				}
				g.Board.set(&got[0], Empty)
			}
		})
	}
}
