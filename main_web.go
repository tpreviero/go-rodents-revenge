//go:build js

package main

import rl "github.com/gen2brain/raylib-go/raylib"

func runMainLoop(frame func()) {
	rl.SetMain(frame)
}

func unloadImage(*rl.Image) {}
