package service

import (
	"encoding/json"

	api "github.com/GoAsyncFunc/uniproxy/pkg"
	"github.com/apernet/hysteria/core/v2/server"
)

// OutboundBuilder builds Hysteria outbound config.
// Currently serves as a placeholder or default "Direct/Freedom" outbound.
func OutboundBuilder(config *Config, nodeInfo *api.NodeInfo, extConf []byte) (*server.Outbound, error) {
	// Hysteria v2 Outbound config is a simple struct or interface depending on version.
	// In v2 core server.Config, Outbound is `server.Outbound` interface.
	// However, standard usage often relies on nil for default direct connection.

	// If needed in future, parsing extConf or nodeInfo to build complex outbound
	// (e.g. SOCKS5 upstream) would happen here.

	// returning nil implies default direct outbound
	return nil, nil
}

// Helper struct for complex outbounds if we were to marshal JSON
type SimpleOutbound struct {
	Type   string          `json:"type"`
	Direct json.RawMessage `json:"direct,omitempty"`
}
