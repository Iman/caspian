// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package juicitytest is a small server for the juicity wire format, for tests.
// juicity's own server is what TestAgainstJuicityServer uses.
package juicitytest

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/apernet/quic-go"
)

// Options is one server and its one user.
type Options struct {
	Cert     tls.Certificate
	UUID     []byte
	Password string
	// Redirect, when set, names where a destination is really dialled.
	Redirect func(network, target string) string
}

func (o Options) to(network, target string) string {
	if o.Redirect == nil {
		return target
	}
	return o.Redirect(network, target)
}

// Server is a running stand-in on a loopback port.
type Server struct {
	Port  int
	Stop  func()
	Conns func() int // QUIC connections accepted
}

// Start starts a server.
func Start(o Options) (Server, error) {
	sock, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return Server{}, err
	}
	tr := &quic.Transport{Conn: sock}
	ln, err := tr.Listen(&tls.Config{Certificates: []tls.Certificate{o.Cert}, NextProtos: []string{"h3"}, MinVersion: tls.VersionTLS13},
		&quic.Config{MaxIncomingStreams: 100, MaxIncomingUniStreams: 100})
	if err != nil {
		_ = sock.Close()
		return Server{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	var count atomic.Int32
	var once sync.Once
	stop := func() {
		once.Do(func() {
			cancel()
			_ = ln.Close()
			_ = tr.Close()
			_ = sock.Close()
		})
	}
	go func() {
		for {
			conn, err := ln.Accept(ctx)
			if err != nil {
				return
			}
			count.Add(1)
			go serveConn(ctx, conn, o)
		}
	}()
	return Server{Port: sock.LocalAddr().(*net.UDPAddr).Port, Stop: stop, Conns: func() int { return int(count.Load()) }}, nil
}

func serveConn(ctx context.Context, conn *quic.Conn, o Options) {
	uni, err := conn.AcceptUniStream(ctx)
	if err != nil {
		return
	}
	auth := make([]byte, 2+16+32)
	if _, err := io.ReadFull(uni, auth); err != nil {
		return
	}
	state := conn.ConnectionState().TLS
	token, err := state.ExportKeyingMaterial(string(o.UUID), []byte(o.Password), 32)
	if err != nil || auth[0] != 0 || auth[1] != 0 || !bytes.Equal(auth[2:18], o.UUID) || !bytes.Equal(auth[18:], token) {
		_ = conn.CloseWithError(0xfffffff1, "")
		return
	}
	for {
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return
		}
		go serveStream(s, o)
	}
}

func readAddr(r io.Reader) (string, error) {
	var t [1]byte
	if _, err := io.ReadFull(r, t[:]); err != nil {
		return "", err
	}
	var host []byte
	switch t[0] {
	case 1:
		host = make([]byte, 4)
	case 4:
		host = make([]byte, 16)
	case 3:
		if _, err := io.ReadFull(r, t[:]); err != nil {
			return "", err
		}
		host = make([]byte, t[0])
	default:
		return "", io.ErrUnexpectedEOF
	}
	if _, err := io.ReadFull(r, host); err != nil {
		return "", err
	}
	var port [2]byte
	if _, err := io.ReadFull(r, port[:]); err != nil {
		return "", err
	}
	name := string(host)
	if len(host) == 4 && t[0] == 1 || len(host) == 16 && t[0] == 4 {
		name = net.IP(host).String()
	}
	return net.JoinHostPort(name, strconv.Itoa(int(binary.BigEndian.Uint16(port[:])))), nil
}

func serveStream(s *quic.Stream, o Options) {
	defer func() { s.CancelRead(0); _ = s.Close() }()
	var network [1]byte
	if _, err := io.ReadFull(s, network[:]); err != nil {
		return
	}
	target, err := readAddr(s)
	if err != nil {
		return
	}
	switch network[0] {
	case 1:
		up, err := net.Dial("tcp", o.to("tcp", target))
		if err != nil {
			return
		}
		defer up.Close()
		go func() {
			_, _ = io.Copy(up, s)
			_ = up.Close()
		}()
		_, _ = io.Copy(s, up)
	case 3:
		sock, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			return
		}
		defer sock.Close()
		go func() {
			buf := make([]byte, 65535)
			for {
				n, from, err := sock.ReadFromUDP(buf)
				if err != nil {
					return
				}
				out := append([]byte{1}, from.IP.To4()...)
				out = binary.BigEndian.AppendUint16(out, uint16(from.Port))
				out = binary.BigEndian.AppendUint16(out, uint16(n))
				if _, err := s.Write(append(out, buf[:n]...)); err != nil {
					return
				}
			}
		}()
		for {
			to, err := readAddr(s)
			if err != nil {
				return
			}
			var l [2]byte
			if _, err := io.ReadFull(s, l[:]); err != nil {
				return
			}
			data := make([]byte, binary.BigEndian.Uint16(l[:]))
			if _, err := io.ReadFull(s, data); err != nil {
				return
			}
			addr, err := net.ResolveUDPAddr("udp4", o.to("udp", to))
			if err != nil {
				return
			}
			_, _ = sock.WriteToUDP(data, addr)
		}
	}
}
