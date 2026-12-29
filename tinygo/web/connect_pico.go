//go:build pico_w

package web

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/soypat/cyw43439"
	"github.com/soypat/cyw43439/examples/cywnet"
	"github.com/soypat/lneto/ipv4"
)

const (
	wifiHostname          = "countdown-clock"
	dhcpTimeout           = 6 * time.Second
	dhcpRetries           = 3
	internetCheckHostname = "connectivitycheck.gstatic.com"
	internetCheckTimeout  = 5 * time.Second
	socketTypeStream      = 1
)

var connectedStack *cywnet.Stack
var connectedStackStop chan struct{}
var connectedStackDone chan struct{}
var networkStateMu sync.Mutex
var networkConnectMu sync.Mutex

func currentNetworkStack() *cywnet.Stack {
	networkStateMu.Lock()
	defer networkStateMu.Unlock()
	return connectedStack
}

func stopConnectedNetwork() {
	networkStateMu.Lock()
	stop, done := connectedStackStop, connectedStackDone
	connectedStack = nil
	connectedStackStop = nil
	connectedStackDone = nil
	networkStateMu.Unlock()
	if stop != nil {
		close(stop)
		<-done
	}
}

// Connect joins the first configured Wi-Fi network and obtains an IPv4 address
// using DHCP. Calling it again stops the old packet-poll loop and reconnects.
// The CYW43439 driver does not currently provide network scanning.
func Connect() (string, error) {
	if len(Credentials) == 0 {
		return "", errors.New("no Wi-Fi credentials configured, see README")
	}
	networkConnectMu.Lock()
	defer networkConnectMu.Unlock()
	stopConnectedNetwork()

	credential := Credentials[0]
	stack, err := cywnet.NewConfiguredPicoWithStack(
		credential.ssid,
		credential.password,
		cyw43439.DefaultWifiConfig(),
		cywnet.StackConfig{
			Hostname:          wifiHostname,
			MaxActiveTCPPorts: 1,
			MaxActiveUDPPorts: 2,
		},
	)
	if err != nil {
		return "", fmt.Errorf("connect to Wi-Fi network %q: %w", credential.ssid, err)
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	go runNetworkStack(stack, stop, done)
	connected := false
	defer func() {
		if !connected {
			close(stop)
			<-done
		}
	}()

	ipStack := stack.StackAsync()
	retryingStack := ipStack.StackRetrying(cywnet.DefaultStackBackoff)
	results, err := retryingStack.DoDHCPv4([4]byte{}, dhcpTimeout, dhcpRetries)
	if err != nil {
		return "", fmt.Errorf("obtain an IPv4 address: %w", err)
	}
	if err := ipStack.AssimilateDHCPResults(results); err != nil {
		return "", fmt.Errorf("configure the DHCP-assigned network settings: %w", err)
	}

	gatewayHardwareAddress, err := retryingStack.DoResolveHardwareAddress6(results.Router, 500*time.Millisecond, 4)
	if err != nil {
		return "", fmt.Errorf("resolve the network gateway: %w", err)
	}
	ipStack.SetGatewayHardwareAddr(gatewayHardwareAddress)
	networkStateMu.Lock()
	connectedStack = stack
	connectedStackStop = stop
	connectedStackDone = done
	networkStateMu.Unlock()
	connected = true

	return ipv4.String(results.AssignedAddr4), nil
}

// CheckInternet sends an HTTP request over the active Pico W network stack.
func CheckInternet() bool {
	conn, response, err := openResponse(
		currentNetworkStack(),
		"http",
		internetCheckHostname,
		80,
		"/generate_204",
		internetCheckTimeout,
	)
	if err != nil {
		return false
	}
	defer conn.Close()
	defer response.Body.Close()
	return response.StatusCode == http.StatusNoContent
}

func runNetworkStack(stack *cywnet.Stack, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	for {
		select {
		case <-stop:
			return
		default:
		}

		sent, received, err := stack.RecvAndSend()
		if err != nil {
			println("Wi-Fi network stack error:", err.Error())
		}
		if sent == 0 && received == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
}
