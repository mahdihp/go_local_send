package peer

import "time"

type Peer struct {
	ID      string
	Name    string
	IP      string
	Port    int
	OS      string
	Version string

	LastSeen time.Time
}
