// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

package tor

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	socksPattern     = regexp.MustCompile(`Opened Socks listener connection \(ready\) on (127\.0\.0\.1:\d+)`)
	bootstrapPattern = regexp.MustCompile(`Bootstrapped (\d+)%`)
)

// process is one run of tor. Its log is read for two facts and then dropped:
// it can name bridges.
type process struct {
	cmd   *exec.Cmd
	torrc string
	ready chan struct{} // closed once bootstrapped
	done  chan struct{} // closed once tor has exited and been reaped
	timer *time.Timer

	mu      sync.Mutex
	pending []byte
	socks   string
	percent int
	isReady bool
}

func (p *process) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pending = append(p.pending, b...)
	for {
		i := bytes.IndexByte(p.pending, '\n')
		if i < 0 {
			break
		}
		p.line(string(p.pending[:i]))
		p.pending = p.pending[i+1:]
	}
	if len(p.pending) > 64*1024 {
		p.pending = nil
	}
	return len(b), nil
}

func (p *process) line(s string) {
	if m := socksPattern.FindStringSubmatch(s); m != nil {
		p.socks = m[1]
	}
	if m := bootstrapPattern.FindStringSubmatch(s); m != nil {
		p.percent, _ = strconv.Atoi(m[1])
	}
	if p.percent == 100 && p.socks != "" && !p.isReady {
		p.isReady = true
		p.timer.Stop()
		close(p.ready)
	}
}

func (p *process) socksAddr() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.socks
}

func (p *process) failure() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return fmt.Errorf("%w (bootstrap reached %d%%)", ErrBootstrap, p.percent)
}

// beforeHandOver lets a test act as the account that owns the directory.
var beforeHandOver = func(string) {}

// writeNew replaces path without following anything planted there: the
// directory may belong to a less privileged account than the writer.
func writeNew(path, content string, uid, gid uint32) error {
	_ = os.Remove(path)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.WriteString(content)
	beforeHandOver(path)
	return errors.Join(werr, handOver(f, uid, gid), f.Close())
}

func startProcess(cfg Config, bridges []bridge, torPath, transport string, proxy *loopback) (*process, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, errors.New("cannot make the data directory")
	}
	if fi, err := os.Lstat(cfg.DataDir); err != nil || !fi.IsDir() {
		return nil, errors.New("the data directory is not a directory")
	}
	if err := protectDir(cfg.DataDir, cfg.UID, cfg.GID); err != nil {
		return nil, errors.New("cannot protect the data directory, or it belongs to another account")
	}

	var rc strings.Builder
	set := func(key, value string) { fmt.Fprintf(&rc, "%s %s\n", key, value) }
	set("DataDirectory", cfg.DataDir)
	set("SocksPort", "127.0.0.1:auto")
	set("ControlPort", "0")
	set("ClientOnly", "1")
	set("AvoidDiskWrites", "1")
	set("SafeLogging", "1")
	set("Log", "notice stdout")
	set("Socks5Proxy", proxy.addr)
	set("Socks5ProxyUsername", proxy.user)
	set("Socks5ProxyPassword", proxy.pass)
	set("__OwningControllerProcess", strconv.Itoa(os.Getpid()))
	set("UseBridges", "1")
	for _, b := range bridges {
		set("Bridge", b.line)
	}
	dir := cfg.DataDir
	if transport != "" {
		// ClientTransportPlugin splits on spaces and cannot quote, and
		// "Program Files" has one: name the program relative to the
		// directory tor starts in.
		dir = filepath.Dir(transport)
		var names []string
		seen := map[string]bool{}
		for _, b := range bridges {
			if b.transport != "" && !seen[b.transport] {
				seen[b.transport] = true
				names = append(names, b.transport)
			}
		}
		name := filepath.Base(transport)
		if strings.ContainsAny(name, " \t") {
			return nil, errors.New("the transport program's file name has a space")
		}
		set("ClientTransportPlugin", strings.Join(names, ",")+" exec ."+string(filepath.Separator)+name)
	}

	torrc := filepath.Join(cfg.DataDir, "torrc")
	defaults := filepath.Join(cfg.DataDir, "torrc-defaults")
	if err := errors.Join(writeNew(torrc, rc.String(), cfg.UID, cfg.GID), writeNew(defaults, "", cfg.UID, cfg.GID)); err != nil {
		return nil, errors.New("cannot write the tor configuration")
	}

	p := &process{torrc: torrc, ready: make(chan struct{}), done: make(chan struct{})}
	// Both files are named, so no system-wide torrc is read.
	p.cmd = exec.Command(torPath, "-f", torrc, "--defaults-torrc", defaults)
	p.cmd.Dir, p.cmd.Env = dir, environment(cfg.DataDir)
	p.cmd.Stdout, p.cmd.Stderr = p, p
	p.cmd.WaitDelay = 3 * time.Second
	isolate(p.cmd, cfg.UID, cfg.GID)
	// Held until the timer exists: the first log line may arrive at once.
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.cmd.Start(); err != nil {
		_ = os.Remove(torrc)
		return nil, errors.New("the program did not run")
	}
	p.timer = time.AfterFunc(cfg.BootstrapTimeout, func() { signalGroup(p.cmd, false) })
	go func() {
		_ = p.cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// stop ends tor and its transport and waits until tor is reaped.
func (p *process) stop() {
	p.timer.Stop()
	select {
	case <-p.done:
	default:
		signalGroup(p.cmd, true)
		select {
		case <-p.done:
		case <-time.After(3 * time.Second):
		}
	}
	// Whatever is left of the group, tor's transport included.
	signalGroup(p.cmd, false)
	<-p.done
	_ = os.Remove(p.torrc)
}
