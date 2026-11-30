package ai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

const maxModelListResponseSize = 2 << 20 // 2 MiB

func readModelListResponse(resp *http.Response, provider string) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxModelListResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading %s model list: %w", provider, err)
	}
	if len(body) > maxModelListResponseSize {
		return nil, fmt.Errorf("%s model list response is too large", provider)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var envelope struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(body, &envelope)
		message := strings.TrimSpace(envelope.Error.Message)
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return nil, fmt.Errorf("%s model discovery failed (HTTP %d): %s", provider, resp.StatusCode, message)
	}
	return body, nil
}

func normalizeModelIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	models := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, id)
	}
	sort.Strings(models)
	return models
}

func normalizeDiscoveredModelIDs(provider string, ids []string) ([]string, error) {
	models := normalizeModelIDs(ids)
	if len(models) == 0 {
		return nil, fmt.Errorf("%s model discovery returned no usable models", provider)
	}
	return models, nil
}
