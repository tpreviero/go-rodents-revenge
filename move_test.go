package main

import (
	"slices"
	"testing"
	"time"
)

func TestMove(t *testing.T) {
	tests := []struct {
		name       string
		board      []string
		from       Position
		move       *Move
		want       []string
		wantResult bool
		wantPoints int
		wantDeaths []Position
	}{
		{
			name:  "rodent steps into empty cell",
			board: []string{"####", "#R.#", "####"}, from: Position{1, 1}, move: right,
			want: []string{"####", "#.R#", "####"}, wantResult: true,
		},
		{
			name:  "rodent moves diagonally",
			board: []string{"####", "#R.#", "#..#", "####"}, from: Position{1, 1}, move: downRight,
			want: []string{"####", "#..#", "#.R#", "####"}, wantResult: true,
		},
		{
			name:  "wall blocks the rodent",
			board: []string{"###", "#R#", "###"}, from: Position{1, 1}, move: right,
			want: []string{"###", "#R#", "###"}, wantResult: false,
		},
		{
			name:  "rodent pushes one obstacle",
			board: []string{"#####", "#RO.#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.RO#", "#####"}, wantResult: true,
		},
		{
			name:  "rodent pushes a long chain of obstacles",
			board: []string{"#######", "#ROOO.#", "#######"}, from: Position{1, 1}, move: right,
			want: []string{"#######", "#.ROOO#", "#######"}, wantResult: true,
		},
		{
			name:  "rodent pushes obstacles diagonally",
			board: []string{"#####", "#R..#", "#.O.#", "#...#", "#####"}, from: Position{1, 1}, move: downRight,
			want: []string{"#####", "#...#", "#.R.#", "#..O#", "#####"}, wantResult: true,
		},
		{
			name:  "wall at the end of a chain blocks the push",
			board: []string{"#####", "#ROO#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#ROO#", "#####"}, wantResult: false,
		},
		{
			name:  "rodent eats cheese",
			board: []string{"####", "#R*#", "####"}, from: Position{1, 1}, move: right,
			want: []string{"####", "#.R#", "####"}, wantResult: true, wantPoints: 100,
		},
		{
			name:  "feature: pushed obstacle destroys cheese without scoring",
			board: []string{"#####", "#RO*#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.RO#", "#####"}, wantResult: true,
		},
		{
			name:  "rodent walking into a cat dies",
			board: []string{"#####", "#RC.#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.C.#", "#####"}, wantResult: true, wantDeaths: []Position{{1, 1}},
		},
		{
			name:  "obstacle cannot be pushed into a trap",
			board: []string{"#####", "#ROT#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#ROT#", "#####"}, wantResult: false,
		},
		{
			name:  "obstacle pushed into a sinkhole disappears",
			board: []string{"#####", "#ROS#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.RS#", "#####"}, wantResult: true,
		},
		{
			name:  "feature: a chain of obstacles pushes a cat",
			board: []string{"#######", "#ROOC.#", "#######"}, from: Position{1, 1}, move: right,
			want: []string{"#######", "#.ROOC#", "#######"}, wantResult: true,
		},
		{
			name:  "feature: a pushed cat lands on cheese",
			board: []string{"######", "#ROC*#", "######"}, from: Position{1, 1}, move: right,
			want: []string{"######", "#.ROC#", "######"}, wantResult: true,
		},
		{
			name:  "a cat cannot be pushed into a sinkhole",
			board: []string{"######", "#ROCS#", "######"}, from: Position{1, 1}, move: right,
			want: []string{"######", "#ROCS#", "######"}, wantResult: false,
		},
		{
			name:  "a cat cannot be pushed into a wall",
			board: []string{"#####", "#ROC#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#ROC#", "#####"}, wantResult: false,
		},
		{
			name:  "rodent cannot push the other rodent",
			board: []string{"#####", "#RA.#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.RA#", "#####"}, wantResult: true,
		},
		{
			name:  "pushed obstacle squashes the other rodent into a cat",
			board: []string{"#######", "#ROAC.#", "#######"}, from: Position{1, 1}, move: right,
			want: []string{"#######", "#.ROC.#", "#######"}, wantResult: true, wantDeaths: []Position{{1, 3}},
		},
		{
			name:  "other rodent eats cheese",
			board: []string{"####", "#A*#", "####"}, from: Position{1, 1}, move: right,
			want: []string{"####", "#.A#", "####"}, wantResult: true, wantPoints: 100,
		},
		{
			name:  "other rodent pushes obstacles",
			board: []string{"#####", "#AO.#", "#####"}, from: Position{1, 1}, move: right,
			want: []string{"#####", "#.AO#", "#####"}, wantResult: true,
		},
		{
			name:  "feature: a two-cell move jumps over an obstacle",
			board: []string{"#####", "#RO.#", "#####"}, from: Position{1, 1}, move: &Move{0, 2},
			want: []string{"#####", "#.OR#", "#####"}, wantResult: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := gameWith(boardFrom(t, tc.board...))
			pos := tc.from

			got := g.move(&pos, tc.move)

			assertBoard(t, g.Board, tc.want...)
			if got != tc.wantResult {
				t.Errorf("move returned %v, want %v", got, tc.wantResult)
			}
			if g.Points != tc.wantPoints {
				t.Errorf("points = %d, want %d", g.Points, tc.wantPoints)
			}
			if got := deref(g.Board.rodentDeath); !slices.Equal(got, tc.wantDeaths) {
				t.Errorf("rodentDeath = %v, want %v", got, tc.wantDeaths)
			}
		})
	}
}

