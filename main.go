package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/disintegration/imaging"
)

var ErrNoArgs = errors.New("no images given, pelase provide one\n")

func main() {
	args := os.Args
	if len(args) == 1 {
		check_err(ErrNoArgs, "")
	}

	img_path := args[1]

	img, err := loadImage(img_path)
	check_err(err, img_path)
	img = resizeImage(img, 80, 60)

	bounds := img.Bounds()
	// clear the screen
	fmt.Printf("\x1b[2J")
	// move cursor to top left
	fmt.Printf("\x1b[H")
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			fmt.Printf("\033[38;2;%d;%d;%dm█", r>>8, g>>8, b>>8)
		}
		fmt.Println()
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
