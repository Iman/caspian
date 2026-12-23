// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package mierutest runs mieru's own server on loopback, for tests.
package mierutest

import (
	"context"
	"io"
	"net"

	apicommon "github.com/enfein/mieru/v3/apis/common"
	"github.com/enfein/mieru/v3/apis/constant"
	"github.com/enfein/mieru/v3/apis/model"
	"github.com/enfein/mieru/v3/apis/server"
	"github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"google.golang.org/protobuf/proto"
)

// loopbackListeners keeps the reference server off every other interface.
type loopbackListeners struct{}

func local(address string) string {
	_, port, _ := net.SplitHostPort(address)
	return net.JoinHostPort("127.0.0.1", port)
}

func (loopbackListeners) Listen(ctx context.Context, network, address string) (net.Listener, error) {
	var l net.ListenConfig
	return l.Listen(ctx, "tcp4", local(address))
}

type loopbackPackets struct{}

func (loopbackPackets) ListenPacket(ctx context.Context, network, address string) (net.PacketConn, error) {
	var l net.ListenConfig
	return l.ListenPacket(ctx, "udp4", local(address))
}

var _ apicommon.StreamListenerFactory = loopbackListeners{}

// Start runs a server with one user on the port. transport is "TCP" or "UDP",
// and redirect, when set, names where a destination is really dialled.
func Start(port int, transport, user, password string, redirect func(network, target string) string) (stop func(), err error) {
	if redirect == nil {
		redirect = func(_, target string) string { return target }
	}
	protocol := appctlpb.TransportProtocol_TCP
	if transport == "UDP" {
		protocol = appctlpb.TransportProtocol_UDP
	}
	s := server.NewServer()
	if err := s.Store(&server.ServerConfig{
		Config: &appctlpb.ServerConfig{
			PortBindings: []*appctlpb.PortBinding{{Port: proto.Int32(int32(port)), Protocol: protocol.Enum()}},
			Users:        []*appctlpb.User{{Name: proto.String(user), Password: proto.String(password)}},
		},
		StreamListenerFactory: loopbackListeners{},
		PacketListenerFactory: loopbackPackets{},
	}); err != nil {
		return nil, err
	}
	if err := s.Start(); err != nil {
		return nil, err
	}
	go func() {
		for {
			conn, req, err := s.Accept()
			if err != nil {
				return
			}
			go serve(conn, req, redirect)
		}
	}()
	return func() { _ = s.Stop() }, nil
}

func serve(conn net.Conn, req *model.Request, redirect func(network, target string) string) {
	defer conn.Close()
	reply := &model.Response{Reply: constant.Socks5ReplySuccess, BindAddr: model.AddrSpec{IP: net.IPv4zero}}
	if reply.WriteToSocks5(conn) != nil {
		return
	}
	switch req.Command {
	case constant.Socks5ConnectCmd:
		up, err := net.Dial("tcp", redirect("tcp", req.DstAddr.String()))
		if err != nil {
			return
		}
		defer up.Close()
		go func() {
			_, _ = io.Copy(up, conn)
			_ = up.Close()
		}()
		_, _ = io.Copy(conn, up)
	case constant.Socks5UDPAssociateCmd:
		sock, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			return
		}
		defer sock.Close()
		tunnel := apicommon.NewUDPAssociateWrapper(apicommon.NewPacketOverStreamTunnel(conn), apicommon.UDPAssociateReadFromFQDN{})
		go func() {
			buf := make([]byte, 65535)
			for {
				n, from, err := sock.ReadFrom(buf)
				if err != nil {
					return
				}
				if _, err := tunnel.WriteTo(buf[:n], from); err != nil {
					return
				}
			}
		}()
		buf := make([]byte, 65535)
		for {
			n, dest, err := tunnel.ReadFrom(buf)
			if err != nil {
				return
			}
			if addr, err := net.ResolveUDPAddr("udp4", redirect("udp", dest.String())); err == nil {
				_, _ = sock.WriteTo(buf[:n], addr)
			}
		}
	}
}
