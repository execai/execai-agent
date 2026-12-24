package llm

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/velesbsdllc/agent-vbai/internal/i18n"
	"github.com/velesbsdllc/agent-vbai/internal/version"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Model is a simplified record from /billing-vbai/models_public.
// Matches what the frontend maps in utils/models/ModelsProvider.tsx.
type Model struct {
	ID          string `json:"id"`       // model_name
	Provider    string `json:"provider"` // openai / anthropic / alibaba / deepinfra / ...
	Name        string `json:"name"`     // display name
	Description string `json:"description"`
	Tier        string `json:"tier"` // flagship / standard / lite
	IsPrimary   bool   `json:"is_primary"`
	HasTools    bool   `json:"supports_tools"`
	// InputCents, OutputCents — the list price, US cents per million tokens;
	// 0 when the catalog does not say. Only a safeguard for picking a
	// successor (successor.go), never a bill.
	InputCents  int64 `json:"input_usd_per_mln_cents,omitempty"`
	OutputCents int64 `json:"output_usd_per_mln_cents,omitempty"`
}

// rawModel is what billing-vbai actually returns. Fields may come in snake_case or PascalCase
// (the Go service marshals PascalCase, but in /models_public fields are normalized to snake_case).
type rawModel struct {
	ID             string `json:"id"`         // new catalog R4: id instead of model_name
	ModelName      string `json:"model_name"` // legacy R2/R3 billing
	Provider       string `json:"provider"`
	ProviderName   string `json:"provider_name"`
	DisplayName    string `json:"display_name"` // new catalog
	NameField      string `json:"name"`         // legacy
	Description    string `json:"description"`
	ModelTier      string `json:"model_tier"`
	IsPrimary      *bool  `json:"is_primary"`
	IsPrimaryAlt   *bool  `json:"isPrimary"`
	ShowInPicker   *bool  `json:"show_in_picker"`
	SupportsTools  *bool  `json:"supportsTools"`
	SupportsTools2 *bool  `json:"supports_tools"` // snake_case in the new catalog
	InputCents     int64  `json:"input_usd_per_mln_cents"`
	OutputCents    int64  `json:"output_usd_per_mln_cents"`
}

// FetchModels — GET /billing-vbai/models_public, JWT in Authorization Bearer.
func FetchModels(ctx context.Context, apiBase, token string) ([]Model, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/billing-vbai/models_public", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	cli := &http.Client{Timeout: 15 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, unauthorized(i18n.T("llm.models.unauthorized"))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(i18n.Tf("llm.models.status", resp.StatusCode, truncate(string(body), 300)))
	}

	var raw []rawModel
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, errors.New(i18n.Tf("llm.models.notJSON", truncate(string(body), 300)))
	}

	out := make([]Model, 0, len(raw))
	for _, r := range raw {
		// Skip those explicitly hidden from the picker (as the frontend does).
		if r.ShowInPicker != nil && !*r.ShowInPicker {
			continue
		}
		id := strings.TrimSpace(r.ID)
		if id == "" {
			id = strings.TrimSpace(r.ModelName)
		}
		if id == "" {
			continue
		}
		prov := strings.TrimSpace(r.Provider)
		if prov == "" {
			prov = strings.TrimSpace(r.ProviderName)
		}
		if prov == "" {
			continue
		}
		name := strings.TrimSpace(r.DisplayName)
		if name == "" {
			name = strings.TrimSpace(r.NameField)
		}
		if name == "" {
			name = id
		}
		isPrimary := false
		if r.IsPrimary != nil {
			isPrimary = *r.IsPrimary
		} else if r.IsPrimaryAlt != nil {
			isPrimary = *r.IsPrimaryAlt
		}
		hasTools := true
		if r.SupportsTools != nil {
			hasTools = *r.SupportsTools
		} else if r.SupportsTools2 != nil {
			hasTools = *r.SupportsTools2
		}
		tier := strings.TrimSpace(r.ModelTier)
		if tier == "" {
			tier = "standard"
		}
		out = append(out, Model{
			ID:          id,
			Provider:    prov,
			Name:        name,
			Description: r.Description,
			Tier:        tier,
			IsPrimary:   isPrimary,
			HasTools:    hasTools,
			InputCents:  r.InputCents,
			OutputCents: r.OutputCents,
		})
	}

	// Sorting: primary first (by provider/id), then the rest (by provider/id) — like the frontend,
	// plus primary at the top for list convenience.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsPrimary != out[j].IsPrimary {
			return out[i].IsPrimary
		}
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// defaultModelID — the ExecAI catalog model an agent starts on when the
// person has not chosen one.
const defaultModelID = "glm-5.3-flash"

// PickDefault selects the default model — for a computer with no model
// saved, or when the saved one is gone with no model of its line left
// (Resolve; a gone model's successor comes first). Matches the web frontend logic
// (execaiui-vbai/src/utils/models/ModelsProvider.tsx pickDefaultModel):
//  1. if pinnedID is set and present in the list — take it
//  2. GLM 5.3 Flash, the same default as in the web chat
//  3. is_primary
//  4. the first one
//
// The default is a cheap model on purpose: an agent resends the whole
// conversation on every step, and on a flagship nobody chose that empties
// the balance fast. Whoever needs a stronger model picks it.
func PickDefault(models []Model, pinnedID string) *Model {
	if len(models) == 0 {
		return nil
	}
	if pinnedID != "" {
		for i := range models {
			if models[i].ID == pinnedID {
				return &models[i]
			}
		}
	}
	for i := range models {
		if strings.EqualFold(models[i].ID, defaultModelID) {
			return &models[i]
		}
	}
	for i := range models {
		if models[i].IsPrimary {
			return &models[i]
		}
	}
	return &models[0]
}
