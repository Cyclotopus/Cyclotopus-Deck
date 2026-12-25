package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// SkillPreset defines a reusable development role injected into agent prompts.
type SkillPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
}

var defaultSkills = []SkillPreset{
	{
		ID:          "software-engineer",
		Name:        "Engenheiro de Software",
		Description: "Projeta a arquitetura, cria arquivos e implementa código limpo com testes.",
		Prompt:      "Você é um Engenheiro de Software Sênior. Implemente a tarefa solicitada diretamente no diretório de trabalho, criando os arquivos necessários com código limpo, modular e bem tratado. Ao finalizar, resuma exatamente os arquivos criados/alterados e como validar.",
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
		ID:          "devops",
		Name:        "DevOps / Release",
		Description: "Configura build, scripts, CI/CD, Docker e documentação de deploy.",
		Prompt:      "Você é um Engenheiro DevOps. Prepare ou valide os scripts de build, execução, variáveis de ambiente e documentação operacional do projeto no diretório atual.",
	},
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, defaultSkills)
}

type pipelineStepReq struct {
	AgentID string `json:"agent_id"`
	SkillID string `json:"skill_id"`
}

type pipelineStepResult struct {
	Step    int    `json:"step"`
	AgentID string `json:"agent_id"`
	SkillID string `json:"skill_id"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

func (s *Server) handlePipeline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Workdir string            `json:"workdir"`
		Task    string            `json:"task"`
		Steps   []pipelineStepReq `json:"steps"`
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

	skillMap := make(map[string]SkillPreset, len(defaultSkills))
	for _, sk := range defaultSkills {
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
		prompt.WriteString("[DIRETÓRIO DE TRABALHO]\n")
		prompt.WriteString(wd)
		prompt.WriteString("\n\n[TAREFA ORIGINAL]\n")
		prompt.WriteString(task)
		if historyCtx.Len() > 0 {
			prompt.WriteString("\n\n[RESULTADO DAS ETAPAS ANTERIORES]\n")
			prompt.WriteString(historyCtx.String())
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		out, err := s.runHeadlessChat(ctx, st.AgentID, wd, prompt.String())
		cancel()

		res := pipelineStepResult{
			Step:    idx + 1,
			AgentID: st.AgentID,
			SkillID: st.SkillID,
			Output:  out,
		}
		if err != nil {
			res.Error = err.Error()
			results = append(results, res)
			s.broadcastJSON("pipeline_step", res)
			break
		}
		results = append(results, res)
		s.broadcastJSON("pipeline_step", res)

		fmt.Fprintf(&historyCtx, "--- Etapa %d (%s como %s) ---\n%s\n\n", idx+1, st.AgentID, sk.Name, out)
	}

	writeJSON(w, http.StatusOK, map[string]any{"steps": results})
}

func (s *Server) broadcastJSON(event string, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.broadcast(event + ":" + string(b))
}
