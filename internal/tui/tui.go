package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"go_local_send/internal/peer"
)

func New(peers []*peer.Peer) Model {

	return Model{
		peers: peers,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "q", "ctrl+c":

			return m, tea.Quit

		case "up":

			if m.cursor > 0 {
				m.cursor--
			}

		case "down":

			if m.cursor < len(m.peers)-1 {
				m.cursor++
			}

		case "enter":

			if len(m.peers) > 0 {

				selected := m.peers[m.cursor]

				fmt.Println(
					"Selected:",
					selected.Name,
					selected.IP,
					selected.Port,
				)
			}

		}
	}

	return m, nil
}

func (m Model) View() string {

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		Render(
			" GoLocalSend ",
		)

	header := fmt.Sprintf(
		"%s\n\n",
		title,
	)

	table := ""

	table += " NAME\t\tIP\t\tPORT\n"
	table += "--------------------------------------\n"

	for i, p := range m.peers {

		cursor := " "

		if i == m.cursor {
			cursor = ">"
		}

		table += fmt.Sprintf(
			"%s %-12s %-15s %d\n",
			cursor,
			p.Name,
			p.IP,
			p.Port,
		)

	}

	footer := "\n↑ ↓ Move   Enter Select   q Quit"

	return header + table + footer
}
