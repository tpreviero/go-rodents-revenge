//go:build !js

package main

import rl "github.com/gen2brain/raylib-go/raylib"

func runMainLoop(frame func()) {
	for !rl.WindowShouldClose() {
		frame()
	}
}

func unloadImage(image *rl.Image) {
	rl.UnloadImage(image)
}
