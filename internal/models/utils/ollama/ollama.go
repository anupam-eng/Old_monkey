package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Tencent/OLD-MONKEY/internal/logger"
	"github.com/ollama/ollama/api"
)

// OllamaService manages Ollama service
type OllamaService struct {
	client       *api.Client
	remoteClient *api.Client // PATCH: Remote client for RunPod (Hybrid setup)
	baseURL      string
	mu           sync.Mutex
	isAvailable  bool
	isOptional   bool // Added: marks if Ollama service is optional
}

// GetOllamaService gets Ollama service instance (singleton pattern)
func GetOllamaService() (*OllamaService, error) {
	// Get Ollama base URL from environment variable, if not set use provided baseURL or default value
	logger.GetLogger(context.Background()).Infof("Ollama base URL: %s", os.Getenv("OLLAMA_BASE_URL"))
	baseURL := "http://localhost:11434"
	envURL := os.Getenv("OLLAMA_BASE_URL")
	if envURL != "" {
		baseURL = envURL
	}

	// Create URL object
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Ollama service URL: %w", err)
	}

	// Create official client
	client := api.NewClient(parsedURL, http.DefaultClient)

	// PATCH: Initialize Remote Client if configured
	var remoteClient *api.Client
	remoteURL := os.Getenv("INIT_LLM_MODEL_BASE_URL")
	if remoteURL != "" {
		logger.GetLogger(context.Background()).Infof("Initializing Remote Client for RunPod at: %s", remoteURL)
		parsedRemote, err := url.Parse(remoteURL)
		if err == nil {
			remoteClient = api.NewClient(parsedRemote, http.DefaultClient)
		} else {
			logger.GetLogger(context.Background()).Errorf("Invalid Remote URL: %v", err)
		}
	}

	// Check if Ollama is set as optional
	isOptional := false
	if os.Getenv("OLLAMA_OPTIONAL") == "true" {
		isOptional = true
		logger.GetLogger(context.Background()).Info("Ollama service set to optional mode")
	}

	service := &OllamaService{
		client:       client,
		remoteClient: remoteClient,
		baseURL:      baseURL,
		isOptional:   isOptional,
	}

	return service, nil
}

// StartService checks if Ollama service is available
func (s *OllamaService) StartService(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if service is available
	err := s.client.Heartbeat(ctx)
	if err != nil {
		logger.GetLogger(ctx).Warnf("ollama service unavailable: %v", err)
		s.isAvailable = false

		// If configured as optional, don't return an error
		if s.isOptional {
			logger.GetLogger(ctx).Info("ollama service set as optional, will continue running the application")
			return nil
		}

		// Fallback: If INIT_LLM_MODEL_NAME is set, assume we are using a compatible external service
		if os.Getenv("INIT_LLM_MODEL_NAME") != "" {
			logger.GetLogger(ctx).Warn("Ollama heartbeat failed but INIT_LLM_MODEL_NAME is set; pretending service is available.")
			s.isAvailable = true
			return nil
		}

		return fmt.Errorf("ollama service unavailable: %w", err)
	}

	s.isAvailable = true
	return nil
}

// IsAvailable returns whether the service is available
func (s *OllamaService) IsAvailable() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isAvailable
}

// IsModelAvailable checks if a model is available
func (s *OllamaService) IsModelAvailable(ctx context.Context, modelName string) (bool, error) {
	// First check if the service is available
	if err := s.StartService(ctx); err != nil {
		return false, err
	}

	// If service is not available but set as optional, return false but no error
	if !s.isAvailable && s.isOptional {
		return false, nil
	}

	// Get model list
	listResp, err := s.client.List(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get model list: %w", err)
	}

	// If no version is specified for the model, add ":latest" by default
	checkModelName := modelName
	if !strings.Contains(modelName, ":") {
		checkModelName = modelName + ":latest"
	}
	// Check if model is in the list
	for _, model := range listResp.Models {
		if model.Name == checkModelName {
			return true, nil
		}
	}

	return false, nil
}

