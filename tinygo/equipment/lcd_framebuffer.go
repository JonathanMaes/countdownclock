package equipment

// Converts 8-bit red, green and blue values (0-255) to 16 bit hex value in 565 format.
func (lcd *LCD_1inch8) Color(R, G, B byte) uint16 {
	R16 := uint16(R)
	G16 := uint16(G)
	B16 := uint16(B)
	highByte := (((G16 & 0b00011100) << 3) + ((B16 & 0b11111000) >> 3)) << 8
	lowByte := (R16 & 0b11111000) + ((G16 & 0b11100000) >> 5)
	return highByte + lowByte
}

// Converts 16-bit hex value in 565 form to 8-bit red, green and blue values (0-255).
func (lcd *LCD_1inch8) RGB(color565 uint16) (byte, byte, byte) {
	R := (color565 >> 3 & 0b11111) << 3
	G := ((color565 >> 13 & 0b111) + ((color565 & 0b111) << 3)) << 2
	B := (color565 >> 8 & 0b11111) << 3
	return byte(R), byte(G), byte(B)
}

// Set pixel (x,y) to an RGB565 color.
func (lcd *LCD_1inch8) SetPixel(x, y int, color uint16) {
	if x < 0 || x >= lcd.Width || y < 0 || y >= lcd.Height {
		return
	}
	offset := (y*lcd.Width + x) * 2
	if offset+1 >= len(lcd.buffer) {
		return
	}
	lcd.buffer[offset] = byte(color)
	lcd.buffer[offset+1] = byte(color >> 8)
}

// Returns the RGB565 pixel color, or false if the coordinate is out of range.
func (lcd *LCD_1inch8) GetPixel(x, y int) (uint16, bool) {
	if x < 0 || x >= lcd.Width || y < 0 || y >= lcd.Height {
		return 0, false
	}
	offset := (y*lcd.Width + x) * 2
	if offset+1 >= len(lcd.buffer) {
		return 0, false
	}
	return uint16(lcd.buffer[offset]) | uint16(lcd.buffer[offset+1])<<8, true
}

// Set pixel (x,y) to an RGB888 (hex) color.
func (lcd *LCD_1inch8) SetPixelRGB(x, y int, rgb uint32) {
	color := lcd.Color(byte(rgb>>16), byte(rgb>>8), byte(rgb))
	lcd.SetPixel(x, y, color)
}

// Set uniform RGB565 color across the screen.
func (lcd *LCD_1inch8) Fill(color uint16) {
	low, high := byte(color), byte(color>>8)
	for i := 0; i+1 < len(lcd.buffer); i += 2 {
		lcd.buffer[i] = low
		lcd.buffer[i+1] = high
	}
}

// Set uniform RGB565 color within a rectangle.
func (lcd *LCD_1inch8) FillRect(x, y, width, height int, color uint16) {
	if width <= 0 || height <= 0 || x >= lcd.Width || y >= lcd.Height {
		return
	}
	if x < 0 {
		width += x
		x = 0
	}
	if y < 0 {
		height += y
		y = 0
	}
	if width <= 0 || height <= 0 {
		return
	}
	if width > lcd.Width-x {
		width = lcd.Width - x
	}
	if height > lcd.Height-y {
		height = lcd.Height - y
	}

	low, high := byte(color), byte(color>>8)
	for row := 0; row < height; row++ {
		offset := ((y+row)*lcd.Width + x) * 2
		end := offset + width*2
		if end > len(lcd.buffer) {
			end = len(lcd.buffer)
		}
		for i := offset; i+1 < end; i += 2 {
			lcd.buffer[i] = low
			lcd.buffer[i+1] = high
		}
	}
}

// Horizontal line with given RGB565 color.
func (lcd *LCD_1inch8) HLine(x, y, width int, color uint16) {
	lcd.FillRect(x, y, width, 1, color)
}

// Vertical line with given RGB565 color.
func (lcd *LCD_1inch8) VLine(x, y, height int, color uint16) {
	lcd.FillRect(x, y, 1, height, color)
}

// Rectangular outline with given RGB565 color.
func (lcd *LCD_1inch8) Rect(x, y, width, height int, color uint16) {
	if width <= 0 || height <= 0 {
		return
	}
	lcd.HLine(x, y, width, color)
	if height > 1 {
		lcd.HLine(x, y+height-1, width, color)
	}
	if height > 2 {
		lcd.VLine(x, y+1, height-2, color)
		if width > 1 {
			lcd.VLine(x+width-1, y+1, height-2, color)
		}
	}
}

// Text with top left corner of its bounding box at (x,y), in given RGB565 color.
func (lcd *LCD_1inch8) Text(text string, x, y int, color uint16) {
	lineStart := x
	for _, char := range text {
		if char == '\n' {
			x = lineStart
			y += 8
			continue
		}
		if char == '\r' {
			continue
		}
		if char < 32 || char > 127 {
			char = 127
		}
		glyph := lcdFramebufFont[char-32]
		for column, bits := range glyph {
			for row := 0; row < 8; row++ {
				if bits&(1<<uint(row)) != 0 {
					lcd.SetPixel(x+column, y+row, color)
				}
			}
		}
		x += 8
	}
}
