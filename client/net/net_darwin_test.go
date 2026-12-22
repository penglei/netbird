package net

import (
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

func TestRoutedIntoVPN(t *testing.T) {
	// lo0 always carries the loopback routes and never the default route.
	SetVPNInterfaceName("lo0")
	t.Cleanup(func() { SetVPNInterfaceName("") })

	tests := []struct {
		name    string
		address string
		want    bool
	}{
		{name: "loopback address", address: "127.0.0.1:6443", want: true},
		{name: "loopback address, IPv6", address: "[::1]:6443", want: true},
		{name: "address with a zone", address: "[::1%lo0]:6443", want: true},
		{name: "public address", address: "1.1.1.1:6443", want: false},
		{name: "public address, IPv6", address: "[2606:4700:4700::1111]:6443", want: false},
		{name: "unparseable address", address: "vnet.example.com:6443", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routedIntoVPN(tt.address); got != tt.want {
				t.Errorf("routedIntoVPN(%q) = %v, want %v", tt.address, got, tt.want)
			}
		})
	}
}

func TestRoutedIntoVPNWithoutInterfaceName(t *testing.T) {
	SetVPNInterfaceName("")
	t.Cleanup(func() { SetVPNInterfaceName("") })

	if routedIntoVPN("127.0.0.1:6443") {
		t.Error("routedIntoVPN() = true without a VPN interface name, want false")
	}
}

func TestControlPlaneDialerFollowsRoutingTable(t *testing.T) {
	// The binding is only attempted with advanced routing on, which Init()
	// turns on unless legacy routing is requested.
	Init()

	d := NewControlPlaneDialer()
	if !d.controlPlane {
		t.Fatal("NewControlPlaneDialer() did not mark the dialer as control-plane")
	}
	if NewDialer().controlPlane {
		t.Fatal("NewDialer() marked the dialer as control-plane")
	}

	// The regular dialer leaves the socket alone only when there is no
	// cached interface; the control-plane dialer also does when the
	// destination is not routed into the VPN, even with one cached.
	lo0, err := net.InterfaceByName("lo0")
	if err != nil {
		t.Fatalf("look up lo0: %v", err)
	}
	SetVPNInterfaceName("lo0")
	SetBoundInterface(unix.AF_INET, lo0)
	t.Cleanup(func() {
		SetVPNInterfaceName("")
		ClearBoundInterfaces()
	})

	c := &rawConnRecorder{}
	if err := d.control("tcp4", "1.1.1.1:6443", c); err != nil {
		t.Fatalf("control-plane dialer: %v", err)
	}
	if c.controlled {
		t.Error("control-plane dialer touched the socket although the destination is not routed into the VPN")
	}

	c = &rawConnRecorder{}
	// The socket is a stand-in without a file descriptor, so the binding
	// itself fails; that it was attempted is what matters here.
	_ = d.control("tcp4", "127.0.0.1:6443", c)
	if !c.controlled {
		t.Error("control-plane dialer did not bind the socket although the destination is routed into the VPN")
	}
}

// rawConnRecorder reports whether Control was invoked on it.
type rawConnRecorder struct {
	controlled bool
}

func (r *rawConnRecorder) Control(f func(fd uintptr)) error {
	r.controlled = true
	f(0)
	return nil
}

func (r *rawConnRecorder) Read(f func(uintptr) bool) error { return nil }

func (r *rawConnRecorder) Write(f func(uintptr) bool) error { return nil }