func TestMoveIntoTrapKillsRodentAndUsesUpTrap(t *testing.T) {
	g := gameWith(boardFrom(t, "#####", "#RT.#", "#####"))

	got := g.move(&Position{1, 1}, right)

	assertBoard(t, g.Board, "#####", "#...#", "#####")
	if got {
		t.Error("move returned true, want false")
	}
	if len(g.Board.rodentDeath) != 1 || *g.Board.rodentDeath[0] != (Position{1, 2}) {
		t.Errorf("rodentDeath = %v, want one death at {1 2}", deref(g.Board.rodentDeath))
	}
}

func TestMoveIntoSinkHole(t *testing.T) {
	tests := []struct {
		name  string
		board []string
		want  []string
		since func(*Board) time.Time
	}{
		{
			name:  "rodent",
			board: []string{"####", "#RS#", "####"},
			want:  []string{"####", "#.r#", "####"},
			since: func(b *Board) time.Time { return b.RodentInSinkHoleSince },
		},
		{
			name:  "other rodent",
			board: []string{"####", "#AS#", "####"},
			want:  []string{"####", "#.a#", "####"},
			since: func(b *Board) time.Time { return b.AnotherRodentInSinkHoleSince },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := gameWith(boardFrom(t, tc.board...))
			now := clockOf(g).Now()

			got := g.move(&Position{1, 1}, right)

			assertBoard(t, g.Board, tc.want...)
			if got {
				t.Error("move returned true, want false")
			}
			if s := tc.since(g.Board); !s.Equal(now) {
				t.Errorf("sinkhole timer = %v, want the time of the move", s)
			}
		})
	}
}

func TestRodentStuckInSinkHole(t *testing.T) {
	tests := []struct {
		name     string
		glyph    string
		freed    string
		setSince func(*Board, time.Time)
	}{
		{"rodent", "r", "R", func(b *Board, t time.Time) { b.RodentInSinkHoleSince = t }},
		{"other rodent", "a", "A", func(b *Board, t time.Time) { b.AnotherRodentInSinkHoleSince = t }},
	}
	for _, tc := range tests {
		t.Run(tc.name+" cannot move just before the duration elapses", func(t *testing.T) {
			g := gameWith(boardFrom(t, "#####", "#"+tc.glyph+"..#", "#####"))
			tc.setSince(g.Board, clockOf(g).Now())
			clockOf(g).Advance(config.SinkHoleDuration - time.Nanosecond)

			if g.move(&Position{1, 1}, right) {
				t.Error("move returned true, want false")
			}
			assertBoard(t, g.Board, "#####", "#"+tc.glyph+"..#", "#####")
		})

		t.Run(tc.name+" is freed in place once the duration elapses", func(t *testing.T) {
			g := gameWith(boardFrom(t, "#####", "#"+tc.glyph+"..#", "#####"))
			tc.setSince(g.Board, clockOf(g).Now())
			clockOf(g).Advance(config.SinkHoleDuration)

			if g.move(&Position{1, 1}, right) {
				t.Error("move returned true, want false")
			}
			assertBoard(t, g.Board, "#####", "#"+tc.freed+"..#", "#####")
		})
	}
}

func deref(ps []*Position) []Position {
	out := make([]Position, len(ps))
	for i, p := range ps {
		out[i] = *p
	}
	return out
}
