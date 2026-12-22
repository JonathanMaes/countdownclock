package main

import "CountdownClock/equipment"

func main() {
	sd := equipment.NewSegmentDisplayDefault()
	sd.DisplayMessage("Test...", 3)
}
