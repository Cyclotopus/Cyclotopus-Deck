package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"agent-room/internal/adapter"
	"agent-room/internal/mux"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("240")).
			Padding(0, 2)

	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("248")).
				Background(lipgloss.Color("235")).
				Padding(0, 2)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("238"))

	installedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	missingStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	sessionStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("248")).
			MarginTop(1)
)

type adapterItem struct {
	adapter   *adapter.Adapter
	installed bool
}

type attachFinishedMsg struct{ err error }

// DashboardModel is the Bubble Tea model for the sober native-tmux cockpit.
type DashboardModel struct {
	adaptersDir string
	activeTab   int // 0 = Agentes, 1 = Sessões Ativas
	adapters    []adapterItem
	sessions    []string
	cursor      int
	width       int
	height      int
	statusMsg   string
}

// NewDashboard creates a new DashboardModel loading adapters from adaptersDir.
func NewDashboard(adaptersDir string) DashboardModel {
	m := DashboardModel{
		adaptersDir: adaptersDir,
		width:       100,
		height:      30,
	}
	m.refresh()
	return m
}

func (m *DashboardModel) refresh() {
	adapters, err := adapter.LoadDir(m.adaptersDir)
	if err != nil {
		m.statusMsg = fmt.Sprintf("erro ao carregar adapters: %v", err)
	} else {
		m.adapters = nil
		for _, r := range adapter.Detect(adapters) {
			m.adapters = append(m.adapters, adapterItem{
				adapter:   r.Adapter,
				installed: r.Installed,
			})
		}
	}

	sessions, err := mux.ListSessions()
	if err != nil {
		m.statusMsg = fmt.Sprintf("tmux: %v", err)
	} else {
		m.sessions = sessions
	}

	m.clampCursor()
}

func (m *DashboardModel) currentLen() int {
	if m.activeTab == 0 {
		return len(m.adapters)
	}
	return len(m.sessions)
}

func (m *DashboardModel) clampCursor() {
	n := m.currentLen()
	if n == 0 {
		m.cursor = 0
	} else if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m *DashboardModel) switchTab(tab int) {
	m.activeTab = tab
	m.cursor = 0
	m.clampCursor()
}

func (m DashboardModel) Init() tea.Cmd {
	return nil
}

func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, tea.ClearScreen

	case attachFinishedMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("erro ao conectar: %v", msg.err)
		} else {
			m.statusMsg = "voltou ao menu"
		}
		m.refresh()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "right", "l", "left", "h":
			m.switchTab((m.activeTab + 1) % 2)
		case "1":
			m.switchTab(0)
		case "2":
			m.switchTab(1)
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < m.currentLen()-1 {
				m.cursor++
			}
		case "r":
			m.refresh()
			m.statusMsg = "atualizado"
		case "enter":
			if m.activeTab == 0 && len(m.adapters) > 0 {
				it := m.adapters[m.cursor]
				if !it.installed {
					m.statusMsg = fmt.Sprintf("%s não está instalado no PATH", it.adapter.Agent.Binary)
					return m, nil
				}
				wd, _ := os.Getwd()
				repo := filepath.Base(wd)
				cmdStr := strings.Join(append([]string{it.adapter.Agent.Binary}, it.adapter.Agent.Args...), " ")
				name, err := mux.CreateSession(repo, it.adapter.Agent.ID, wd, cmdStr)
				if err != nil {
					m.statusMsg = fmt.Sprintf("erro ao iniciar: %v", err)
					return m, nil
				}
				m.refresh()
				c := exec.Command("tmux", "attach-session", "-t", name)
				return m, tea.ExecProcess(c, func(err error) tea.Msg {
					return attachFinishedMsg{err: err}
				})
			}
			if m.activeTab == 1 && len(m.sessions) > 0 {
				sess := m.sessions[m.cursor]
				c := exec.Command("tmux", "attach-session", "-t", sess)
				return m, tea.ExecProcess(c, func(err error) tea.Msg {
					return attachFinishedMsg{err: err}
				})
			}
		case "x":
			if m.activeTab == 1 && len(m.sessions) > 0 {
				sess := m.sessions[m.cursor]
				if err := mux.KillSession(sess); err != nil {
					m.statusMsg = fmt.Sprintf("erro ao encerrar: %v", err)
				} else {
					m.statusMsg = fmt.Sprintf("encerrada %s", sess)
					m.refresh()
				}
			}
		}
	}
	return m, nil
}

func (m DashboardModel) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Cyclotopus Deck"))
	b.WriteString("\n\n")

	tab1 := "[1] Agentes"
	tab2 := fmt.Sprintf("[2] Sessões Ativas (%d)", len(m.sessions))
	if m.activeTab == 0 {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, activeTabStyle.Render(tab1), " ", inactiveTabStyle.Render(tab2)))
	} else {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, inactiveTabStyle.Render(tab1), " ", activeTabStyle.Render(tab2)))
	}
	b.WriteString("\n\n")

	if m.activeTab == 0 {
		for i, it := range m.adapters {
			prefix := "  "
			if i == m.cursor {
				prefix = "> "
			}
			badge := missingStyle.Render("[NOT FOUND]")
			if it.installed {
				badge = installedStyle.Render("[INSTALLED]")
			}
			line := fmt.Sprintf("%s%-14s (%s) %s", prefix, it.adapter.Agent.ID, it.adapter.Agent.Name, badge)
			if i == m.cursor {
				line = selectedStyle.Render(line)
			}
			b.WriteString(line + "\n")
		}
	} else {
		if len(m.sessions) == 0 {
			b.WriteString(missingStyle.Render("  (nenhuma sessão ag- ativa)") + "\n")
		} else {
			for i, s := range m.sessions {
				prefix := "  "
				if i == m.cursor {
					prefix = "> "
				}
				line := fmt.Sprintf("%s%s", prefix, sessionStyle.Render(s))
				if i == m.cursor {
					line = selectedStyle.Render(line)
				}
				b.WriteString(line + "\n")
			}
		}
	}

	if m.statusMsg != "" {
		b.WriteString(statusStyle.Render("Status: "+m.statusMsg) + "\n")
	}

	b.WriteString("\n")
	footer := "Tab/1/2 abas • ↑/↓ navegar • Enter abrir/conectar • x encerrar • r atualizar • q sair"
	if m.width > 4 && len(footer) > m.width-2 {
		footer = footer[:m.width-2]
	}
	b.WriteString(footerStyle.Render(footer))
	b.WriteString("\n")

	return b.String()
}

// Run starts the interactive Bubble Tea dashboard.
func Run(adaptersDir string) error {
	p := tea.NewProgram(NewDashboard(adaptersDir), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
