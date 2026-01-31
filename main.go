package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"tui-calc/export"
	"tui-calc/subnet"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Color palette for different subnet depths
var subnetColors = []lipgloss.Color{
	lipgloss.Color("#4CAF50"), // Green
	lipgloss.Color("#2196F3"), // Blue
	lipgloss.Color("#FF9800"), // Orange
	lipgloss.Color("#9C27B0"), // Purple
	lipgloss.Color("#00BCD4"), // Cyan
	lipgloss.Color("#E91E63"), // Pink
	lipgloss.Color("#FFEB3B"), // Yellow
	lipgloss.Color("#795548"), // Brown
}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#333333")).
			Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Background(lipgloss.Color("#444444"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	inputLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4CAF50")).
			Bold(true)

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(0, 1)
)

type viewMode int

const (
	inputMode viewMode = iota
	tableMode
)

type model struct {
	mode          viewMode
	addressInput  textinput.Model
	maskInput     textinput.Model
	focusedInput  int
	rootSubnet    *subnet.Subnet
	leaves        []*subnet.Subnet
	cursor        int
	err           error
	successMsg    string
	width         int
	height        int
	showUsable    bool
	terminalReady bool
}

func initialModel() model {
	addrInput := textinput.New()
	addrInput.Placeholder = "10.0.0.0"
	addrInput.Focus()
	addrInput.CharLimit = 15
	addrInput.Width = 15

	maskInput := textinput.New()
	maskInput.Placeholder = "24"
	maskInput.CharLimit = 2
	maskInput.Width = 4

	return model{
		mode:         inputMode,
		addressInput: addrInput,
		maskInput:    maskInput,
		focusedInput: 0,
		showUsable:   true,
		width:        120,
		height:       30,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.terminalReady = true
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.mode == tableMode {
				return m, tea.Quit
			}
			if msg.String() == "ctrl+c" {
				return m, tea.Quit
			}

		case "tab":
			if m.mode == inputMode {
				m.focusedInput = (m.focusedInput + 1) % 2
				if m.focusedInput == 0 {
					m.addressInput.Focus()
					m.maskInput.Blur()
				} else {
					m.addressInput.Blur()
					m.maskInput.Focus()
				}
			}

		case "enter":
			if m.mode == inputMode {
				return m.createSubnet()
			}

		case "up", "k":
			if m.mode == tableMode && m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.mode == tableMode && m.cursor < len(m.leaves)-1 {
				m.cursor++
			}

		case "d":
			if m.mode == tableMode {
				return m.divideSelected()
			}

		case "x":
			if m.mode == tableMode {
				return m.joinSelected()
			}

		case "u":
			if m.mode == tableMode {
				m.showUsable = !m.showUsable
			}

		case "n":
			if m.mode == tableMode {
				m.mode = inputMode
				m.addressInput.Focus()
				m.err = nil
			}

		case "esc":
			if m.mode == tableMode {
				m.mode = inputMode
				m.addressInput.Focus()
				m.err = nil
				m.successMsg = ""
			}

		case "m":
			if m.mode == tableMode {
				return m.exportMarkdown()
			}

		case "e":
			if m.mode == tableMode {
				return m.exportExcel()
			}
		}
	}

	var cmd tea.Cmd
	if m.mode == inputMode {
		if m.focusedInput == 0 {
			m.addressInput, cmd = m.addressInput.Update(msg)
		} else {
			m.maskInput, cmd = m.maskInput.Update(msg)
		}
	}

	return m, cmd
}

func (m model) createSubnet() (tea.Model, tea.Cmd) {
	address := m.addressInput.Value()
	if address == "" {
		address = "10.0.0.0"
	}

	maskStr := m.maskInput.Value()
	if maskStr == "" {
		maskStr = "24"
	}

	maskBits, err := strconv.Atoi(maskStr)
	if err != nil {
		m.err = fmt.Errorf("invalid mask: %s", maskStr)
		return m, nil
	}

	s, err := subnet.ParseNetwork(address, maskBits)
	if err != nil {
		m.err = err
		return m, nil
	}

	m.rootSubnet = s
	m.leaves = s.GetLeaves()
	m.cursor = 0
	m.mode = tableMode
	m.err = nil

	return m, nil
}

func (m model) divideSelected() (tea.Model, tea.Cmd) {
	if m.cursor >= len(m.leaves) {
		return m, nil
	}

	selected := m.leaves[m.cursor]
	if !selected.CanDivide() {
		m.err = fmt.Errorf("cannot divide /%d further", selected.MaskBits())
		return m, nil
	}

	err := selected.Divide()
	if err != nil {
		m.err = err
		return m, nil
	}

	m.leaves = m.rootSubnet.GetLeaves()
	m.err = nil

	return m, nil
}

func (m model) joinSelected() (tea.Model, tea.Cmd) {
	if m.cursor >= len(m.leaves) {
		return m, nil
	}

	selected := m.leaves[m.cursor]
	if selected.Parent == nil {
		m.err = fmt.Errorf("cannot join root subnet")
		return m, nil
	}

	// Join at the parent level
	selected.Parent.Join()
	m.leaves = m.rootSubnet.GetLeaves()

	// Adjust cursor if needed
	if m.cursor >= len(m.leaves) {
		m.cursor = len(m.leaves) - 1
	}
	m.err = nil

	return m, nil
}

