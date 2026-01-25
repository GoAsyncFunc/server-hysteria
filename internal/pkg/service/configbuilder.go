package service

import (
	"crypto/tls"
	"fmt"

	api "github.com/GoAsyncFunc/uniproxy/pkg"
	"github.com/apernet/hysteria/core/v2/server"
)

// ConfigBuilder builds Hysteria server config.
func ConfigBuilder(config *Config, nodeInfo *api.NodeInfo, auth server.Authenticator) (*server.Config, error) {
	if nodeInfo.Hysteria2 == nil {
		return nil, fmt.Errorf("node info missing Hysteria2 config")
	}
	hy2Info := nodeInfo.Hysteria2

	cert, err := tls.LoadX509KeyPair(config.Cert.CertFile, config.Cert.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS config: %w", err)
	}

	hyConfig := &server.Config{
		TLSConfig: server.TLSConfig{
			Certificates: []tls.Certificate{cert},
		},
		Authenticator: auth,
		BandwidthConfig: server.BandwidthConfig{
			MaxTx: uint64(hy2Info.UpMbps) * 1000 * 1000 / 8, // Mbps to bytes/s? Hysteria docs say "max bandwidth ... in bytes per second". Mbps = Mbit/s. 1 Mbps = 1,000,000 bits/s = 125,000 bytes/s.
			// Users usually confuse Mbps with MBps. But API says Mbps.
			// Let's assume standard Mbps.
			MaxRx: uint64(hy2Info.DownMbps) * 1000 * 1000 / 8,
		},
		IgnoreClientBandwidth: hy2Info.Ignore_Client_Bandwidth,
		// Masquerade handled via MasqHandler? Omitted for now as we don't have a handler ready.
	}

	// Obfs is confusing. v2.7.0 Config does NOT have ObfsConfig field in top level struct shown in go doc.
	// Let's re-check go doc output.
	// type Config struct { ... TLSConfig, QUICConfig, Conn, RequestHook, Outbound, BandwidthConfig, IgnoreClientBandwidth, DisableUDP, UDPIdleTimeout, Authenticator, EventLogger, TrafficLogger, MasqHandler }
	// NO OBFS field!
	// Obfs is handled in Obfs(PacketConn) wrapper usually? OR maybe it is in `Conn`?
	// Hysteria v2 Obfs is often a wrapper around the PacketConn.
	// So we need to wrap the listener before passing it to Config.Conn.

	// We will handle Obfs in builder.go when creating the Conn.

	return hyConfig, nil
}
