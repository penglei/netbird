package net

import (
	"syscall"

	log "github.com/sirupsen/logrus"
)

func (d *Dialer) init() {
	d.Dialer.Control = d.control
}

// control binds the socket to the physical interface, unless the dialer is
// for the control plane and the routing table does not send the destination
// into NetBird's own interface.
func (d *Dialer) control(network, address string, c syscall.RawConn) error {
	if d.controlPlane && !routedIntoVPN(address) {
		log.Debugf("control-plane destination %s is not routed into the VPN interface, leaving the socket unbound", address)
		return nil
	}
	return applyBoundIfToSocket(network, address, c)
}
