package discovery

import "net"

const (
	MulticastPort = 53317
)

var (
	MulticastIP   = net.IPv4(239, 255, 10, 10)
	MulticastAddr = &net.UDPAddr{
		IP:   MulticastIP,
		Port: MulticastPort,
	}
)
