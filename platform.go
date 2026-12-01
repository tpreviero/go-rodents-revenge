package main

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Input interface {
	IsKeyPressed(key int32) bool
	IsKeyDown(key int32) bool
	CharPressed() int32
}

type Random interface {
	Between(min, max int) int
}

type Clock interface {
	Now() time.Time
}

type Platform struct {
	Input  Input
	Random Random
	Clock  Clock
}

func RaylibPlatform() Platform {
	return Platform{Input: raylibInput{}, Random: raylibRandom{}, Clock: systemClock{}}
}

type raylibInput struct{}

func (raylibInput) IsKeyPressed(key int32) bool { return rl.IsKeyPressed(key) }

func (raylibInput) IsKeyDown(key int32) bool { return rl.IsKeyDown(key) }

func (raylibInput) CharPressed() int32 { return rl.GetCharPressed() }

type raylibRandom struct{}

func (raylibRandom) Between(min, max int) int {
	return int(rl.GetRandomValue(int32(min), int32(max)))
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
