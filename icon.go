package main

// Иконка 16x16 встроенная (белый квадрат с буквой N)
// Можешь заменить на настоящую .ico позже
var iconData = []byte{
	0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x10, 0x10,
	0x00, 0x00, 0x01, 0x00, 0x20, 0x00, 0x68, 0x04,
	0x00, 0x00, 0x16, 0x00, 0x00, 0x00, 0x28, 0x00,
	0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x20, 0x00,
	0x00, 0x00, 0x01, 0x00, 0x20, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x04, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
}

func getIcon() []byte {
	// Генерируем простую иконку программно
	width, height := 16, 16
	// ICO header
	ico := []byte{
		0x00, 0x00, // reserved
		0x01, 0x00, // type: icon
		0x01, 0x00, // count: 1
		// Directory entry
		byte(width), byte(height), // size
		0x00,       // colors
		0x00,       // reserved
		0x01, 0x00, // planes
		0x20, 0x00, // bits per pixel
	}

	dataSize := width * height * 4
	bmpHeaderSize := 40
	totalDataSize := bmpHeaderSize + dataSize
	offset := 6 + 16 // header + directory

	ico = append(ico,
		byte(totalDataSize), byte(totalDataSize>>8),
		byte(totalDataSize>>16), byte(totalDataSize>>24),
		byte(offset), byte(offset>>8),
		byte(offset>>16), byte(offset>>24),
	)

	// BMP header
	bmp := make([]byte, 40)
	bmp[0] = 40 // header size
	bmp[4] = byte(width)
	bmp[8] = byte(height * 2)
	bmp[12] = 1 // planes
	bmp[14] = 32 // bpp

	ico = append(ico, bmp...)

	// Pixel data (BGRA, bottom-up)
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			// Зелёный фон с буквой N
			r, g, b, a := byte(0x2E), byte(0xCC), byte(0x71), byte(0xFF)

			// Рисуем букву N
			isN := false
			if x >= 3 && x <= 5 && y >= 3 && y <= 12 {
				isN = true
			}
			if x >= 10 && x <= 12 && y >= 3 && y <= 12 {
				isN = true
			}
			if x >= 5 && x <= 10 && (x-5+3) == y {
				isN = true
			}

			if isN {
				r, g, b = 0xFF, 0xFF, 0xFF
			}

			ico = append(ico, b, g, r, a)
		}
	}

	return ico
}