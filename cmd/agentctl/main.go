// Command agentctl is the terminal-only companion to the Cyclotopus
// Deck Web Cockpit: an interactive TUI plus scan/sessions/start/attach/
// kill subcommands over tmux.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	agentroom "agent-room"
	"agent-room/internal/adapter"
	"agent-room/internal/mux"
	"agent-room/internal/tui"
)

// Version and BuildDate are injected at build time via -ldflags
// (see makefile). They default to a development build.
var (
	Version   = "dev"
	BuildDate = ""
)

func main() {
	adaptersDir := flag.String("adapters", "adapters", "path to the .toml adapters directory (embedded assets if missing)")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		if err := tui.Run(*adaptersDir); err != nil {
			fatal(err)
		}
		return
	}

	var err error
	switch args[0] {
	case "scan":
		err = runScan(*adaptersDir)
	case "sessions":
		err = runSessions()
	case "start":
		err = runStart(*adaptersDir, args[1:])
	case "attach":
		err = runAttach(args[1:])
	case "kill":
		err = runKill(args[1:])
	case "version", "-version", "--version":
		if BuildDate != "" {
			fmt.Printf("agentctl %s (%s)\n", Version, BuildDate)
		} else {
			fmt.Printf("agentctl %s\n", Version)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "agentctl: subcomando desconhecido %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fatal(err)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `Uso: agentctl [-adapters <dir>] [subcomando]

Sem subcomando, abre a TUI interativa no terminal.

Subcomandos:
  scan                 lista quais agentes dos adapters estão instalados no PATH
  sessions             lista as sessões tmux vivas com prefixo ag-
  start <agente> [dir] cria uma sessão tmux ag-{repo}-{agente} rodando o agente
  attach <sessão>      conecta o terminal a uma sessão existente
  kill <sessão>        encerra uma sessão
  version              mostra a versão
`)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "agentctl: %v\n", err)
	os.Exit(1)
}

func loadAdapters(dir string) ([]*adapter.Adapter, error) {
	if _, err := os.Stat(dir); err == nil {
		return adapter.LoadDir(dir)
	}
	sub, err := fs.Sub(agentroom.EmbeddedAssets, "adapters")
	if err != nil {
		return nil, err
	}
	return adapter.LoadFS(sub)
}

func runScan(dir string) error {
	adapters, err := loadAdapters(dir)
	if err != nil {
		return err
	}
	for _, res := range adapter.Detect(adapters) {
		status := "não encontrado"
		if res.Installed {
			status = res.BinaryPath
		}
		fmt.Printf("@%-16s %-24s %s\n", res.Adapter.Agent.ID, res.Adapter.Agent.Name, status)
	}
	return nil
}

func runSessions() error {
	sessions, err := mux.ListSessions()
	if err != nil {
		return err
	}
	if len(sessions) == 0 {
		fmt.Println("nenhuma sessão ag- ativa")
		return nil
	}
	for _, s := range sessions {
		fmt.Println(s)
	}
	return nil
}

func runStart(dir string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("uso: agentctl start <agente> [diretório]")
	}
	agentID := strings.TrimPrefix(args[0], "@")
	workdir := ""
	if len(args) > 1 {
		workdir = args[1]
	}
	if workdir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		workdir = wd
	}
	abs, err := filepath.Abs(workdir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(abs); err != nil {
		return fmt.Errorf("diretório %q: %w", abs, err)
	} else if !st.IsDir() {
		return fmt.Errorf("o caminho não é um diretório: %q", abs)
	}

	adapters, err := loadAdapters(dir)
	if err != nil {
		return err
	}
	var target *adapter.Adapter
	for _, a := range adapters {
		if a.Agent.ID == agentID {
			target = a
			break
		}
	}
	if target == nil {
		return fmt.Errorf("adapter %q não encontrado (rode 'agentctl scan' para listar)", agentID)
	}

	command := strings.Join(append([]string{target.Agent.Binary}, target.Agent.Args...), " ")
	name, err := mux.CreateSession(filepath.Base(abs), target.Agent.ID, abs, command)
	if err != nil {
		return err
	}
	fmt.Printf("sessão %s criada; conecte com: agentctl attach %s\n", name, name)
	return nil
}

func runAttach(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("uso: agentctl attach <sessão>")
	}
	return mux.AttachSession(args[0])
}

func runKill(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("uso: agentctl kill <sessão>")
	}
	if err := mux.KillSession(args[0]); err != nil {
		return err
	}
	fmt.Printf("sessão %s encerrada\n", args[0])
	return nil
}
