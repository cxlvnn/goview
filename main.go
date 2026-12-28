package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"

	"github.com/disintegration/imaging"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 600
	screenHeight = 420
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
	ebitenutil.DebugPrint(screen, "Hello World")
	screen.DrawImage(Img, nil)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 420, 260
}

func main() {
	args := os.Args
	if len(args) == 1 {
		check_err(ErrNoArgs, "")
	}

	img_path := args[1]

	img, err := loadImage(img_path)
	check_err(err, img_path)
	img = resizeImage(img, 180, 120)

	Img = ebiten.NewImageFromImage(img)

	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle(img_path)
	if err := ebiten.RunGame(&App{}); err != nil {
		if errors.Is(err, QPressed) {
			fmt.Println(err.Error())
			return
		}
		log.Fatal(err)
	}

	fmt.Println(img.At(10, 10))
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

func loadImage(file_path string) (image.Image, error) {
	img, err := imaging.Open(file_path)
	if err != nil {
		return nil, err
	}

	return img, nil
}

func resizeImage(img image.Image, w, h int) image.Image {
	resized_img := imaging.Resize(img, w, h, imaging.Lanczos)

	return resized_img
}
