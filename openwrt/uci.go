package openwrt

import (
	"context"
	"encoding/json"
	"fmt"
)

// UCISection represents a UCI section with all its data
type UCISection struct {
	Section string            `json:"section"`
	Type    string            `json:"type"`
	Options map[string]string `json:"options"`
}

// UCIConfigFull represents a full UCI configuration
type UCIConfigFull struct {
	Config   string                `json:"config"`
	Sections map[string]UCISection `json:"sections"`
}

// GetUCIConfigFull retrieves an entire UCI configuration file
func (c *Client) GetUCIConfigFull(ctx context.Context, config string) (*UCIConfigFull, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call",
		"params": []interface{}{
			c.AuthToken,
			"uci",
			"get",
			map[string]string{
				"config": config,
			},
		},
	}
	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return nil, fmt.Errorf("failed to get UCI config %s: %w", config, err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return nil, fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var result struct {
		Result []interface{} `json:"result"`
		Error  interface{}   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode UCI config: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("UCI config error: %v", result.Error)
	}

	if len(result.Result) < 2 {
		return nil, fmt.Errorf("invalid UCI config response structure")
	}

	var uciConfig UCIConfigFull
	resultBytes, err := json.Marshal(result.Result[1])
	if err != nil {
		return nil, fmt.Errorf("failed to marshal UCI config: %w", err)
	}
	if err := json.Unmarshal(resultBytes, &uciConfig); err != nil {
		return nil, fmt.Errorf("failed to unmarshal UCI config: %w", err)
	}

	return &uciConfig, nil
}

// AddUCISection adds a new UCI section with options
func (c *Client) AddUCISection(ctx context.Context, config string, sectionType string, options map[string]string) error {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call",
		"params": []interface{}{
			c.AuthToken,
			"uci",
			"add",
			map[string]interface{}{
				"config": config,
				"type":   sectionType,
				"values": options,
			},
		},
	}
	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return fmt.Errorf("failed to add UCI section: %w", err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var result struct {
		Result []interface{} `json:"result"`
		Error  interface{}   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode UCI add response: %w", err)
	}

	if result.Error != nil {
		return fmt.Errorf("UCI add error: %v", result.Error)
	}

	return nil
}

// DeleteUCISection deletes a UCI section
func (c *Client) DeleteUCISection(ctx context.Context, config string, section string) error {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call",
		"params": []interface{}{
			c.AuthToken,
			"uci",
			"delete",
			map[string]string{
				"config":  config,
				"section": section,
			},
		},
	}
	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return fmt.Errorf("failed to delete UCI section: %w", err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var result struct {
		Result []interface{} `json:"result"`
		Error  interface{}   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode UCI delete response: %w", err)
	}

	if result.Error != nil {
		return fmt.Errorf("UCI delete error: %v", result.Error)
	}

	return nil
}

// RenameUCISection renames a UCI section
func (c *Client) RenameUCISection(ctx context.Context, config string, oldName string, newName string) error {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call",
		"params": []interface{}{
			c.AuthToken,
			"uci",
			"rename",
			map[string]string{
				"config":  config,
				"section": oldName,
				"name":    newName,
			},
		},
	}
	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return fmt.Errorf("failed to rename UCI section: %w", err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var result struct {
		Result []interface{} `json:"result"`
		Error  interface{}   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode UCI rename response: %w", err)
	}

	if result.Error != nil {
		return fmt.Errorf("UCI rename error: %v", result.Error)
	}

	return nil
}

// RenameUCIOption renames an option within a UCI section
func (c *Client) RenameUCIOption(ctx context.Context, config string, section string, oldName string, newName string) error {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call",
		"params": []interface{}{
			c.AuthToken,
			"uci",
			"rename",
			map[string]string{
				"config":  config,
				"section": section,
				"option":  oldName,
				"name":    newName,
			},
		},
	}
	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return fmt.Errorf("failed to rename UCI option: %w", err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var result struct {
		Result []interface{} `json:"result"`
		Error  interface{}   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode UCI rename response: %w", err)
	}

	if result.Error != nil {
		return fmt.Errorf("UCI rename error: %v", result.Error)
	}

	return nil
}
