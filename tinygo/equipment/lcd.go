package equipment

// Adapted from pico-LCD-1.8.py provided by WaveShare in https://www.waveshare.com/wiki/Pico-LCD-1.8#Examples

import (
	"CountdownClock/util"
	"machine"
	"math"
)

const (
	LCDWhite uint16 = 0xFFFF
	LCDBlack uint16 = 0x0000
	LCDRed   uint16 = 0x00F8
	LCDGreen uint16 = 0xE007
	LCDBlue  uint16 = 0x1F00
)

// BacklightPWM is the PWM peripheral used to control the LCD backlight.
type BacklightPWM interface {
	Configure(machine.PWMConfig) error
	Channel(machine.Pin) (uint8, error)
	Top() uint32
	Set(channel uint8, value uint32)
}

// NewLCDDefault uses GP13/PWM6B for backlight, GP9 for CS, GP12 for reset,
// GP8 for DC, GP11 for MOSI, and GP10 for SCK.
func NewLCDDefault() (LCD_1inch8, error) {
	return NewLCD(
		machine.PWM6,
		machine.GP13,
		machine.GP9,
		machine.GP12,
		machine.GP8,
		machine.GP11,
		machine.GP10,
	)
}

func NewLCD(pwm BacklightPWM, BLpin, CSpin, RSTpin, DCpin, MOSIpin, SCKpin machine.Pin) (LCD_1inch8, error) {
	// Backlight
	if err := pwm.Configure(machine.PWMConfig{Period: 1_000_000}); err != nil { // Period 1ms
		return LCD_1inch8{}, err
	}
	ch, err := pwm.Channel(BLpin)
	if err != nil {
		return LCD_1inch8{}, err
	}

	// Clock signal, reset and data/command pins
	CSpin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	RSTpin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	DCpin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	CSpin.High()
	RSTpin.High()
	DCpin.High()

	// SPI
	spi := machine.SPI1
	freq := uint32(10_000_000)
	if err := spi.Configure(machine.SPIConfig{
		Frequency: freq,
		Mode:      machine.Mode0,
		SCK:       SCKpin,
		SDO:       MOSIpin,
		SDI:       machine.NoPin,
	}); err != nil {
		return LCD_1inch8{}, err
	}

	// Create the LCD struct with all those pins
	w, h := 160, 128
	lcd := LCD_1inch8{
		Width:     w,
		Height:    h,
		freq:      int(freq),
		blPWM:     pwm,
		blChannel: ch,
		spi:       spi,
		csPin:     CSpin,
		rstPin:    RSTpin,
		dcPin:     DCpin,
		buffer:    make([]byte, w*h*2),
	}
	lcd.SetBrightness(1)
	if err := lcd.InitDisplay(); err != nil {
		return LCD_1inch8{}, err
	}
	return lcd, nil
}

type LCD_1inch8 struct {
	Width      int // 160
	Height     int // 128
	brightness float64
	freq       int
	blPWM      BacklightPWM
	blChannel  uint8
	spi        *machine.SPI
	csPin      machine.Pin
	rstPin     machine.Pin
	dcPin      machine.Pin
	buffer     []byte
}

// Sets the brightness of the LCD display.
// Accepts a floating-point value in range [0, 1].
func (lcd *LCD_1inch8) SetBrightness(value float64) {
	value = util.Clamp(value, 0, 1)
	lcd.brightness = value
	duty := uint32(math.Pow(value, 2.2) * float64(lcd.blPWM.Top()))
	lcd.blPWM.Set(lcd.blChannel, duty)
}

// Value between 0 and 1.
func (lcd *LCD_1inch8) GetBrightness() float64 {
	return lcd.brightness
}

func (lcd *LCD_1inch8) WriteCMD(cmd byte) error {
	lcd.csPin.High()
	lcd.dcPin.Low()
	lcd.csPin.Low()
	err := lcd.spi.Tx([]byte{cmd}, nil)
	lcd.csPin.High()
	return err
}

func (lcd *LCD_1inch8) WriteData(buf []byte) error {
	lcd.csPin.High()
	lcd.dcPin.High()
	lcd.csPin.Low()
	err := lcd.spi.Tx(buf, nil)
	lcd.csPin.High()
	return err
}

func (lcd *LCD_1inch8) writeCommandData(cmd byte, data []byte) error {
	if err := lcd.WriteCMD(cmd); err != nil {
		return err
	}
	return lcd.WriteData(data)
}

func (lcd *LCD_1inch8) InitDisplay() error {
	lcd.rstPin.High()
	lcd.rstPin.Low()
	lcd.rstPin.High()

	if err := lcd.writeCommandData(0x36, []byte{0x70}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0x3A, []byte{0x05}); err != nil {
		return err
	}

	// ST7735R Frame Rate
	if err := lcd.writeCommandData(0xB1, []byte{0x01, 0x2C, 0x2D}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xB2, []byte{0x01, 0x2C, 0x2D}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xB3, []byte{0x01, 0x2C, 0x2D}); err != nil {
		return err
	}
	if err := lcd.WriteData([]byte{0x01, 0x2C, 0x2D}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xB4, []byte{0x07}); err != nil { // Column inversion
		return err
	}

	// ST7735R Power Sequence
	if err := lcd.writeCommandData(0xC0, []byte{0xA2, 0x02, 0x84}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xC1, []byte{0xC5}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xC2, []byte{0x0A, 0x00}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xC3, []byte{0x8A, 0x2A}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xC4, []byte{0x8A, 0xEE}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xC5, []byte{0x0E}); err != nil { // VCOM
		return err
	}

	// ST7735R Gamma Sequence
	if err := lcd.writeCommandData(0xE0, []byte{0x0F, 0x1A, 0x0F, 0x18, 0x2F, 0x28, 0x20, 0x22, 0x1F, 0x1B, 0x23, 0x37, 0x00, 0x07, 0x02, 0x10}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xE1, []byte{0x0F, 0x1B, 0x0F, 0x17, 0x33, 0x2C, 0x29, 0x2E, 0x30, 0x30, 0x39, 0x3F, 0x00, 0x07, 0x03, 0x10}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0xF0, []byte{0x01}); err != nil { // Enable test command
		return err
	}
	if err := lcd.writeCommandData(0xF6, []byte{0x00}); err != nil { // Disable RAM power save mode
		return err
	}

	// Sleep out
	if err := lcd.WriteCMD(0x11); err != nil {
		return err
	}

	// Turn on the LCD display
	return lcd.WriteCMD(0x29)
}

func (lcd *LCD_1inch8) Show() error {
	if err := lcd.writeCommandData(0x2A, []byte{0x00, 0x01, 0x00, 0xA0}); err != nil {
		return err
	}
	if err := lcd.writeCommandData(0x2B, []byte{0x00, 0x02, 0x00, 0x81}); err != nil {
		return err
	}
	if err := lcd.WriteCMD(0x2C); err != nil {
		return err
	}
	return lcd.WriteData(lcd.buffer)
}
