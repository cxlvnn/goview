package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 800
	screenHeight = 800
)

var (
	ErrNoArgs = errors.New("no images given, pelase provide one\n")
	QPressed  = errors.New("Q pressed, exiting the program")

	Img *ebiten.Image
)

type App struct{}

func (a *App) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyQ) {
		return QPressed
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	w, h := Img.Bounds().Dx(), Img.Bounds().Dy()

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(screenWidth-w)/2, float64(screenHeight-h)/2)
	screen.DrawImage(Img, op)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	args := os.Args
	if len(args) == 1 {
		check_err(ErrNoArgs, "")
	}

	img_path := args[1]

	img, _, err := ebitenutil.NewImageFromFile(img_path)
	if err != nil {
		check_err(err, img_path)
		return
	}
	Img = img

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle(img_path)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(&App{}); err != nil {
		if errors.Is(err, QPressed) {
			fmt.Println(err.Error())
			return
		}
		log.Fatal(err)
	}
}

func check_err(e error, file_path string) {
	if e != nil {
		if errors.Is(e, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "goview: '%s': does not exist\n", file_path)
		} else if errors.Is(e, os.ErrPermission) {
			fmt.Fprintf(os.Stderr, "goview: '%s': permission denied\n", file_path)
		} else if errors.Is(e, image.ErrFormat) {
			fmt.Fprintf(os.Stderr, "goview: '%s': unknown format\n", file_path)
		} else {
			fmt.Fprintf(os.Stderr, "goview: %s", e.Error())
		}

		os.Exit(1)
	}
}
