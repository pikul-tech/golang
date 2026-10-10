package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
)

func renderTSPL(data []byte) (image.Image, error) {
	marker := []byte("BITMAP ")

	pos := bytes.Index(data, marker)
	if pos < 0 {
		return nil, fmt.Errorf("nie znaleziono BITMAP")
	}

	start := pos + len(marker)

	// Znajdź pierwszy przecinek po nagłówku.
	// Nagłówek ma postać:
	// x,y,widthBytes,height,mode,
	commaCount := 0
	headerEnd := -1

	for i := start; i < len(data); i++ {
		if data[i] == ',' {
			commaCount++

			if commaCount == 5 {
				headerEnd = i
				break
			}
		}
	}

	if headerEnd < 0 {
		return nil, fmt.Errorf("nieprawidłowy nagłówek BITMAP")
	}

	header := string(data[start:headerEnd])

	parts := strings.Split(header, ",")

	if len(parts) != 5 {
		return nil, fmt.Errorf("nieprawidłowy nagłówek BITMAP: %q", header)
	}

	widthBytes, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return nil, fmt.Errorf("width: %w", err)
	}

	height, err := strconv.Atoi(strings.TrimSpace(parts[3]))
	if err != nil {
		return nil, fmt.Errorf("height: %w", err)
	}

	expected := widthBytes * height

	// RAW zaczyna się dokładnie po ostatnim przecinku.
	bitmapStart := headerEnd + 1

	if bitmapStart+expected > len(data) {
		return nil, fmt.Errorf(
			"za mało danych bitmapy: %d, oczekiwano %d",
			len(data)-bitmapStart,
			expected,
		)
	}

	bitmap := data[bitmapStart : bitmapStart+expected]
	width := widthBytes * 8

	img := image.NewGray(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			b := bitmap[y*widthBytes+x/8]
			if b&(1<<uint(7-x%8)) != 0 {
				img.SetGray(x, y, color.Gray{Y: 255})
			} else {
				img.SetGray(x, y, color.Gray{Y: 0})
			}
			//negatyw
			// if b&(1<<uint(7-x%8)) != 0 {
			// 	img.SetGray(x, y, color.Gray{Y: 0})
			// } else {
			// 	img.SetGray(x, y, color.Gray{Y: 255})
			// }
		}
	}

	return img, nil
}

// // DOPASOWUJE SIEDO NAGŁOWKA TSPL - ale Arek wysyła zawse identyczny nagłówek, więc nie ma sensu tego używać. Wystarczy BITMAP
// package main

// import (
// 	"bytes"
// 	"fmt"
// 	"image"
// 	"image/color"
// 	"strconv"
// 	"strings"
// )

// func renderTSPL(data []byte) (image.Image, error) {
// 	// ============================================================
// 	// SIZE
// 	// ============================================================

// 	sizePos := bytes.Index(data, []byte("SIZE "))
// 	if sizePos < 0 {
// 		return nil, fmt.Errorf("nie znaleziono SIZE")
// 	}

// 	sizeStart := sizePos + len("SIZE ")
// 	sizeEnd := bytes.IndexByte(data[sizeStart:], '\n')

// 	if sizeEnd < 0 {
// 		sizeEnd = len(data) - sizeStart
// 	}

// 	sizeLine := strings.TrimSpace(
// 		string(data[sizeStart : sizeStart+sizeEnd]),
// 	)

// 	sizeParts := strings.Split(sizeLine, ",")

// 	if len(sizeParts) < 2 {
// 		return nil, fmt.Errorf("nieprawidłowy SIZE: %q", sizeLine)
// 	}

// 	sizeWidthMM, err := strconv.ParseFloat(
// 		strings.TrimSpace(strings.TrimSuffix(sizeParts[0], "mm")),
// 		64,
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("SIZE width: %w", err)
// 	}

// 	sizeHeightMM, err := strconv.ParseFloat(
// 		strings.TrimSpace(strings.TrimSuffix(sizeParts[1], "mm")),
// 		64,
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("SIZE height: %w", err)
// 	}

// 	// ============================================================
// 	// SHIFT
// 	// ============================================================

// 	shiftPos := bytes.Index(data, []byte("SHIFT "))
// 	if shiftPos < 0 {
// 		return nil, fmt.Errorf("nie znaleziono SHIFT")
// 	}

// 	shiftStart := shiftPos + len("SHIFT ")
// 	shiftEnd := bytes.IndexByte(data[shiftStart:], '\n')

// 	if shiftEnd < 0 {
// 		shiftEnd = len(data) - shiftStart
// 	}

// 	shiftLine := strings.TrimSpace(
// 		string(data[shiftStart : shiftStart+shiftEnd]),
// 	)

// 	shiftParts := strings.FieldsFunc(shiftLine, func(r rune) bool {
// 		return r == ',' || r == ' ' || r == '\t'
// 	})

// 	if len(shiftParts) < 2 {
// 		return nil, fmt.Errorf("nieprawidłowy SHIFT: %q", shiftLine)
// 	}

