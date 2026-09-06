# puzzle

Puzzle game in Go

## Dependencies
- Go 1.22
- [Ebiten](https://github.com/hajimehoshi/ebiten/v2)

## Image scaling

Images are scaled without distortion and are never enlarged beyond their natural resolution. The default mode is `fit`, which keeps the complete board visible within the available screen area. Scaling is calculated from the current window or fullscreen viewport. Select another mode with `--scale`:

- `fit`: fit the entire image within the available width and height
- `width`: fit the image width and preserve its aspect ratio
- `height`: fit the image height and preserve its aspect ratio
- `none`: use the image's natural size

The scale modes only downscale images; upscaling is not supported yet. In fullscreen, `none` keeps the board at its natural size while the other modes fit the board to the viewport.

When `--image` is omitted, the first supported image in the sorted `--image-dir` catalog is used. For example:

```sh
go run . --image assets/one.png --scale fit
```

The same setting can be provided with `PUZZLE_SCALE`.

The `Next image` action reads supported image files from the top level of `assets/` by default. Use `--image-dir` to select another folder, or set `PUZZLE_IMAGE_DIR`:

```sh
go run . --image-dir /path/to/images
```

![Game image](game.jpeg)
