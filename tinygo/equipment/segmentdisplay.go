package equipment

import (
	"CountdownClock/util"
	"machine"
	"strings"
)

func NewSegmentDisplayDefault() SegmentDisplay {
	return NewSegmentDisplay(machine.GP4, machine.GP5, 0x70)
}

func NewSegmentDisplay(sdapin, sclpin machine.Pin, address uint16) (sd SegmentDisplay) {
	i2c := machine.I2C0
	err := i2c.Configure(machine.I2CConfig{
		SCL: sclpin,
		SDA: sdapin,
	})
	if err != nil {
		println("could not configure I2C:", err.Error())
		return
	}

	sd = SegmentDisplay{i2c, address, 15, 0, false}
	sd.Configure()
	return
}

// Controls the '8-Digital LED Segment Display Module V1.0' by DFRobot.
type SegmentDisplay struct {
	i2c        *machine.I2C
	address    uint16 // Address of the LED display module. Can be changed by soldering A0 and A1 at back of display.
	brightness int    // <0: screen off. 0-15: increasing brightness (15=brightest).
	blink      int    // 0: continuously on, 1-3: blink increasingly fast (1: 1s on & 1s off, 2: 0.5s, 3: 0.25s)
	flashing   bool   // TODO: make this a flashing interval in seconds
}

// Brightness must be integer in range [0, 15].
// -1 indicates the display should be off.
func (sd *SegmentDisplay) SetBrightness(brightness int) {
	sd.brightness = util.Clamp(brightness, -1, 15)
	sd.Configure()
}

func (sd *SegmentDisplay) GetBrightness() int {
	if sd.brightness < 0 { // <0 are special values
		return sd.brightness // -1: off, should remain off
	}
	if sd.flashing { // Flash to min/max brightness depending on standard brightness
		if sd.brightness < 8 {
			return 15
		} else {
			return 0
		}
	}
	return sd.brightness
}

// Blink must be integer in range [0, 3].
func (sd *SegmentDisplay) SetBlink(blink int) {
	sd.blink = util.Clamp(blink, 0, 3)
	sd.Configure()
}
func (sd *SegmentDisplay) GetBlink() int {
	return sd.blink
}

func (sd *SegmentDisplay) SendData(data []byte) {
	if err := sd.i2c.Tx(sd.address, data, nil); err != nil {
		println("I2C Tx failed at address", sd.address, ":", err.Error())
	}
}

func (sd *SegmentDisplay) Configure() {
	// System setup (oscillator on)
	sd.SendData([]byte{0x21})
	// Set blink (81/89: no blink, 83: fast blink, 85: blink, 87: slow blink, other 8X-values: display off)
	if sd.brightness >= 0 {
		sd.SendData([]byte{0x89 - byte(2*sd.blink)})
	} else {
		sd.SendData([]byte{0x80})
	}
	// Set brightness (E0 - EF: increasing brightness)
	sd.SendData([]byte{0xE0 + byte(sd.brightness)})
}

func (sd *SegmentDisplay) DisplayMessage(message string, offset int) {
	// Map characters to the corresponding data, assuming simple ASCII-to-segment mapping
	var data []byte
	message = strings.ToUpper(message)
	for pos, char := range message {
		if char == '.' {
			if pos > 0 {
				if message[pos-1] != '.' {
					continue
				}
			}
		}
		value := CharMap[char] // Default 0, so blank if unknown
		if pos < len(message)-1 {
			if message[pos+1] == '.' && char != '.' && char != '!' {
				value |= 0b10000000 // Decimal point (add to characters as needed)
			}
		}
		data = append(data, value)
		data = append(data, 0) // No clue why this is necessary
	}
	if len(data) < 16 {
		data = append(data[:], make([]byte, 16)[:]...)[:16]
	}
	dataOffset := (2 * offset) % len(data)
	data = append(data[dataOffset:], data[:dataOffset]...)[:16] // 16 instead of 8 because of those zeros in the for loop
	sd.SendData(append([]byte{0x00}, data...))                  // 0x00 is the starting register address
}

func (sd *SegmentDisplay) Flash() {
	sd.flashing = !sd.flashing
	sd.Configure()
}

func (sd *SegmentDisplay) SetFlash(state bool) {
	sd.flashing = state
	sd.Configure()
}

// Segment order: dot, center, top left, bottom left, bottom, bottom right, top right, top
// Does not support B, K, M, Q, R, V, W, X
var CharMap = map[rune]byte{
	'A':  0b01110111,
	'C':  0b00111001,
	'D':  0b01011110,
	'E':  0b01111001,
	'F':  0b01110001,
	'G':  0b00111101,
	'H':  0b01110110,
	'I':  0b00110000,
	'J':  0b00001110,
	'L':  0b00111000,
	'N':  0b00110111,
	'O':  0b00111111,
	'P':  0b01110011,
	'S':  0b01101101,
	'T':  0b01111000,
	'U':  0b00111110,
	'Y':  0b01101110,
	'Z':  0b01011011,
	'0':  0b00111111,
	'1':  0b00000110,
	'2':  0b01011011,
	'3':  0b01001111,
	'4':  0b01100110,
	'5':  0b01101101,
	'6':  0b01111101,
	'7':  0b00000111,
	'8':  0b01111111,
	'9':  0b01101111,
	' ':  0b00000000,
	'-':  0b01000000,
	':':  0b01001000,
	')':  0b01001100,
	'\'': 0b00100000,
	'"':  0b00100010,
	'.':  0b10000000,
	'!':  0b10000010}
