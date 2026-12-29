//go:build pico_w

package web

import (
	"errors"
	"fmt"
	"net/netip"
	"runtime"
	"time"

	"github.com/soypat/cyw43439/examples/cywnet"
)

const (
	ntpTimeout = 5 * time.Second
	ntpRetries = 3
)

var ntpServerIPs = []string{
	"216.239.35.0",  // Google
	"162.159.200.1", // Cloudflare
	"129.6.15.28",   // NIST
}

// SyncTime updates the device's wall clock using Cloudflare's public NTP server.
// Connect must have succeeded first.
func SyncTime() error {
	stack := currentNetworkStack()
	if stack == nil {
		return errors.New("Wi-Fi is not connected")
	}

	for i, ntpServerIP := range ntpServerIPs {
		offset, err := stack.StackAsync().
			StackRetrying(cywnet.DefaultStackBackoff).
			DoNTP(netip.MustParseAddr(ntpServerIP), ntpTimeout, ntpRetries)
		if err == nil {
			runtime.AdjustTimeOffset(offset.Nanoseconds())
			println("Adjusted time based on", ntpServerIP)
			break
		}
		if err != nil && i == len(ntpServerIPs)-1 {
			return fmt.Errorf("synchronize time from NTP: %w", err)
		}
	}

	return nil
}
