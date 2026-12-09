// upupa_backend/internal/features/collections/batch.go
package collections

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"upupa_backend/internal/features/realtime"
	"upupa_backend/pkg/models"

	"github.com/go-chi/chi/v5"
)

const maxBatchOperations = 100

type BatchActionType string

const (
	BatchActionCreate BatchActionType = "create"
	BatchActionUpdate BatchActionType = "update"
	BatchActionDelete BatchActionType = "delete"
)

type BatchOperation struct {
	Action BatchActionType        `json:"action"`
	ID     string                 `json:"id,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

type BatchRequest struct {
	Atomic     bool             `json:"atomic,omitempty"`
	Operations []BatchOperation `json:"operations"`
}

type BatchItemResult struct {
	Index   int             `json:"index"`
	Action  BatchActionType `json:"action"`
	ID      string          `json:"id,omitempty"`
	Success bool            `json:"success"`
	Error   string          `json:"error,omitempty"`
	Record  *models.Record  `json:"record,omitempty"`
}

type BatchResponse struct {
	Atomic    bool              `json:"atomic"`
	Total     int               `json:"total"`
	Succeeded int               `json:"succeeded"`
	Failed    int               `json:"failed"`
	Results   []BatchItemResult `json:"results"`
}

func (h *Handler) BatchRecordsHandler(w http.ResponseWriter, r *http.Request) {
	collectionName := chi.URLParam(r, "name")

	col, err := h.Collections.GetByName(collectionName)
	if err != nil {
		if err == sql.ErrNoRows {
			h.respondWithError(w, http.StatusNotFound, "Collection not found")
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "Failed to retrieve collection")
		return
	}

	if err := EnsureWritableCollection(*col); err != nil {
		h.respondWithError(w, http.StatusForbidden, err.Error())
		return
	}

	var req BatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid batch request payload")
		return
	}

	if len(req.Operations) == 0 {
		h.respondWithError(w, http.StatusBadRequest, "Operations list cannot be empty")
		return
	}

	if len(req.Operations) > maxBatchOperations {
		h.respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Batch size exceeds maximum of %d operations", maxBatchOperations))
		return
	}

	authHeader := r.Header.Get("Authorization")
	isAuthenticated := authHeader != "" && strings.HasPrefix(authHeader, "Bearer ")

	// در صورت atomic بودن، ابتدا تمام عملیات‌ها را اعتبارسنجی می‌کنیم تا خطاهای اولیه سریع شناسایی شوند
	if req.Atomic {
		for i, op := range req.Operations {
			if err := h.validateSingleBatchOp(*col, op, isAuthenticated); err != nil {
				h.respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Operation #%d invalid: %s", i, err.Error()))
				return
			}
		}
	}

	results := make([]BatchItemResult, 0, len(req.Operations))
	succeededCount := 0
	failedCount := 0

	for i, op := range req.Operations {
		res := h.executeSingleBatchOp(*col, i, op, isAuthenticated)
		results = append(results, res)
		if res.Success {
			succeededCount++
		} else {
			failedCount++
		}
	}

	resp := BatchResponse{
		Atomic:    req.Atomic,
		Total:     len(req.Operations),
		Succeeded: succeededCount,
		Failed:    failedCount,
		Results:   results,
	}

	statusCode := http.StatusOK
	if failedCount > 0 && succeededCount == 0 {
		statusCode = http.StatusBadRequest
	} else if failedCount > 0 {
		statusCode = http.StatusMultiStatus
	}

	h.respondWithJSON(w, statusCode, resp)
}

func (h *Handler) validateSingleBatchOp(col models.Collection, op BatchOperation, isAuthenticated bool) error {
	switch op.Action {
	case BatchActionCreate:
		if ruleErr := CheckCollectionRule(col, "create", isAuthenticated); ruleErr != nil {
			return ruleErr
		}
		if op.Data == nil {
			return fmt.Errorf("data is required for create action")
		}
		return h.validateRecordData(col, op.Data, "")

	case BatchActionUpdate:
		if ruleErr := CheckCollectionRule(col, "update", isAuthenticated); ruleErr != nil {
			return ruleErr
		}
		if strings.TrimSpace(op.ID) == "" {
			return fmt.Errorf("id is required for update action")
		}
		existing, err := h.Records.GetByID(col.ID, op.ID)
		if err != nil {
			return fmt.Errorf("record '%s' not found", op.ID)
		}
		merged := make(map[string]interface{}, len(existing.Data)+len(op.Data))
		for k, v := range existing.Data {
			merged[k] = v
		}
		for k, v := range op.Data {
			merged[k] = v
		}
		return h.validateRecordData(col, merged, existing.ID)

	case BatchActionDelete:
		if ruleErr := CheckCollectionRule(col, "delete", isAuthenticated); ruleErr != nil {
			return ruleErr
		}
		if strings.TrimSpace(op.ID) == "" {
			return fmt.Errorf("id is required for delete action")
		}
		if _, err := h.Records.GetByID(col.ID, op.ID); err != nil {
			return fmt.Errorf("record '%s' not found", op.ID)
		}
		return nil

	default:
		return fmt.Errorf("unsupported batch action '%s'", op.Action)
	}
}

func (h *Handler) executeSingleBatchOp(col models.Collection, index int, op BatchOperation, isAuthenticated bool) BatchItemResult {
	baseResult := BatchItemResult{
		Index:  index,
		Action: op.Action,
		ID:     op.ID,
	}

	if err := h.validateSingleBatchOp(col, op, isAuthenticated); err != nil {
		baseResult.Error = err.Error()
		return baseResult
	}

	switch op.Action {
	case BatchActionCreate:
		now := time.Now()
		rec := models.Record{
			ID:           models.NewID(),
			CollectionID: col.ID,
			Created:      now,
			Updated:      now,
			Data:         op.Data,
		}
		created, err := h.Records.CreateRecord(rec)
		if err != nil {
			baseResult.Error = fmt.Sprintf("failed to create record: %v", err)
			return baseResult
		}
		realtime.GlobalHub.Broadcast("create", col.Name, created)
		baseResult.ID = created.ID
		baseResult.Success = true
		baseResult.Record = created
		return baseResult

	case BatchActionUpdate:
		existing, err := h.Records.GetByID(col.ID, op.ID)
		if err != nil {
			baseResult.Error = fmt.Sprintf("record '%s' not found", op.ID)
			return baseResult
		}
		for k, v := range op.Data {
			existing.Data[k] = v
		}
		existing.Updated = time.Now()
		if err := h.Records.Update(*existing); err != nil {
			baseResult.Error = fmt.Sprintf("failed to update record '%s': %v", op.ID, err)
			return baseResult
		}
		updated, _ := h.Records.GetByID(col.ID, op.ID)
		realtime.GlobalHub.Broadcast("update", col.Name, updated)
		baseResult.Success = true
		baseResult.Record = updated
		return baseResult

	case BatchActionDelete:
		if err := h.Records.DeleteRecord(col.ID, op.ID); err != nil {
			baseResult.Error = fmt.Sprintf("failed to delete record '%s': %v", op.ID, err)
			return baseResult
		}
		realtime.GlobalHub.Broadcast("delete", col.Name, map[string]string{"id": op.ID})
		baseResult.Success = true
		return baseResult

	default:
		baseResult.Error = fmt.Sprintf("unsupported batch action '%s'", op.Action)
		return baseResult
	}
}
