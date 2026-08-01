package main

import (
	tea "github.com/charmbracelet/bubbletea"

	"go_local_send/internal/peer"
	"go_local_send/internal/tui"
)

func main() {

	peers := []*peer.Peer{

		{
			Name: "PC-1",
			IP:   "192.168.1.10",
			Port: 8080,
		},

		{
			Name: "Laptop",
			IP:   "192.168.1.20",
			Port: 8081,
		},
	}

	program := tea.NewProgram(
		tui.New(peers),
	)

	if _, err := program.Run(); err != nil {
		panic(err)
	}

}
