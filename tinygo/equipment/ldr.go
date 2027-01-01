package equipment

import (
	"machine"
	"time"
)

func NewLDRDefault() LDR {
	return NewLDR(machine.ADC1)
}

func NewLDR(adcPin machine.Pin) LDR {
	machine.InitADC()
	adc := machine.ADC{Pin: adcPin}
	adc.Configure(machine.ADCConfig{})
	return LDR{adc}
}

type LDR struct {
	adc machine.ADC
}

// Measures an inverse light level metric over the next 'dt' seconds.
// Typical values: dark room >5000, lit room ~2000, no LDR connected ~15000.
func (ldr *LDR) Measure() uint16 {
	return ldr.adc.Get()
}

func (ldr *LDR) MeasureAvg(n, interval_µs uint32) uint16 {
	var val uint32
	ticker := time.NewTicker(time.Duration(interval_µs) * time.Microsecond)
	defer ticker.Stop()

	for range n {
		<-ticker.C // Wait for the next tick
		val += uint32(ldr.Measure())
	}

	return uint16(val / n)

}
