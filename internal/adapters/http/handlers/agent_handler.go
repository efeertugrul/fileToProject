package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/efeertugrul/fileToProject/internal/core/ports"
	"github.com/efeertugrul/fileToProject/internal/core/usecases"
)

type AgentHandler struct {
	agentUsecase *usecases.AgentUsecase
	auditLogger  ports.AuditLogger
}

type planRequest struct {
	TreeText      string `json:"tree_text"`
	OutputRelPath string `json:"output_rel_path"`
}

type executeRequest struct {
	PlanID  string `json:"plan_id"`
	Confirm bool   `json:"confirm"`
}

func NewAgentHandler(agentUsecase *usecases.AgentUsecase, auditLogger ports.AuditLogger) *AgentHandler {
	return &AgentHandler{
		agentUsecase: agentUsecase,
		auditLogger:  auditLogger,
	}
}

func (h *AgentHandler) DryRun(w http.ResponseWriter, r *http.Request) {
	var req planRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	plan, err := h.agentUsecase.CreatePlan(req.TreeText, req.OutputRelPath, true)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (h *AgentHandler) Plan(w http.ResponseWriter, r *http.Request) {
	var req planRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	plan, err := h.agentUsecase.CreatePlan(req.TreeText, req.OutputRelPath, false)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"plan_id": plan.ID,
		"summary": plan.Summary,
		"actions": plan.Actions,
		"dry_run": plan.DryRun,
		"created": plan.CreatedAt,
	})
}

func (h *AgentHandler) Execute(w http.ResponseWriter, r *http.Request) {
	var req executeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !req.Confirm {
		writeError(w, http.StatusBadRequest, "confirm=true is required")
		return
	}

	result, err := h.agentUsecase.ApplyPlan(req.PlanID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AgentHandler) Status(w http.ResponseWriter, r *http.Request) {
	planID := strings.TrimPrefix(r.URL.Path, "/agent/v1/status/")
	plan, status, ok := h.agentUsecase.GetPlan(planID)
	if !ok {
		writeError(w, http.StatusNotFound, "plan not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"plan":   plan,
		"status": status,
	})
}

func (h *AgentHandler) Audit(w http.ResponseWriter, r *http.Request) {
	planID := strings.TrimPrefix(r.URL.Path, "/agent/v1/operations/")
	planID = strings.TrimSuffix(planID, "/audit")
	planID = strings.Trim(planID, "/")
	if planID == "" {
		writeError(w, http.StatusBadRequest, "operation id is required")
		return
	}

	events, err := h.auditLogger.ListByPlan(planID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"plan_id": planID,
		"events":  events,
	})
}