// PullModel pulls a model
func (s *OllamaService) PullModel(ctx context.Context, modelName string) error {
	// First check if the service is available
	if err := s.StartService(ctx); err != nil {
		return err
	}

	// If service is not available but set as optional, return nil without further operations
	if !s.isAvailable && s.isOptional {
		logger.GetLogger(ctx).Warnf("Ollama service unavailable, unable to pull model %s", modelName)
		return nil
	}

	// Check if model already exists
	available, err := s.IsModelAvailable(ctx, modelName)
	if err != nil {
		return err
	}
	if available {
		logger.GetLogger(ctx).Infof("Model %s already exists", modelName)
		return nil
	}

	// Use official client to pull model
	pullReq := &api.PullRequest{
		Name: modelName,
	}

	err = s.client.Pull(ctx, pullReq, func(progress api.ProgressResponse) error {
		if progress.Status != "" {
			if progress.Total > 0 && progress.Completed > 0 {
				percentage := float64(progress.Completed) / float64(progress.Total) * 100
				logger.GetLogger(ctx).Infof("Pull progress: %s (%.2f%%)",
					progress.Status, percentage)
			} else {
				logger.GetLogger(ctx).Infof("Pull status: %s", progress.Status)
			}
		}

		if progress.Total > 0 && progress.Completed == progress.Total {
			logger.GetLogger(ctx).Infof("Model %s pull completed", modelName)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to pull model: %w", err)
	}

	return nil
}

// EnsureModelAvailable ensures the model is available, pulls it if not available
func (s *OllamaService) EnsureModelAvailable(ctx context.Context, modelName string) error {
	// If service is not available but set as optional, return nil directly
	if !s.IsAvailable() && s.isOptional {
		logger.GetLogger(ctx).Warnf("Ollama service unavailable, skipping ensuring model %s availability", modelName)
		return nil
	}

	// PATCH: If model matches configured INIT_LLM_MODEL_NAME, skip check and pull
	// This prevents trying to pull a remote RunPod model from local Ollama
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	if initModel != "" && modelName == initModel {
		logger.GetLogger(ctx).Infof("Skipping simple availability check for INIT_LLM_MODEL_NAME: %s", modelName)
		return nil
	}

	available, err := s.IsModelAvailable(ctx, modelName)
	if err != nil {
		if s.isOptional {
			logger.GetLogger(ctx).
				Warnf("Failed to check model %s availability, but Ollama is set as optional", modelName)
			return nil
		}
		return err
	}

	if !available {
		return s.PullModel(ctx, modelName)
	}

	return nil
}

// GetVersion gets Ollama version
func (s *OllamaService) GetVersion(ctx context.Context) (string, error) {
	// If service is not available but set as optional, return empty version info
	if !s.IsAvailable() && s.isOptional {
		return "unavailable", nil
	}

	version, err := s.client.Version(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get Ollama version: %w", err)
	}
	return version, nil
}

// CreateModel creates a custom model
func (s *OllamaService) CreateModel(ctx context.Context, name, modelfile string) error {
	req := &api.CreateRequest{
		Model:    name,
		Template: modelfile, // Use Template field instead of Modelfile
	}

	err := s.client.Create(ctx, req, func(progress api.ProgressResponse) error {
		if progress.Status != "" {
			logger.GetLogger(ctx).Infof("Model creation status: %s", progress.Status)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to create model: %w", err)
	}

	return nil
}

// GetModelInfo gets model information
func (s *OllamaService) GetModelInfo(ctx context.Context, modelName string) (*api.ShowResponse, error) {
	req := &api.ShowRequest{
		Name: modelName,
	}

	resp, err := s.client.Show(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get model information: %w", err)
	}

	return resp, nil
}

// OllamaModelInfo represents detailed information about an Ollama model
type OllamaModelInfo struct {
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	Digest     string    `json:"digest"`
	ModifiedAt time.Time `json:"modified_at"`
}

// ListModels lists all available models with basic info (names only)
func (s *OllamaService) ListModels(ctx context.Context) ([]string, error) {
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	listResp, err := s.client.List(ctx)
	if err != nil {
		// Fallback: If listing fails (e.g., using OpenAI compatible endpoint), use configured INIT_LLM_MODEL_NAME
		if initModel != "" {
			logger.GetLogger(ctx).Warnf("Failed to list models from Ollama, using fallback INIT_LLM_MODEL_NAME: %s", initModel)
			return []string{initModel}, nil
		}
		return nil, fmt.Errorf("failed to get model list: %w", err)
	}

	modelNames := make([]string, len(listResp.Models))
	for i, model := range listResp.Models {
		modelNames[i] = model.Name
	}

	// PATCH: Ensure configured INIT_LLM_MODEL_NAME is always in the list (for hybrid setup)
	if initModel != "" {
		found := false
		for _, name := range modelNames {
			if name == initModel {
				found = true
				break
			}
		}
		if !found {
			modelNames = append(modelNames, initModel)
		}
	}

	return modelNames, nil
}

// ListModelsDetailed lists all available models with detailed information
func (s *OllamaService) ListModelsDetailed(ctx context.Context) ([]OllamaModelInfo, error) {
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	listResp, err := s.client.List(ctx)
	if err != nil {
		// Fallback: If listing fails (e.g., using OpenAI compatible endpoint), use configured INIT_LLM_MODEL_NAME
		if initModel != "" {
			logger.GetLogger(ctx).Warnf("Failed to list models from Ollama, using fallback INIT_LLM_MODEL_NAME: %s", initModel)
			return []OllamaModelInfo{
				{
					Name:       initModel,
					Size:       0,
					Digest:     "fallback-digest",
					ModifiedAt: time.Now(),
				},
			}, nil
		}
		return nil, fmt.Errorf("failed to get model list: %w", err)
	}
	jsonData, err := json.Marshal(listResp.Models)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal model list: %w", err)
	}
	logger.GetLogger(ctx).Infof("List models detailed: %s", string(jsonData))

	models := make([]OllamaModelInfo, len(listResp.Models))
	for i, model := range listResp.Models {
		models[i] = OllamaModelInfo{
			Name:       model.Name,
			Size:       model.Size,
			Digest:     model.Digest,
			ModifiedAt: model.ModifiedAt,
		}
	}

	// PATCH: Ensure configured INIT_LLM_MODEL_NAME is always in the list (for hybrid setup)
	if initModel != "" {
		found := false
		for _, m := range models {
			if m.Name == initModel {
				found = true
				break
			}
		}
		if !found {
			models = append(models, OllamaModelInfo{
				Name:       initModel,
				Size:       0,
				Digest:     "hybrid-mock",
				ModifiedAt: time.Now(),
			})
		}
	}

	return models, nil
}

// DeleteModel deletes a model
func (s *OllamaService) DeleteModel(ctx context.Context, modelName string) error {
	req := &api.DeleteRequest{
		Name: modelName,
	}

	err := s.client.Delete(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to delete model: %w", err)
	}

	return nil
}

// IsValidModelName checks if model name is valid
func IsValidModelName(name string) bool {
	// Simple check for model name format
	return name != "" && !strings.Contains(name, " ")
}

// Chat uses Ollama chat
func (s *OllamaService) Chat(ctx context.Context, req *api.ChatRequest, fn api.ChatResponseFunc) error {
	// First check if service is available
	if err := s.StartService(ctx); err != nil {
		return err
	}

	// PATCH: Hybrid Routing
	// If the model matches INIT_LLM_MODEL_NAME and we have a remote client, use it.
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	if initModel != "" && req.Model == initModel && s.remoteClient != nil {
		logger.GetLogger(ctx).Infof("Routing Chat request for %s to Remote RunPod", req.Model)
		return s.remoteClient.Chat(ctx, req, fn)
	}

	// Use official client Chat method
	return s.client.Chat(ctx, req, fn)
}

// Embeddings gets text embedding vectors
func (s *OllamaService) Embeddings(ctx context.Context, req *api.EmbedRequest) (*api.EmbedResponse, error) {
	// First check if service is available
	if err := s.StartService(ctx); err != nil {
		return nil, err
	}
	// Use official client Embed method
	return s.client.Embed(ctx, req)
}

// Generate generates text (used for Rerank)
func (s *OllamaService) Generate(ctx context.Context, req *api.GenerateRequest, fn api.GenerateResponseFunc) error {
	// First check if service is available
	if err := s.StartService(ctx); err != nil {
		return err
	}

	// PATCH: Hybrid Routing
	// If the model matches INIT_LLM_MODEL_NAME and we have a remote client, use it.
	initModel := os.Getenv("INIT_LLM_MODEL_NAME")
	if initModel != "" && req.Model == initModel && s.remoteClient != nil {
		logger.GetLogger(ctx).Infof("Routing Generate request for %s to Remote RunPod", req.Model)
		return s.remoteClient.Generate(ctx, req, fn)
	}

	// Use official client Generate method
	return s.client.Generate(ctx, req, fn)
}

// GetClient returns the underlying ollama client for advanced operations
func (s *OllamaService) GetClient() *api.Client {
	return s.client
}
