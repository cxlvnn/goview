package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/disintegration/imaging"
)

func main() {
	img, err := loadImage("misc/tree.png")
	check_err(err)
	img = resizeImage(img, 80, 60)

	bounds := img.Bounds()
	// clear the screen
	fmt.Printf("\x1b[2J")
	// move cursor to top left
	fmt.Printf("\x1b[H")
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			fmt.Printf("\x1b[38;2;%d;%d;%dm█", r>>8, g>>8, b>>8)
		}
		fmt.Println()
	}
}

func check_err(e error) {
	if e != nil {
		panic(e)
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
