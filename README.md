
# Go, Rodent's Revenge!
This is a simple clone of the classic game [Rodent's Revenge](https://en.wikipedia.org/wiki/Rodent%27s_Revenge), where you play as a mouse trying to trap cats in a maze.
The game is written in Go and uses [raylib](https://github.com/gen2brain/raylib-go).

Obviously <u>**I do not own the rights to the original game**</u>, but I wanted to try and recreate it in Go as a fun project.

![Game play](./assets/game.png)

## Compile and run the game
1. Make sure you have Go installed on your machine. You can download it from [here](https://golang.org/dl/).
2. Run `go build && ./go-rodents-revenge`

## Play in the browser
A playable WebAssembly build is auto-deployed to GitHub Pages on every push to `main` —
see [tpreviero.github.io/go-rodents-revenge](https://tpreviero.github.io/go-rodents-revenge/).

The web build swaps raylib-go for [Raylib-Go-Wasm](https://github.com/BrownNPC/Raylib-Go-Wasm), which needs Go 1.26 (the `go` command fetches it automatically).
To build and serve it locally:

```bash
./web/build.sh
python3 -m http.server --directory dist/web 8000
```

## Controls
- _Arrow keys_: Move the rodent (8 directions)
- `P`: Pause the game
- `Right Shift + UP`: Increase difficulty (speeds up the cats)
- `Right Shift + DOWN`: Decrease difficulty (slows down the cats)
- `Right Shift + RIGHT`: Skip to the next level
- `Right Shift + LEFT`: Go back to the previous level
- `Right Shift + M`: Switch to between single player and cooperative game
- `?`: Show the help screen

## What's next
- [x] Include assets as part of the game binary
- [ ] Implement balls of purple yarn
- [ ] Add a pattern (or randomness?) to the respawning of the cats. The original game seems to be using the pattern 1->2->2->1
- [x] Add an intro/help screen to display the instructions and the controls
- [ ] Add remaining levels of the game
- [ ] Add time to the top bar