func (m model) exportMarkdown() (tea.Model, tea.Cmd) {
	result := export.ToMarkdown(m.rootSubnet, "")
	if result.Err != nil {
		m.err = result.Err
		m.successMsg = ""
	} else {
		m.successMsg = fmt.Sprintf("Exported to %s", result.Filename)
		m.err = nil
	}
	return m, nil
}

func (m model) exportExcel() (tea.Model, tea.Cmd) {
	result := export.ToExcel(m.rootSubnet, "")
	if result.Err != nil {
		m.err = result.Err
		m.successMsg = ""
	} else {
		m.successMsg = fmt.Sprintf("Exported to %s", result.Filename)
		m.err = nil
	}
	return m, nil
}

func (m model) View() string {
	if !m.terminalReady {
		return "Initializing..."
	}

	var b strings.Builder

	// Title
	title := titleStyle.Render("  Visual Subnet Calculator  ")
	b.WriteString(title)
	b.WriteString("\n\n")

	if m.mode == inputMode {
		b.WriteString(m.renderInputView())
	} else {
		b.WriteString(m.renderTableView())
	}

	return b.String()
}

func (m model) renderInputView() string {
	var b strings.Builder

	b.WriteString(inputLabelStyle.Render("Network Address: "))
	b.WriteString(m.addressInput.View())
	b.WriteString("\n\n")

	b.WriteString(inputLabelStyle.Render("Mask Bits (/): "))
	b.WriteString(m.maskInput.View())
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %s", m.err.Error())))
		b.WriteString("\n\n")
	}

	help := helpStyle.Render("Tab: switch field • Enter: calculate • Ctrl+C: quit")
	b.WriteString(help)

	return borderStyle.Render(b.String())
}

func (m model) renderTableView() string {
	var b strings.Builder

	// Network info
	info := fmt.Sprintf("Network: %s", m.rootSubnet.CIDR())
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4")).Render(info))
	b.WriteString("\n\n")

	// Column headers
	headers := []string{"#", "Subnet", "Netmask", "Range", "Usable IPs", "Hosts"}
	colWidths := []int{4, 20, 16, 33, 33, 10}

	headerRow := ""
	for i, h := range headers {
		headerRow += padRight(h, colWidths[i])
	}
	b.WriteString(headerStyle.Render(headerRow))
	b.WriteString("\n")

	// Calculate visible range for scrolling
	visibleRows := m.height - 12
	if visibleRows < 5 {
		visibleRows = 5
	}

	startIdx := 0
	if m.cursor >= visibleRows {
		startIdx = m.cursor - visibleRows + 1
	}
	endIdx := startIdx + visibleRows
	if endIdx > len(m.leaves) {
		endIdx = len(m.leaves)
	}

	// Render visible rows
	for i := startIdx; i < endIdx; i++ {
		leaf := m.leaves[i]
		b.WriteString(m.renderRow(i, leaf, colWidths))
		b.WriteString("\n")
	}

	// Error or success message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %s", m.err.Error())))
	} else if m.successMsg != "" {
		b.WriteString("\n")
		b.WriteString(successStyle.Render(m.successMsg))
	}

	// Help
	b.WriteString("\n")
	scrollInfo := ""
	if len(m.leaves) > visibleRows {
		scrollInfo = fmt.Sprintf(" (%d/%d)", m.cursor+1, len(m.leaves))
	}
	help := helpStyle.Render(fmt.Sprintf(
		"↑/k ↓/j: navigate%s • d: divide • x: join • u: toggle usable • m: markdown • e: excel • n/Esc: new • q: quit",
		scrollInfo,
	))
	b.WriteString(help)

	return b.String()
}

func (m model) renderRow(idx int, s *subnet.Subnet, widths []int) string {
	// Get color based on depth
	colorIdx := s.Depth % len(subnetColors)
	color := subnetColors[colorIdx]

	style := lipgloss.NewStyle().Foreground(color)
	if idx == m.cursor {
		style = style.Background(lipgloss.Color("#333333")).Bold(true)
	}

	// Build row
	var rangeStr, usableStr string
	if m.showUsable {
		rangeStr = s.AddressRange()
		usableStr = s.UsableRange()
	} else {
		rangeStr = s.AddressRange()
		usableStr = "-"
	}

	cols := []string{
		fmt.Sprintf("%d", idx+1),
		s.CIDR(),
		s.Netmask(),
		rangeStr,
		usableStr,
		s.FormatHosts(),
	}

	row := ""
	for i, col := range cols {
		row += padRight(col, widths[i])
	}

	// Add action indicator
	if idx == m.cursor {
		if s.CanDivide() {
			row += style.Render(" [d]ivide")
		}
		if s.Parent != nil {
			row += style.Render(" [x]join")
		}
	}

	return style.Render(row)
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width-1] + " "
	}
	return s + strings.Repeat(" ", width-len(s))
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
