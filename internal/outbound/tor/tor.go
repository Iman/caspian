// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh
//
// Package tor reaches the Tor network through bridges, using the tor program
// the user installed. Caspian ships no tor and downloads none.
//
// tor and its pluggable transport open their own sockets, so they are told to
// make every connection through a SOCKS5 proxy on loopback that this package
// serves on top of the caller's DialFunc (tor's Socks5Proxy option, which tor
// passes to transports as TOR_PT_PROXY, and tor stops a transport that does not
// accept it). Only bridges are used.
package tor

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

// DialFunc is the only way this package may open a socket towards the internet.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Errors the panel turns into notes. None carries a bridge line or an address.
var (
	ErrNoUDP                 = errors.New("tor: Tor carries TCP only")
	ErrTorNotInstalled       = errors.New("tor: tor is not installed")
	ErrTransportNotInstalled = errors.New("tor: the pluggable transport program these bridges need (lyrebird or obfs4proxy) is not installed")
	ErrUntrustedProgram      = errors.New("tor: the program can be changed by other users, so it was not run")
	ErrBootstrap             = errors.New("tor: could not connect to the Tor network through the bridges")

	errStream  = errors.New("tor: Tor could not open the connection")
	errClosed  = errors.New("tor: client is closed")
	errStart   = errors.New("tor: could not start tor")
	errNetwork = errors.New("tor: unsupported network")
	errNoDial  = errors.New("tor: no dial function")
)

// defaultBootstrapTimeout is generous: a first start through a bridge downloads
// the whole directory.
const defaultBootstrapTimeout = 3 * time.Minute

// Config describes one Tor connection.
type Config struct {
	// Bridges are bridge lines, with or without the leading "Bridge".
	// Supported: plain, obfs4, meek_lite and webtunnel.
	Bridges []string
	// DataDir is a directory of tor's own, kept between starts.
	DataDir string
	// TorPath and TransportPath are for the operator's own setting and for
	// tests only. Never fill them from a pasted or imported config: the
	// service runs the program. Empty means the fixed install locations.
	TorPath       string
	TransportPath string
	// UID and GID, when not zero, are the account tor runs as (Linux and
	// macOS, from a root service). Zero keeps the service's own account,
	// except that on macOS a program a user installed runs as that user.
	// Every directory above DataDir must let that account through.
	UID, GID uint32
	// BootstrapTimeout is how long one start may take; zero means 3 minutes.
	BootstrapTimeout time.Duration
}

// Validate reports the first bad field without echoing its value. It does not
// look at the file system; New and Detect do.
func (c Config) Validate() error {
	_, err := c.bridges()
	if err != nil {
		return err
	}
	bad := func(what string) error { return errors.New("tor: " + what) }
	switch {
	case !filepath.IsAbs(c.DataDir) || strings.ContainsAny(c.DataDir, "#\"\r\n\x00") || strings.HasSuffix(c.DataDir, `\`):
		return bad("data directory must be an absolute path without quotes or #")
	case c.TorPath != "" && !filepath.IsAbs(c.TorPath), c.TransportPath != "" && !filepath.IsAbs(c.TransportPath):
		return bad("a program path must be absolute")
	case runtime.GOOS == "windows" && (c.UID != 0 || c.GID != 0):
		return bad("running tor as another account is not supported on Windows")
	case (c.UID == 0) != (c.GID == 0):
		return bad("user and group go together")
	case c.BootstrapTimeout < 0:
		return bad("bootstrap timeout is negative")
	}
	return nil
}

// Client is one tor process and its loopback proxy, both started on first use.
type Client struct {
	cfg     Config
	bridge  []bridge
	dial    DialFunc
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	proxy   *loopback
	running *process
}

// New checks the config and the installed programs; nothing is started yet. A
// missing tor fails here, at once: there is no other way out of this client.
func New(cfg Config, dial DialFunc) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errNoDial
	}
	bridges, _ := cfg.bridges()
	if _, err := cfg.programs(bridges); err != nil {
		return nil, err
	}
	if cfg.BootstrapTimeout == 0 {
		cfg.BootstrapTimeout = defaultBootstrapTimeout
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{cfg: cfg, bridge: bridges, dial: dial, ctx: ctx, cancel: cancel}, nil
}

// DialContext opens a TCP connection to address through Tor. The first call
// starts tor and waits for it to bootstrap; tor keeps going if ctx ends first.
// The address is resolved at the exit relay.
func (c *Client) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	case "udp", "udp4", "udp6":
		return nil, ErrNoUDP
	default:
		return nil, errNetwork
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(c.ctx, cancel)()

	p, err := c.start()
	if err != nil {
		return nil, err
	}
	select {
	case <-p.ready:
	case <-p.done:
		return nil, p.failure()
	case <-ctx.Done():
		if c.ctx.Err() != nil {
			return nil, errClosed
		}
		return nil, p.failure()
	}
	// The one direct dial in this package goes to tor on loopback.
	d, err := proxy.SOCKS5("tcp", p.socksAddr(), nil, proxy.Direct)
	if err != nil {
		return nil, errStream
	}
	conn, err := d.(proxy.ContextDialer).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, errStream
	}
	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}

// start returns the running tor, starting one if there is none.
func (c *Client) start() (*process, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx.Err() != nil {
		return nil, errClosed
	}
	if p := c.running; p != nil {
		select {
		case <-p.done:
			p.stop()
			c.running = nil
		default:
			return p, nil
		}
	}
	// Checked again on every start: what was safe at New may not be now.
	run, err := c.cfg.programs(c.bridge)
	if err != nil {
		return nil, err
	}
	if c.proxy == nil {
		if c.proxy, err = newLoopback(c.dial, c.cfg.Endpoints()); err != nil {
			return nil, errStart
		}
	}
	cfg := c.cfg
	cfg.UID, cfg.GID = run.uid, run.gid
	p, err := startProcess(cfg, c.bridge, run.tor, run.transport, c.proxy)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errStart, err)
	}
	c.running = p
	return p, nil
}

// ListenPacket always fails with ErrNoUDP.
func (c *Client) ListenPacket(context.Context) (net.PacketConn, error) { return nil, ErrNoUDP }

// Close stops tor, its transport and the loopback proxy.
func (c *Client) Close() error {
	c.cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running != nil {
		c.running.stop()
		c.running = nil
	}
	if c.proxy != nil {
		_ = c.proxy.close()
		c.proxy = nil
	}
	return nil
}
