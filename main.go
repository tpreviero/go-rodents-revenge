package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	game := NewGame(SinglePlayer, RaylibPlatform())

	ui := NewUI()
	defer ui.Close()

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		if helpRequested(game.platform.Input) {
			ui.showHelp = !ui.showHelp
		}

		game.Update()
		ui.Draw(game)

		rl.EndDrawing()
	}
}

func helpRequested(in Input) bool {
	for c := in.CharPressed(); c != 0; c = in.CharPressed() {
		if c == '?' {
			return true
		}
	}
	return false
}

func (g *Game) Update() {
	if g.platform.Input.IsKeyPressed(rl.KeyP) {
		switch g.GameState {
		case Pause:
			g.GameState = Playing
		case Playing:
			g.GameState = Pause
		}
	}
	if g.platform.Input.IsKeyDown(rl.KeyRightShift) && g.platform.Input.IsKeyPressed(rl.KeyRight) {
		g.NextLevel()
		return
	}
	if g.platform.Input.IsKeyDown(rl.KeyRightShift) && g.platform.Input.IsKeyPressed(rl.KeyLeft) {
		g.PreviousLevel()
		return
	}
	if g.platform.Input.IsKeyDown(rl.KeyRightShift) && g.platform.Input.IsKeyPressed(rl.KeyUp) {
		if g.GameSpeed < Blazing {
			g.GameSpeed++
		}
		return
	}
	if g.platform.Input.IsKeyDown(rl.KeyRightShift) && g.platform.Input.IsKeyPressed(rl.KeyDown) {
		if g.GameSpeed > Snail {
			g.GameSpeed--
		}
		return
	}

	if g.platform.Input.IsKeyDown(rl.KeyRightShift) && g.platform.Input.IsKeyPressed(rl.KeyM) {
		if g.GameType == SinglePlayer {
			g.RemainingLives++
			g.GameType = Cooperative
		} else {
			g.GameType = SinglePlayer
			if anotherRodent := g.Board.findAnotherRodent(); anotherRodent != nil {
				if g.Board.at(anotherRodent) == AnotherRodentSinkHole {
					g.Board.set(anotherRodent, SinkHole)
				} else {
					g.Board.set(anotherRodent, Empty)
				}
			}
		}
	}

	if g.GameState == Playing {
		currentTime := g.platform.Clock.Now()
		if currentTime.Sub(g.Board.LastCatUpdate) >= g.catUpdateInterval() {
			g.Board.updateCats(g.platform.Random)
			g.Board.LastCatUpdate = currentTime
		}
	}

	rodent := g.Board.findRodent()
	if rodent == nil {
		// the rodent has been eaten by a cat
		if g.RemainingLives == 0 {
			g.GameState = GameOver
			return
		}

		g.RemainingLives--
		g.respawn(Rodent)
	}

	anotherRodent := g.Board.findAnotherRodent()
	if g.GameType == Cooperative && anotherRodent == nil {
		// the another rodent has been eaten by a cat
		if g.RemainingLives == 0 {
			g.GameState = GameOver
			return
		}

		g.RemainingLives--
		g.respawn(AnotherRodent)
	}

	if len(g.Board.findAllCats()) == 0 && g.Board.RemainingWaves == 0 {
		g.NextLevel()
	}

	if g.GameState == Playing {
		g.moveRodent()
	}
}

func (g *Game) move(position *Position, move *Move) bool {
	next := position.after(move)

	b := g.Board

	if (b.at(position) == Rodent || b.at(position) == AnotherRodent) && b.at(next) == Cat {
		b.set(position, Empty)
		b.rodentDeath = append(b.rodentDeath, position)
		return true
	}

	if b.at(position) == Rodent && b.at(next) == Cheese {
		b.set(position, Empty)
		b.set(next, Rodent)
		g.Points += config.CheesePoints
		return true
	}

	if b.at(position) == AnotherRodent && b.at(next) == Cheese {
		b.set(position, Empty)
		b.set(next, AnotherRodent)
		g.Points += config.CheesePoints
		return true
	}

	if (b.at(position) == Rodent || b.at(position) == AnotherRodent) && b.at(next) == Trap {
		b.set(position, Empty)
		b.set(next, Empty)
		g.Board.rodentDeath = append(g.Board.rodentDeath, next)
		return false
	}

	if b.at(position) == Rodent && b.at(next) == SinkHole {
		b.set(position, Empty)
		b.set(next, RodentSinkHole)
		b.RodentInSinkHoleSince = g.platform.Clock.Now()
		return false
	}

	if b.at(position) == AnotherRodent && b.at(next) == SinkHole {
		b.set(position, Empty)
		b.set(next, AnotherRodentSinkHole)
		b.AnotherRodentInSinkHoleSince = g.platform.Clock.Now()
		return false
	}

	if b.at(position) == RodentSinkHole {
		if g.platform.Clock.Now().Sub(b.RodentInSinkHoleSince) >= config.SinkHoleDuration {
			b.set(position, Rodent)
		}
		return false
	}

	if b.at(position) == AnotherRodentSinkHole {
		if g.platform.Clock.Now().Sub(b.AnotherRodentInSinkHoleSince) >= config.SinkHoleDuration {
			b.set(position, AnotherRodent)
		}
		return false
	}

	if b.at(position) == Obstacle && b.at(next) == SinkHole {
		return true
	}

	if b.at(position) == Obstacle && b.at(next) == Trap {
		return false
	}

	if b.at(position) == Cat && b.at(next) == SinkHole {
		return false
	}

	if b.at(next) == Wall {
		return false
	}

	if b.at(next) == Empty || b.at(next) == Cheese {
		b.set(next, b.at(position))
		b.set(position, Empty)
		return true
	}

	if g.move(next, move) {
		b.set(next, b.at(position))
		b.set(position, Empty)
		return true
	}

	return false
}
