package net

import (
	"net"
)

// Dialer extends the standard net.Dialer with the ability to execute hooks before
// and after connections. This can be used to bypass the VPN for connections using this dialer.
type Dialer struct {
	*net.Dialer
	// controlPlane is set on the dialers for the management, signal and
	// relay services.
	controlPlane bool
}

// NewDialer returns a customized net.Dialer with overridden Control method
func NewDialer() *Dialer {
	dialer := &Dialer{
		Dialer: &net.Dialer{},
	}
	dialer.init()
	return dialer
}

// NewControlPlaneDialer returns a dialer for connections to the management,
// signal and relay services. It behaves like NewDialer, except on darwin: a
// socket is bound to the physical interface only when the routing table sends
// its destination into NetBird's own interface, and follows the routing table
// otherwise. The first connections are dialed before the binding is set up and
// always follow the routing table, so with the routes of another VPN in the
// table this keeps reconnects on the same path as the first connection.
func NewControlPlaneDialer() *Dialer {
	dialer := NewDialer()
	dialer.controlPlane = true
	return dialer
}
