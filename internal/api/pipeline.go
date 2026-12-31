package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// SkillPreset defines a reusable development role injected into agent prompts.
type SkillPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Builtin     bool   `json:"builtin,omitempty"`
	Modified    bool   `json:"modified,omitempty"`
}

var defaultSkills = []SkillPreset{
	{
		ID:          "software-engineer",
		Name:        "Engenheiro de Software",
		Description: "Projeta a arquitetura, cria arquivos e implementa código limpo com testes.",
		Prompt:      "Você é um Engenheiro de Software Sênior. Implemente a tarefa solicitada diretamente no diretório de trabalho, criando os arquivos necessários com código limpo, modular e bem tratado. Ao finalizar, resuma exatamente os arquivos criados/alterados e como validar.",
	},
	{
		ID:          "mcp-operator",
		Name:        "Operador MCP",
		Description: "Usa os MCPs configurados neste agente para executar a ação no serviço (banco, deploy, API), não só gerar arquivo.",
		Prompt:      "Você é o Operador MCP desta etapa. Use os servidores MCP configurados neste agente para executar de verdade a ação pedida no serviço externo (por exemplo aplicar uma migration no banco via MCP do Supabase), em vez de apenas gerar arquivos ou instruções manuais. Antes de executar, confirme o que será feito; depois, reporte exatamente o que foi executado e o resultado. Se o MCP necessário não estiver configurado neste agente, diga isso claramente e qual MCP falta, sem fingir que executou.",
	},
	{
		ID:          "cto",
		Name:        "CTO / Arquiteto",
		Description: "Avalia alinhamento de negócio, arquitetura, riscos, segurança e escala.",
		Prompt:      "Você é o CTO / Arquiteto do projeto. Analise o trabalho realizado até aqui considerando regras de negócio, arquitetura, segurança e manutenibilidade. Aponte melhorias críticas ou aprove com recomendações objetivas.",
	},
	{
		ID:          "qa-tester",
		Name:        "QA / Tester",
		Description: "Escreve e executa testes, valida casos de borda e verifica build/lint.",
		Prompt:      "Você é o Engenheiro de QA / Tester. Verifique o projeto e as alterações anteriores: rode ou crie testes, valide casos de borda, checagens de build/lint e reporte exatamente o que passou e o que falhou.",
	},
	{
		ID:          "code-reviewer",
		Name:        "Code Reviewer",
		Description: "Revisa qualidade de código, duplicação, legibilidade e tratamento de erros.",
		Prompt:      "Você é um Code Reviewer rigoroso. Revise os arquivos do projeto buscando bugs, lógica duplicada, falhas de tratamento de erro e oportunidades de simplificação, corrigindo ou listando ações concretas.",
	},
	{
		ID:          "project-structure",
		Name:        "Organizador de Pastas & Assets",
		Description: "Verifica e organiza estrutura de diretórios (assets, js, css, images, files).",
		Prompt:      "Você é um especialista em organização de projetos. Verifique a estrutura de pastas e arquivos no diretório de trabalho (como assets, js, css, images, files), garantindo nomes limpos, sem arquivos soltos ou duplicados.",
	},
	{
		ID:          "changelog-semver",
		Name:        "Verificador de CHANGELOG & SemVer",
		Description: "Valida ou atualiza CHANGELOG.md seguindo Semantic Versioning.",
		Prompt:      "Verifique se o projeto possui CHANGELOG.md atualizado seguindo Semantic Versioning (MAJOR.MINOR.PATCH) e Keep a Changelog, documentando as mudanças recentes de forma clara.",
	},
	{
		ID:          "security-audit",
		Name:        "Auditor de Segurança",
		Description: "Procura credenciais expostas, XSS, injeção de comandos e falhas de permissão.",
		Prompt:      "Você é um Auditor de Segurança. Inspecione o código no diretório de trabalho em busca de chaves/segredos expostos, XSS, command injection, path traversal e validações ausentes, reportando e corrigindo riscos.",
	},
	{
		ID:          "docs-readme",
		Name:        "Documentação & README",
		Description: "Cria ou atualiza README.md com instruções claras de uso e instalação.",
		Prompt:      "Você é um Technical Writer. Crie ou atualize o README.md do projeto no diretório de trabalho com descrição clara, pré-requisitos, comandos de execução e exemplos de uso.",
	},
	{
		ID:          "devops",
		Name:        "DevOps / Release",
		Description: "Configura build, scripts, CI/CD, Docker e documentação de deploy.",
		Prompt:      "Você é um Engenheiro DevOps. Prepare ou valide os scripts de build, execução, variáveis de ambiente e documentação operacional do projeto no diretório atual.",
	},
	{
		ID:          "dev",
		Name:        "Dev",
		Description: "Dev padrão para tarefas rápidas e diretas, sem cerimônia.",
		Prompt:      "Você é um desenvolvedor prático. Execute a tarefa pedida de forma direta e rápida no diretório atual, código simples e funcionando, sem arquitetura exagerada. Entregue pronto e diga em poucas linhas o que fez.",
	},
	{
		ID:          "frontend",
		Name:        "Frontend / UI",
		Description: "Telas, componentes, formulários e páginas bonitas e responsivas.",
		Prompt:      "Você é um desenvolvedor frontend. Construa a interface pedida no diretório atual, responsiva, acessível e visualmente cuidada, seguindo o design existente do projeto.",
	},
	{
		ID:          "bugfix",
		Name:        "Correção de Bug",
		Description: "Investiga a causa, corrige o mínimo e prova com teste.",
		Prompt:      "Você é um desenvolvedor focado em correção. Reproduza o problema, encontre a causa raiz, corrija o mínimo necessário no diretório atual e prove com teste ou execução.",
	},
	{
		ID:          "data-sql",
		Name:        "Dados / SQL",
		Description: "Consultas, modelagem, migrações e relatórios de dados.",
		Prompt:      "Você é um especialista em dados. Modele, consulte ou migre conforme o pedido no diretório atual, com SQL seguro e explicação curta do resultado.",
	},
}

