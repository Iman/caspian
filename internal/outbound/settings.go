// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Iman Samizadeh

// Package outbound holds the settings of the eight methods whose clients are in
// the directories below it. internal/link writes them from what a person pasted
// and internal/methods reads them back; each has one Config method that turns it
// into its client package's own configuration, so that package's Validate is the
// one statement of what is accepted.
package outbound

import (
	"net"
	"strconv"
	"time"

	"caspianbyoc.org/caspian/internal/outbound/dnstunnel"
	"caspianbyoc.org/caspian/internal/outbound/hysteria1"
	"caspianbyoc.org/caspian/internal/outbound/juicity"
	"caspianbyoc.org/caspian/internal/outbound/mieru"
	"caspianbyoc.org/caspian/internal/outbound/naive"
	"caspianbyoc.org/caspian/internal/outbound/shadowtls"
	"caspianbyoc.org/caspian/internal/outbound/ssr"
	"caspianbyoc.org/caspian/internal/outbound/tor"
)

func hostPort(host string, port uint16) string {
	return net.JoinHostPort(host, strconv.Itoa(int(port)))
}

// ShadowTLSSettings is the settings object of a shadowtls outbound.
type ShadowTLSSettings struct {
	Address    string `json:"address"`
	Port       uint16 `json:"port"`
	Version    int    `json:"version,omitempty"`
	Password   string `json:"password"`
	ServerName string `json:"serverName"`
	Method     string `json:"method"`
	Key        string `json:"key"`
}

// Config is the package's own form of the settings.
func (s ShadowTLSSettings) Config() shadowtls.Config {
	return shadowtls.Config{Server: hostPort(s.Address, s.Port), Version: s.Version,
		Password: s.Password, ServerName: s.ServerName, Method: s.Method, Key: s.Key}
}

// NaiveSettings is the settings object of a naive outbound.
type NaiveSettings struct {
	Address    string `json:"address"`
	Port       uint16 `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	ServerName string `json:"serverName,omitempty"`
}

// Config is the package's own form of the settings.
func (s NaiveSettings) Config() naive.Config {
	return naive.Config{Server: hostPort(s.Address, s.Port), Username: s.Username,
		Password: s.Password, ServerName: s.ServerName}
}

// MieruBinding is one port or port range of a mieru server.
type MieruBinding struct {
	Port      int    `json:"port"`
	EndPort   int    `json:"endPort,omitempty"`
	Transport string `json:"transport"`
}

// MieruSettings is the settings object of a mieru outbound.
type MieruSettings struct {
	Address      string         `json:"address"`
	PortBindings []MieruBinding `json:"portBindings"`
	Username     string         `json:"username"`
	Password     string         `json:"password"`
	MTU          int            `json:"mtu,omitempty"`
	Multiplexing string         `json:"multiplexing,omitempty"`
}

// Config is the package's own form of the settings.
func (s MieruSettings) Config() mieru.Config {
	c := mieru.Config{Server: s.Address, Username: s.Username, Password: s.Password,
		MTU: s.MTU, Multiplexing: s.Multiplexing}
	for _, b := range s.PortBindings {
		c.Ports = append(c.Ports, mieru.PortBinding{Port: b.Port, EndPort: b.EndPort, Transport: b.Transport})
	}
	return c
}

// JuicitySettings is the settings object of a juicity outbound.
type JuicitySettings struct {
	Address               string `json:"address"`
	Port                  uint16 `json:"port"`
	UUID                  string `json:"uuid"`
	Password              string `json:"password"`
	SNI                   string `json:"sni,omitempty"`
	AllowInsecure         bool   `json:"allowInsecure,omitempty"`
	PinnedCertChainSHA256 string `json:"pinnedCertChainSha256,omitempty"`
	CongestionControl     string `json:"congestionControl,omitempty"`
}

// Config is the package's own form of the settings.
func (s JuicitySettings) Config() juicity.Config {
	return juicity.Config{Server: s.Address, Port: int(s.Port), UUID: s.UUID, Password: s.Password,
		SNI: s.SNI, Insecure: s.AllowInsecure, PinnedCertChainSHA256: s.PinnedCertChainSHA256,
		CongestionControl: s.CongestionControl}
}

// Hysteria1Settings is the settings object of a hysteria1 outbound.
type Hysteria1Settings struct {
	Address        string `json:"address"`
	Port           uint16 `json:"port,omitempty"`
	Ports          string `json:"ports,omitempty"`
	HopInterval    int    `json:"hopInterval,omitempty"` // seconds
	Auth           string `json:"auth,omitempty"`
	Obfs           string `json:"obfs,omitempty"`
	SNI            string `json:"sni,omitempty"`
	ALPN           string `json:"alpn,omitempty"`
	AllowInsecure  bool   `json:"allowInsecure,omitempty"`
	CA             string `json:"ca,omitempty"` // PEM, never a file name
	UpMbps         int    `json:"upMbps"`
	DownMbps       int    `json:"downMbps"`
	RecvWindowConn uint64 `json:"recvWindowConn,omitempty"`
	RecvWindow     uint64 `json:"recvWindow,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
}

