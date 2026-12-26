package util

import "runtime"

func GC() {
	runtime.GC()
}

// PrintMemStats reports allocator usage, available heap blocks, and allocation
// activity. These values describe the TinyGo heap, not total Pico W SRAM use.
func PrintMemStats(label string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Use built-in println() instead of fmt.Printf to avoid ~35 KB of flash overhead
	// and extra heap allocations while measuring memory.
	print("[MEM] ", label,
		" | Heap: ", m.HeapAlloc, "/", m.HeapSys, " B (", m.HeapObjects, " obj.)",
		" | GC: ", m.GCSys, " B (", m.NumGC, "x)", "\n")
}