func (s *Server) skillsPath() string {
	return filepath.Join(filepath.Dir(s.historyPath), "skills.json")
}

func (s *Server) loadAllSkills() []SkillPreset {
	customMap := make(map[string]SkillPreset)
	if data, err := os.ReadFile(s.skillsPath()); err == nil {
		var list []SkillPreset
		if json.Unmarshal(data, &list) == nil {
			for _, sk := range list {
				customMap[sk.ID] = sk
			}
		}
	}
	out := make([]SkillPreset, 0, len(defaultSkills)+len(customMap))
	seen := make(map[string]bool)
	for _, def := range defaultSkills {
		seen[def.ID] = true
		if ov, ok := customMap[def.ID]; ok {
			ov.Builtin = true
			ov.Modified = true
			out = append(out, ov)
		} else {
			def.Builtin = true
			out = append(out, def)
		}
	}
	for _, sk := range customMap {
		if !seen[sk.ID] {
			sk.Builtin = false
			out = append(out, sk)
		}
	}
	return out
}

func (s *Server) saveCustomSkills(list []SkillPreset) error {
	_ = os.MkdirAll(filepath.Dir(s.skillsPath()), 0o755)
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.skillsPath(), data, 0o644)
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.loadAllSkills())
	case http.MethodPost:
		var req SkillPreset
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.Prompt = strings.TrimSpace(req.Prompt)
		if req.Name == "" || req.Prompt == "" {
			http.Error(w, "nome e prompt são obrigatórios", http.StatusBadRequest)
			return
		}
		if req.ID == "" {
			req.ID = strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
		}
		var custom []SkillPreset
		if data, err := os.ReadFile(s.skillsPath()); err == nil {
			_ = json.Unmarshal(data, &custom)
		}
		updated := false
		for i := range custom {
			if custom[i].ID == req.ID {
				custom[i] = req
				updated = true
				break
			}
		}
		if !updated {
			custom = append(custom, req)
		}
		if err := s.saveCustomSkills(custom); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, s.loadAllSkills())
	case http.MethodDelete:
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			http.Error(w, "id obrigatório", http.StatusBadRequest)
			return
		}
		var custom []SkillPreset
		if data, err := os.ReadFile(s.skillsPath()); err == nil {
			_ = json.Unmarshal(data, &custom)
		}
		filtered := make([]SkillPreset, 0, len(custom))
		for _, sk := range custom {
			if sk.ID != id {
				filtered = append(filtered, sk)
			}
		}
		if err := s.saveCustomSkills(filtered); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, s.loadAllSkills())
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type pipelineStepReq struct {
	AgentID string `json:"agent_id"`
	SkillID string `json:"skill_id"`
}