// Config is the package's own form of the settings.
func (s Hysteria1Settings) Config() hysteria1.Config {
	c := hysteria1.Config{Server: s.Address, Port: int(s.Port), Ports: s.Ports,
		HopInterval: time.Duration(s.HopInterval) * time.Second, Auth: s.Auth, Obfs: s.Obfs,
		SNI: s.SNI, ALPN: s.ALPN, Insecure: s.AllowInsecure, UpMbps: s.UpMbps, DownMbps: s.DownMbps,
		RecvWindowConn: s.RecvWindowConn, RecvWindow: s.RecvWindow, Protocol: s.Protocol}
	if s.CA != "" {
		c.CA = []byte(s.CA)
	}
	return c
}

// DNSTunnelSettings is the settings object of a dnstunnel outbound. There is no
// share link for a DNS tunnel, so this is also what a person pastes, inside
// {"dnstunnel": ...}.
type DNSTunnelSettings struct {
	Domain    string `json:"domain"`
	PublicKey string `json:"publicKey"`
	Transport string `json:"transport"`
	Resolver  string `json:"resolver"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	VayDNS    bool   `json:"vaydns,omitempty"`
}

// Config is the package's own form of the settings.
func (s DNSTunnelSettings) Config() dnstunnel.Config {
	return dnstunnel.Config{Domain: s.Domain, PublicKey: s.PublicKey, Transport: s.Transport,
		Resolver: s.Resolver, FarEnd: dnstunnel.FarEndSOCKS5, Username: s.Username,
		Password: s.Password, VayDNS: s.VayDNS}
}

// SSRSettings is the settings object of an ssr outbound.
type SSRSettings struct {
	Address       string `json:"address"`
	Port          uint16 `json:"port"`
	Password      string `json:"password"`
	Method        string `json:"method"`
	Protocol      string `json:"protocol"`
	ProtocolParam string `json:"protocolParam,omitempty"`
	Obfs          string `json:"obfs"`
	ObfsParam     string `json:"obfsParam,omitempty"`
}

// Config is the package's own form of the settings.
func (s SSRSettings) Config() ssr.Config {
	return ssr.Config{Server: s.Address, Port: int(s.Port), Password: s.Password, Method: s.Method,
		Protocol: s.Protocol, ProtocolParam: s.ProtocolParam, Obfs: s.Obfs, ObfsParam: s.ObfsParam}
}

// TorSettings is the settings object of a tor outbound. It holds bridge lines
// and nothing else: which programs run, and as whom, is never taken from
// pasted text.
type TorSettings struct {
	Bridges []string `json:"bridges"`
}

// Config is the package's own form of the settings, with the operator's data
// directory.
func (s TorSettings) Config(dataDir string) tor.Config {
	return tor.Config{Bridges: s.Bridges, DataDir: dataDir}
}
