# puzzle

Puzzle game in Go

## Dependencies
- Go 1.22
- [Ebiten](https://github.com/hajimehoshi/ebiten/v2)

## Image scaling

Large images are scaled without distortion. The default mode is `fit`, which keeps the complete board visible within the available screen area. Select another mode with `--scale`:

- `fit`: fit the entire image within the available width and height
- `width`: fit the image width and preserve its aspect ratio
- `height`: fit the image height and preserve its aspect ratio
- `none`: use the image's natural size

For example:

```sh
go run . --image assets/one.png --scale fit
```

The same setting can be provided with `PUZZLE_SCALE`.


## WASM

To build to WASM just run `make build`:

- The files you need to serve are inside `docs` folder
- It is possible to test it locally by running `make start`. A file server will start at port `:8080`

![Game image](game.jpeg)