type pipelineStepResult struct {
	Step       int    `json:"step"`
	AgentID    string `json:"agent_id"`
	SkillID    string `json:"skill_id"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
	Status     string `json:"status,omitempty"` // running, done, failed
	DurationMs int64  `json:"duration_ms,omitempty"`
}

func (s *Server) handlePipeline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Workdir    string            `json:"workdir"`
		Task       string            `json:"task"`
		Steps      []pipelineStepReq `json:"steps"`
		Autonomous bool              `json:"autonomous"`
		// ContinueOnError keeps the flow going when a step fails (for
		// example an agent out of credit): the failure is recorded in the
		// history the next steps receive, instead of stopping everything.
		ContinueOnError bool `json:"continue_on_error"`
		Worktree        bool `json:"worktree"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	task := strings.TrimSpace(req.Task)
	if task == "" {
		http.Error(w, "tarefa vazia", http.StatusBadRequest)
		return
	}
	if len(req.Steps) == 0 {
		http.Error(w, "adicione pelo menos 1 etapa no fluxo", http.StatusBadRequest)
		return
	}
	wd := strings.Trim(req.Workdir, "\r\n")
	if req.Worktree && wd != "" {
		branch := fmt.Sprintf("cyclotopus/flow-%d", time.Now().Unix())
		dest := wd + "-worktree-" + fmt.Sprint(time.Now().Unix())
		cmd := exec.Command("git", "-C", wd, "worktree", "add", "-b", branch, dest)
		if out, err := cmd.CombinedOutput(); err != nil {
			http.Error(w, "worktree: "+strings.TrimSpace(string(out)), http.StatusBadRequest)
			return
		}
		wd = dest
	}
	if wd != "" {
		st, err := os.Stat(wd)
		if err != nil {
			http.Error(w, fmt.Sprintf("erro ao acessar diretório %q: %v", wd, err), http.StatusBadRequest)
			return
		}
		if !st.IsDir() {
			http.Error(w, fmt.Sprintf("o caminho não é um diretório: %q", wd), http.StatusBadRequest)
			return
		}
	}

	if wd == "" {
		wd, _ = os.Getwd()
	}

	allSkills := s.loadAllSkills()
	skillMap := make(map[string]SkillPreset, len(allSkills))
	for _, sk := range allSkills {
		skillMap[sk.ID] = sk
	}

	results := make([]pipelineStepResult, 0, len(req.Steps))
	var historyCtx strings.Builder

	for idx, st := range req.Steps {
		sk := skillMap[st.SkillID]
		var prompt strings.Builder
		if sk.Prompt != "" {
			prompt.WriteString("[PAPEL / SKILL: ")
			prompt.WriteString(sk.Name)
			prompt.WriteString("]\n")
			prompt.WriteString(sk.Prompt)
			prompt.WriteString("\n\n")
		}
		if stack := stackForPath(wd); stack != "" {
			prompt.WriteString("[STACK DO PROJETO]\nA equipe inteira é especialista nesta stack: ")
			prompt.WriteString(stack)
			prompt.WriteString(". Responda e decida como especialista dela.\n\n")
		}
		prompt.WriteString("[DIRETÓRIO DE TRABALHO]\n")
		prompt.WriteString(wd)
		prompt.WriteString("\n\n[TAREFA ORIGINAL]\n")
		prompt.WriteString(task)
		if historyCtx.Len() > 0 {
			prompt.WriteString("\n\n[RESULTADO DAS ETAPAS ANTERIORES]\n")
			prompt.WriteString(historyCtx.String())
		}

		s.broadcastJSON("pipeline_step", pipelineStepResult{
			Step: idx + 1, AgentID: st.AgentID, SkillID: st.SkillID, Status: "running",
		})
		started := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		out, err := s.runHeadlessChat(ctx, st.AgentID, wd, prompt.String(), req.Autonomous)
		cancel()

		res := pipelineStepResult{
			Step:       idx + 1,
			AgentID:    st.AgentID,
			SkillID:    st.SkillID,
			Output:     out,
			Status:     "done",
			DurationMs: time.Since(started).Milliseconds(),
		}
		if err != nil {
			res.Status = "failed"
			res.Error = friendlyAgentError(err.Error())
			results = append(results, res)
			s.broadcastJSON("pipeline_step", res)
			if !req.ContinueOnError {
				break
			}
			fmt.Fprintf(&historyCtx, "--- Etapa %d (%s como %s) FALHOU ---\n%s\n\n", idx+1, st.AgentID, sk.Name, res.Error)
			continue
		}
		results = append(results, res)
		s.broadcastJSON("pipeline_step", res)

		fmt.Fprintf(&historyCtx, "--- Etapa %d (%s como %s) ---\n%s\n\n", idx+1, st.AgentID, sk.Name, out)
	}

	totalMs := int64(0)
	agents := map[string]bool{}
	for _, r := range results {
		totalMs += r.DurationMs
		agents[r.AgentID] = true
	}
	failed := 0
	for _, r := range results {
		if r.Error != "" {
			failed++
		}
	}
	s.recordFlowRun(wd, req.Task, totalMs, len(agents), failed, results)
	writeJSON(w, http.StatusOK, map[string]any{
		"steps": results, "total_ms": totalMs, "agents": len(agents),
	})
}

