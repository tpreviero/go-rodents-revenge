package main

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

var glyphToObject = map[rune]Object{
	'.': Empty,
	'#': Wall,
	'O': Obstacle,
	'R': Rodent,
	'A': AnotherRodent,
	'r': RodentSinkHole,
	'a': AnotherRodentSinkHole,
	'C': Cat,
	'c': CatResting,
	'*': Cheese,
	'S': SinkHole,
	'T': Trap,
}

var objectToGlyph = func() map[Object]rune {
	m := make(map[Object]rune, len(glyphToObject))
	for g, o := range glyphToObject {
		m[o] = g
	}
	return m
}()

var (
	right     = &Move{0, 1}
	downRight = &Move{1, 1}
)

func boardFrom(t testing.TB, rows ...string) *Board {
	t.Helper()
	b := &Board{rodentDeath: make([]*Position, 0)}
	for i, r := range rows {
		row := make([]Object, 0, len(r))
		for _, g := range r {
			o, ok := glyphToObject[g]
			if !ok {
				t.Fatalf("boardFrom: row %d has unknown glyph %q", i, g)
			}
			row = append(row, o)
		}
		if len(b.Objects) > 0 && len(row) != len(b.Objects[0]) {
			t.Fatalf("boardFrom: row %d has %d cells, want %d", i, len(row), len(b.Objects[0]))
		}
		b.Objects = append(b.Objects, row)
	}
	return b
}

func render(b *Board) string {
	lines := make([]string, len(b.Objects))
	for i, row := range b.Objects {
		var sb strings.Builder
		for _, o := range row {
			g, ok := objectToGlyph[o]
			if !ok {
				g = '?'
			}
			sb.WriteRune(g)
		}
		lines[i] = sb.String()
	}
	return strings.Join(lines, "\n")
}

func assertBoard(t testing.TB, b *Board, want ...string) {
	t.Helper()
	got, exp := render(b), strings.Join(want, "\n")
	if got != exp {
		t.Errorf("board mismatch\n--- got\n%s\n--- want\n%s", got, exp)
	}
}

type seededRandom struct{ r *rand.Rand }

func newSeededRandom(seed uint64) seededRandom {
	return seededRandom{rand.New(rand.NewPCG(seed, seed))}
}

func (s seededRandom) Between(min, max int) int { return min + s.r.IntN(max-min+1) }

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type fakeInput struct {
	pressed, down map[int32]bool
	chars         []int32
}

func (f *fakeInput) CharPressed() int32 {
	if len(f.chars) == 0 {
		return 0
	}
	c := f.chars[0]
	f.chars = f.chars[1:]
	return c
}

func (f *fakeInput) IsKeyPressed(key int32) bool { return f.pressed[key] }

func (f *fakeInput) IsKeyDown(key int32) bool { return f.down[key] || f.pressed[key] }

func (f *fakeInput) hold(keys ...int32) { f.down = keySet(keys) }

func (f *fakeInput) press(keys ...int32) { f.pressed = keySet(keys) }

func keySet(keys []int32) map[int32]bool {
	m := make(map[int32]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}

func fakePlatform(seed uint64) Platform {
	return Platform{
		Input:  &fakeInput{},
		Random: newSeededRandom(seed),
		Clock:  &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func inputOf(g *Game) *fakeInput { return g.platform.Input.(*fakeInput) }

func clockOf(g *Game) *fakeClock { return g.platform.Clock.(*fakeClock) }

func gameWith(b *Board) *Game {
	return &Game{Board: b, GameState: Playing, GameType: SinglePlayer, RemainingLives: 2, platform: fakePlatform(1)}
}

func newTestBoard(mode GameType, level BoardCustomization, seed uint64) *Board {
	return NewBoard(mode, level, newSeededRandom(seed), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
}

func find(b *Board, objs ...Object) []Position {
	var out []Position
	for i, row := range b.Objects {
		for j, o := range row {
			for _, want := range objs {
				if o == want {
					out = append(out, Position{i, j})
				}
			}
		}
	}
	return out
}

func stepsBetween(a, b Position) int {
	dr, dc := a.Row-b.Row, a.Column-b.Column
	if dr < 0 {
		dr = -dr
	}
	if dc < 0 {
		dc = -dc
	}
	return max(dr, dc)
}

func emptyLevel(*Position, Random) Object { return Empty }

func TestBoardDSLRoundTrip(t *testing.T) {
	rows := []string{
		"#####",
		"#RA.#",
		"#ra*#",
		"#Cc.#",
		"#OST#",
		"#####",
	}
	assertBoard(t, boardFrom(t, rows...), rows...)
}
