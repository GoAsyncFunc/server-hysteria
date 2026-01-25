package service

import (
	"net"

	"github.com/apernet/hysteria/core/v2/server"
	log "github.com/sirupsen/logrus"
)

type HysteriaEventLogger struct{}

// Ensure strict implementation
var _ server.EventLogger = (*HysteriaEventLogger)(nil)

func (l *HysteriaEventLogger) Connect(addr net.Addr, id string, tx uint64) {
	log.WithFields(log.Fields{
		"addr": addr,
		"id":   id,
		"tx":   tx,
	}).Debug("Client connected")
}

func (l *HysteriaEventLogger) Disconnect(addr net.Addr, id string, err error) {
	log.WithFields(log.Fields{
		"addr":  addr,
		"id":    id,
		"error": err,
	}).Debug("Client disconnected")
}

func (l *HysteriaEventLogger) TCPRequest(addr net.Addr, id string, reqAddr string) {
	log.WithFields(log.Fields{
		"addr":    addr,
		"id":      id,
		"reqAddr": reqAddr,
	}).Debug("TCP request")
}

func (l *HysteriaEventLogger) TCPError(addr net.Addr, id string, reqAddr string, err error) {
	log.WithFields(log.Fields{
		"addr":    addr,
		"id":      id,
		"reqAddr": reqAddr,
		"error":   err,
	}).Debug("TCP error")
}

func (l *HysteriaEventLogger) UDPRequest(addr net.Addr, id string, sessionID uint32, reqAddr string) {
	log.WithFields(log.Fields{
		"addr":      addr,
		"id":        id,
		"sessionID": sessionID,
		"reqAddr":   reqAddr,
	}).Debug("UDP request")
}

func (l *HysteriaEventLogger) UDPError(addr net.Addr, id string, sessionID uint32, err error) {
	log.WithFields(log.Fields{
		"addr":      addr,
		"id":        id,
		"sessionID": sessionID,
		"error":     err,
	}).Debug("UDP error")
}