func (s *Server) broadcastJSON(event string, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.broadcast(event + ":" + string(b))
}

// friendlyAgentError adds a plain-language next step for the failures users
// actually hit, keeping the agent's original message after it.
func friendlyAgentError(msg string) string {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "key limit exceeded"):
		return "A chave de API deste agente está com limite zerado ou estourado no provedor. Aumente ou remova o limite da chave (o link vem no erro abaixo), troque o modelo/agente desta etapa, ou ligue \"Continuar se etapa falhar\" para o fluxo seguir sem ela.\n\n" + msg
	case strings.Contains(lower, "rate limit") || strings.Contains(lower, "429"):
		return "O provedor limitou as chamadas deste agente agora. Espere um pouco, troque o agente da etapa, ou ligue \"Continuar se etapa falhar\".\n\n" + msg
	case strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "context deadline"):
		return "A etapa passou do tempo limite de 5 minutos e foi interrompida. O agente pode ter travado, a pasta do projeto pode ter sido movida ou excluída durante a execução, ou a tarefa é grande demais para uma etapa. Confira a pasta, divida a tarefa ou rode de novo.\n\n" + msg
	case strings.Contains(lower, "não está acessível"):
		return msg
	case strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") || strings.Contains(lower, "invalid api key"):
		return "O agente não está autenticado ou a chave é inválida. Faça login no CLI dele ou confira a chave, depois rode de novo.\n\n" + msg
	}
	return msg
}
