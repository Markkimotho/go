package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

// Flipped scale for dark terminal backgrounds (light pixels = dense characters)
const asciiScale = " .:-=+*#%@"

func main() {
	file, err := os.Open("input.jpeg")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Printf("Error decoding image: %v\n", err)
		return
	}

	bounds := img.Bounds()
	imgWidth := bounds.Max.X - bounds.Min.X
	imgHeight := bounds.Max.Y - bounds.Min.Y

	// Target width for your terminal output
	targetWidth := 100

	// Calculate scale factors. Terminal fonts are roughly 2x taller than wide,
	// so we multiply the height scale by 2 to compensate for the font aspect ratio.
	scaleX := float64(imgWidth) / float64(targetWidth)
	scaleY := scaleX * 2.0

	// Render the loop using float steps to preserve exact proportions
	for y := 0.0; y < float64(imgHeight); y += scaleY {
		for x := 0.0; x < float64(imgWidth); x += scaleX {

			// Get pixel coordinates
			pixelX := bounds.Min.X + int(x)
			pixelY := bounds.Min.Y + int(y)

			// Boundaries safety check
			if pixelX >= bounds.Max.X {
				pixelX = bounds.Max.X - 1
			}
			if pixelY >= bounds.Max.Y {
				pixelY = bounds.Max.Y - 1
			}

			r, g, b, _ := img.At(pixelX, pixelY).RGBA()

			// Scale down from 16-bit to 8-bit bytes
			rByte := uint8(r >> 8)
			gByte := uint8(g >> 8)
			bByte := uint8(b >> 8)

			// Calculate luminance
			luminance := uint8(0.299*float64(rByte) + 0.587*float64(gByte) + 0.114*float64(bByte))

			// Print character
			fmt.Print(string(getAsciiChar(luminance)))
		}
		fmt.Println()
	}
}

func getAsciiChar(scale uint8) byte {
	index := int(scale) * (len(asciiScale) - 1) / 255
	return asciiScale[index]
}
