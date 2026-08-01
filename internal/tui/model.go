package tui

import "go_local_send/internal/peer"

type Model struct {
	peers []*peer.Peer

	cursor int

	selected *peer.Peer
}