// 	shiftXMM, err := strconv.ParseFloat(shiftParts[0], 64)
// 	if err != nil {
// 		return nil, fmt.Errorf("SHIFT X: %w", err)
// 	}

// 	shiftYMM, err := strconv.ParseFloat(shiftParts[1], 64)
// 	if err != nil {
// 		return nil, fmt.Errorf("SHIFT Y: %w", err)
// 	}

// 	// ============================================================
// 	// BITMAP
// 	// ============================================================

// 	marker := []byte("BITMAP ")
// 	pos := bytes.Index(data, marker)

// 	if pos < 0 {
// 		return nil, fmt.Errorf("nie znaleziono BITMAP")
// 	}

// 	start := pos + len(marker)

// 	// BITMAP:
// 	// x,y,widthBytes,height,mode,
// 	commaCount := 0
// 	headerEnd := -1

// 	for i := start; i < len(data); i++ {
// 		if data[i] == ',' {
// 			commaCount++

// 			if commaCount == 5 {
// 				headerEnd = i
// 				break
// 			}
// 		}
// 	}

// 	if headerEnd < 0 {
// 		return nil, fmt.Errorf("nieprawidłowy nagłówek BITMAP")
// 	}

// 	header := string(data[start:headerEnd])
// 	parts := strings.Split(header, ",")

// 	if len(parts) != 5 {
// 		return nil, fmt.Errorf(
// 			"nieprawidłowy nagłówek BITMAP: %q",
// 			header,
// 		)
// 	}

// 	bitmapX, err := strconv.Atoi(
// 		strings.TrimSpace(parts[0]),
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("BITMAP x: %w", err)
// 	}

// 	bitmapY, err := strconv.Atoi(
// 		strings.TrimSpace(parts[1]),
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("BITMAP y: %w", err)
// 	}

// 	widthBytes, err := strconv.Atoi(
// 		strings.TrimSpace(parts[2]),
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("BITMAP width: %w", err)
// 	}

// 	height, err := strconv.Atoi(
// 		strings.TrimSpace(parts[3]),
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("BITMAP height: %w", err)
// 	}

// 	expected := widthBytes * height

// 	// Dane bitmapy zaczynają się dokładnie po ostatnim przecinku.
// 	bitmapStart := headerEnd + 1

// 	if bitmapStart+expected > len(data) {
// 		return nil, fmt.Errorf(
// 			"za mało danych bitmapy: %d, oczekiwano %d",
// 			len(data)-bitmapStart,
// 			expected,
// 		)
// 	}

// 	bitmap := data[bitmapStart : bitmapStart+expected]

// 	// ============================================================
// 	// ROZMIAR CANVASU
// 	// ============================================================

// 	// DPI drukarki.
// 	const dpi = 300.0

// 	mmToPx := func(mm float64) int {
// 		return int(mm*dpi/25.4 + 0.5)
// 	}

// 	canvasWidth := mmToPx(sizeWidthMM)
// 	canvasHeight := mmToPx(sizeHeightMM)

// 	// SHIFT podany w mm.
// 	shiftX := mmToPx(shiftXMM)
// 	shiftY := mmToPx(shiftYMM)

// 	// ============================================================
// 	// CANVAS
// 	// ============================================================

// 	// Domyślnie image.Gray jest czarny.
// 	// Ustawiamy więc całe tło na biało.
// 	img := image.NewGray(
// 		image.Rect(
// 			0,
// 			0,
// 			canvasWidth,
// 			canvasHeight,
// 		),
// 	)

// 	for y := 0; y < canvasHeight; y++ {
// 		for x := 0; x < canvasWidth; x++ {
// 			img.SetGray(
// 				x,
// 				y,
// 				color.Gray{Y: 255},
// 			)
// 		}
// 	}

// 	// ============================================================
// 	// BITMAP -> CANVAS
// 	// ============================================================

// 	bitmapWidth := widthBytes * 8

// 	destX := shiftX + bitmapX
// 	destY := shiftY + bitmapY

// 	for y := 0; y < height; y++ {
// 		for x := 0; x < bitmapWidth; x++ {

// 			b := bitmap[y*widthBytes+x/8]

// 			px := destX + x
// 			py := destY + y

// 			// Obcinamy wszystko poza canvasem.
// 			if px < 0 ||
// 				py < 0 ||
// 				px >= canvasWidth ||
// 				py >= canvasHeight {
// 				continue
// 			}

// 			// Zachowujemy Twoją pierwotną interpretację:
// 			//
// 			// bit = 1 -> BIAŁY
// 			// bit = 0 -> CZARNY

// 			if b&(1<<uint(7-x%8)) != 0 {
// 				img.SetGray(
// 					px,
// 					py,
// 					color.Gray{Y: 255},
// 				)
// 			} else {
// 				img.SetGray(
// 					px,
// 					py,
// 					color.Gray{Y: 0},
// 				)
// 			}
// 		}
// 	}

// 	return img, nil
// }
