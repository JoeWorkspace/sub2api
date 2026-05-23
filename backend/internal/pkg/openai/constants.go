// Package openai provides helpers and types for OpenAI API integration.
package openai

import (
	_ "embed"
	"strings"
)

// Model represents an OpenAI model
type Model struct {
	ID          string `json:"id"`
	Object      string `json:"object"`
	Created     int64  `json:"created"`
	OwnedBy     string `json:"owned_by"`
	Type        string `json:"type"`
	DisplayName string `json:"display_name"`
}

// DefaultModels OpenAI models list
var DefaultModels = []Model{
	{ID: "gpt-5.5", Object: "model", Created: 1777507200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.5"},
	{ID: "gpt-5.4", Object: "model", Created: 1772755200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.4"},
	{ID: "gpt-5.3-codex", Object: "model", Created: 1735689600, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.3 Codex"},
	{ID: "gpt-5.3-codex-spark", Object: "model", Created: 1735689600, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.3 Codex Spark"},
	{ID: "gpt-5.2", Object: "model", Created: 1733875200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.2"},
	{ID: "gpt-5.2-codex", Object: "model", Created: 1733011200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.2 Codex"},
	{ID: "gpt-5.1-codex-max", Object: "model", Created: 1730419200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.1 Codex Max"},
	{ID: "gpt-5.1-codex", Object: "model", Created: 1730419200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.1 Codex"},
	{ID: "gpt-5.1", Object: "model", Created: 1731456000, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.1"},
	{ID: "gpt-5.1-codex-mini", Object: "model", Created: 1730419200, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5.1 Codex Mini"},
	{ID: "gpt-5", Object: "model", Created: 1722988800, OwnedBy: "openai", Type: "model", DisplayName: "GPT-5"},
}

const (
	// DefaultTestModel default model for testing OpenAI accounts
	DefaultTestModel = "gpt-5.5"
	// ImageGenerationTestModel is the local image-generation alias exposed to admins and gateway clients.
	ImageGenerationTestModel = "image2"
	// ImageGenerationDefaultModel is the upstream GPT Image model used by the Image API.
	ImageGenerationDefaultModel = "gpt-image-2"
	// ImageGeneration4KModel is the upstream GPT Image model used when callers request 4K output.
	ImageGeneration4KModel   = "gpt-image-2-4k"
	imageGenerationBaseModel = "gpt-5.5"
)

var imageGenerationTestOption = Model{
	ID:          ImageGenerationTestModel,
	Object:      "model",
	Created:     1777507200,
	OwnedBy:     "openai",
	Type:        "test_mode",
	DisplayName: "image2 (GPT Image)",
}

// DefaultModelIDs returns the default model ID list
func DefaultModelIDs() []string {
	ids := make([]string, len(DefaultModels))
	for i, m := range DefaultModels {
		ids[i] = m.ID
	}
	return ids
}

// DefaultTestModels returns the admin "test connection" list for OpenAI API-key accounts.
func DefaultTestModels() []Model {
	return EnsureDefaultTestModels(DefaultModels)
}

// EnsureDefaultTestModels ensures the admin test list always contains GPT-5.5
// plus the synthetic image-generation probe.
func EnsureDefaultTestModels(models []Model) []Model {
	cloned := append([]Model(nil), models...)
	if !containsModelID(cloned, DefaultTestModel) {
		cloned = append(cloned, defaultTestModelEntry())
	}
	return AppendImageGenerationTestModel(cloned)
}

// AppendImageGenerationTestModel appends the GPT-5.5 image-generation probe option when the
// base GPT-5.5 text model is available in the provided list.
func AppendImageGenerationTestModel(models []Model) []Model {
	cloned := append([]Model(nil), models...)
	if !containsModelID(cloned, imageGenerationBaseModel) || containsModelID(cloned, ImageGenerationTestModel) {
		return cloned
	}
	return append(cloned, imageGenerationTestOption)
}

func defaultTestModelEntry() Model {
	for _, model := range DefaultModels {
		if strings.EqualFold(model.ID, DefaultTestModel) {
			return model
		}
	}
	return Model{
		ID:          DefaultTestModel,
		Object:      "model",
		Created:     1777507200,
		OwnedBy:     "openai",
		Type:        "model",
		DisplayName: "GPT-5.5",
	}
}

// ResolveTestModel converts synthetic admin test option IDs into their real upstream model ID.
func ResolveTestModel(modelID string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(modelID))
	if normalized == ImageGenerationTestModel {
		return imageGenerationBaseModel, true
	}
	return modelID, false
}

func containsModelID(models []Model, modelID string) bool {
	for _, model := range models {
		if strings.EqualFold(model.ID, modelID) {
			return true
		}
	}
	return false
}

// DefaultInstructions default instructions for non-Codex CLI requests
// Content loaded from instructions.txt at compile time
//
//go:embed instructions.txt
var DefaultInstructions string
