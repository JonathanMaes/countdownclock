//go:build pico_w

package web

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"syscall"
	"time"

	"machine"

	"github.com/hybridgroup/tls13"
	"github.com/soypat/cyw43439/examples/cywnet"
	"github.com/soypat/lcrypto"
	"github.com/soypat/lneto"
	"github.com/soypat/lneto/dns"
	"github.com/soypat/lneto/x/xnet"
)

// StreamJSON makes an HTTP GET request over the connected Pico W network and
// passes the response decoder to handle. The callback can process JSON tokens
// or decode one item at a time without buffering the entire response.
// Calling Connect again stops the previous stack and reconnects.
func StreamJSON(host string, port int, path string, timeout time.Duration, handle JSONTokenHandler) error {
	return streamJSON("http", host, port, path, timeout, handle)
}

// StreamHTTPSJSON makes a TLS 1.3 HTTP GET request and streams its JSON body.
// Certificate verification and cryptographic randomness are intentionally
// disabled for this public-data-only example.
func StreamHTTPSJSON(host string, port int, path string, timeout time.Duration, handle JSONTokenHandler) error {
	return streamJSON("https", host, port, path, timeout, handle)
}

func streamJSON(scheme, host string, port int, path string, timeout time.Duration, handle JSONTokenHandler) error {
	if handle == nil {
		return errors.New("JSON response handler is nil")
	}
	stack := currentNetworkStack()
	conn, response, err := openResponse(stack, scheme, host, port, path, timeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer response.Body.Close()

	return decodeJSONResponse(response, handle)
}

func openResponse(stack *cywnet.Stack, scheme, host string, port int, path string, timeout time.Duration) (io.ReadWriteCloser, *http.Response, error) {
	if stack == nil {
		return nil, nil, errors.New("Wi-Fi is not connected")
	}
	if scheme != "http" && scheme != "https" {
		return nil, nil, fmt.Errorf("unsupported HTTP scheme %q", scheme)
	}
	if host == "" {
		return nil, nil, errors.New("HTTP host is empty")
	}
	if port < 1 || port > 65535 {
		return nil, nil, fmt.Errorf("invalid HTTP port %d", port)
	}
	if path == "" || path[0] != '/' {
		return nil, nil, errors.New("HTTP path must start with '/'")
	}
	if timeout <= 0 {
		return nil, nil, errors.New("HTTP timeout must be positive")
	}

	var name dns.Name
	if err := name.Parse(host); err != nil {
		return nil, nil, fmt.Errorf("invalid DNS hostname %q: %w", host, err)
	}

	ipStack := stack.StackAsync()
	var addresses [8]netip.Addr
	count, err := ipStack.StackRetrying(cywnet.DefaultStackBackoff).DoLookupIP(
		addresses[:],
		name,
		timeout,
		2,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve HTTP host %q: %w", host, err)
	}
	if count == 0 {
		return nil, nil, fmt.Errorf("resolve HTTP host %q: no addresses returned", host)
	}
	if !addresses[0].Is4() {
		return nil, nil, fmt.Errorf("resolve HTTP host %q: no IPv4 address returned", host)
	}

	socketStack := ipStack.StackGo(cywnet.DefaultStackBackoff, xnet.StackGoConfig{
		ListenerPoolConfig: xnet.TCPPoolConfig{
			QueueSize:  1,
			TxBufSize:  512,
			RxBufSize:  1024,
			NewBackoff: func() lneto.BackoffStrategy { return cywnet.DefaultStackBackoff },
		},
		TCPDialTimeout: timeout,
		TCPDialRetries: 1,
	})
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	rawConn, err := socketStack.Socket(
		ctx,
		"tcp4",
		syscall.AF_INET,
		socketTypeStream,
		nil,
		&net.TCPAddr{IP: addresses[0].AsSlice(), Port: port},
	)
	cancel()
	if err != nil {
		return nil, nil, fmt.Errorf("connect to HTTP host %q: %w", host, err)
	}
	conn, ok := rawConn.(net.Conn)
	if !ok {
		return nil, nil, errors.New("TCP connection does not implement net.Conn")
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("set HTTP connection deadline: %w", err)
	}

	var rw io.ReadWriteCloser = conn
	if scheme == "https" {
		secureConn, err := newTLS13Conn(conn, host)
		if err != nil {
			conn.Close()
			return nil, nil, fmt.Errorf("TLS handshake with %q: %w", host, err)
		}
		rw = secureConn
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		rw.Close()
		return nil, nil, fmt.Errorf("set HTTP request deadline: %w", err)
	}

	target := scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port)) + path
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		rw.Close()
		return nil, nil, fmt.Errorf("create HTTP request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Close = true
	if err := request.Write(rw); err != nil {
		rw.Close()
		return nil, nil, fmt.Errorf("write HTTP request: %w", err)
	}
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		rw.Close()
		return nil, nil, fmt.Errorf("set HTTP response deadline: %w", err)
	}

	response, err := http.ReadResponse(bufio.NewReaderSize(rw, 256), request)
	if err != nil {
		rw.Close()
		return nil, nil, fmt.Errorf("read HTTP response: %w", err)
	}
	return rw, response, nil
}

func newTLS13Conn(conn net.Conn, host string) (*tls13.Conn, error) {
	var client tls13.Conn
	if err := client.Configure(tls13.Config{
		Rand:         picoRandomReader{},
		ServerName:   host,
		Verifier:     acceptAnyTLSCertificate{},
		Suites:       []tls13.Suite{tls13.AES128GCMSHA256()},
		KeyExchanges: []tls13.KeyExchange{tls13.X25519()},
		MaxRecord:    1 << 14,
	}); err != nil {
		return nil, fmt.Errorf("configure TLS: %w", err)
	}
	if err := client.Open(conn); err != nil {
		return nil, fmt.Errorf("open TLS connection: %w", err)
	}
	if err := client.Handshake(); err != nil {
		return nil, err
	}
	return &client, nil
}

type acceptAnyTLSCertificate struct{}

func (acceptAnyTLSCertificate) VerifyPeer(lcrypto.CertChain, uint16, bool, []byte, []byte, []byte) error {
	return nil
}

type picoRandomReader struct{}

func (picoRandomReader) Read(buffer []byte) (int, error) {
	for offset := 0; offset < len(buffer); {
		random, err := machine.GetRNG()
		if err != nil {
			return offset, err
		}
		for range 4 {
			if offset == len(buffer) {
				break
			}
			buffer[offset] = byte(random)
			random >>= 8
			offset++
		}
	}
	return len(buffer), nil
}
