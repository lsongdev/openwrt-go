package openwrt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client represents an OpenWrt SDK client
type Client struct {
	BaseURL    string
	Username   string
	Password   string
	HTTPClient *http.Client
	AuthToken  string
}

// ClientOption is a function type for configuring the client
type ClientOption func(*Client)

// NewClient creates a new OpenWrt client
func NewClient(baseURL string, opts ...ClientOption) *Client {
	c := &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// WithCredentials sets the username and password
func WithCredentials(username, password string) ClientOption {
	return func(c *Client) {
		c.Username = username
		c.Password = password
	}
}

// WithTimeout sets the HTTP client timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.HTTPClient.Timeout = timeout
	}
}

// WithAuthToken sets the authentication token
func WithAuthToken(token string) ClientOption {
	return func(c *Client) {
		c.AuthToken = token
	}
}

// SystemInfo represents system information
type SystemInfo struct {
	Hostname     string `json:"hostname"`
	Kernel       string `json:"kernel"`
	Release      string `json:"release"`
	Architecture string `json:"architecture"`
	Model        string `json:"model"`
	Uptime       int    `json:"uptime"`
	Localtime    int64  `json:"localtime"`
	LoadAvg      []int  `json:"load"`
	MemoryTotal  uint64 `json:"memory_total"`
	MemoryFree   uint64 `json:"memory_free"`
	MemoryShared uint64 `json:"memory_shared"`
	MemoryBuffer uint64 `json:"memory_buffered"`
	MemoryAvail  uint64 `json:"memory_available"`
	MemoryCached uint64 `json:"memory_cached"`
	RootTotal    uint64 `json:"root_total"`
	RootFree     uint64 `json:"root_free"`
	RootUsed     uint64 `json:"root_used"`
	TmpTotal     uint64 `json:"tmp_total"`
	TmpFree      uint64 `json:"tmp_free"`
	TmpUsed      uint64 `json:"tmp_used"`
	SwapTotal    uint64 `json:"swap_total"`
	SwapFree     uint64 `json:"swap_free"`
}

// GetSystemInfo retrieves system information from OpenWrt
func (c *Client) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	var info SystemInfo
	resultData, err := c.CallUbus(ctx, "system", "info", map[string]interface{}{}, nil)
	if err != nil {
		return nil, err
	}

	// Parse uptime and localtime
	if uptime, ok := resultData["uptime"].(float64); ok {
		info.Uptime = int(uptime)
	}
	if localtime, ok := resultData["localtime"].(float64); ok {
		info.Localtime = int64(localtime)
	}

	// Parse load average
	// Note: system.info returns load * 65536, need to divide
	if load, ok := resultData["load"].([]interface{}); ok {
		info.LoadAvg = make([]int, len(load))
		for i, v := range load {
			if f, ok := v.(float64); ok {
				// Divide by 65536 to get actual load average
				info.LoadAvg[i] = int(f / 65536.0)
			}
		}
	}

	// Parse memory
	if memory, ok := resultData["memory"].(map[string]interface{}); ok {
		if v, ok := memory["total"].(float64); ok {
			info.MemoryTotal = uint64(v)
		}
		if v, ok := memory["free"].(float64); ok {
			info.MemoryFree = uint64(v)
		}
		if v, ok := memory["shared"].(float64); ok {
			info.MemoryShared = uint64(v)
		}
		if v, ok := memory["buffered"].(float64); ok {
			info.MemoryBuffer = uint64(v)
		}
		if v, ok := memory["available"].(float64); ok {
			info.MemoryAvail = uint64(v)
		}
		if v, ok := memory["cached"].(float64); ok {
			info.MemoryCached = uint64(v)
		}
	}

	// Parse root filesystem
	if root, ok := resultData["root"].(map[string]interface{}); ok {
		if v, ok := root["total"].(float64); ok {
			info.RootTotal = uint64(v)
		}
		if v, ok := root["free"].(float64); ok {
			info.RootFree = uint64(v)
		}
		if v, ok := root["used"].(float64); ok {
			info.RootUsed = uint64(v)
		}
	}

	// Parse tmp
	if tmp, ok := resultData["tmp"].(map[string]interface{}); ok {
		if v, ok := tmp["total"].(float64); ok {
			info.TmpTotal = uint64(v)
		}
		if v, ok := tmp["free"].(float64); ok {
			info.TmpFree = uint64(v)
		}
		if v, ok := tmp["used"].(float64); ok {
			info.TmpUsed = uint64(v)
		}
	}

	// Parse swap
	if swap, ok := resultData["swap"].(map[string]interface{}); ok {
		if v, ok := swap["total"].(float64); ok {
			info.SwapTotal = uint64(v)
		}
		if v, ok := swap["free"].(float64); ok {
			info.SwapFree = uint64(v)
		}
	}

	return &info, nil
}

// Reboot reboots the OpenWrt system using ubus service call
func (c *Client) Reboot(ctx context.Context) error {
	_, err := c.CallUbus(ctx, "system", "reboot", map[string]interface{}{}, nil)
	if err != nil {
		return fmt.Errorf("failed to reboot: %w", err)
	}
	return nil
}

// PackageInfo represents package information
type PackageInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Size        int    `json:"size"`
	Installed   bool   `json:"installed"`
}

// ListPackages lists all installed packages
func (c *Client) ListPackages(ctx context.Context) ([]PackageInfo, error) {
	resultData, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/usr/libexec/package-manager-call",
		"params":  []string{"list-installed"},
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list packages: %w", err)
	}

	// Parse package-manager-call output
	if stdout, exists := resultData["stdout"]; exists {
		if stdoutStr, ok := stdout.(string); ok && stdoutStr != "" {
			return parseOpkgList(stdoutStr), nil
		}
	}

	return nil, nil
}

// parseOpkgList parses opkg list output format
func parseOpkgList(output string) []PackageInfo {
	var packages []PackageInfo
	lines := strings.Split(output, "\n")

	var currentPkg PackageInfo

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			// Empty line means end of package info
			if currentPkg.Name != "" {
				packages = append(packages, currentPkg)
				currentPkg = PackageInfo{}
			}
			continue
		}

		if strings.HasPrefix(line, "Package:") {
			currentPkg.Name = strings.TrimSpace(strings.TrimPrefix(line, "Package:"))
		} else if strings.HasPrefix(line, "Version:") {
			currentPkg.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		} else if strings.HasPrefix(line, "Status:") {
			currentPkg.Installed = strings.Contains(line, "install ok installed")
		} else if strings.HasPrefix(line, "Description:") || strings.HasPrefix(line, "Source:") {
			desc := strings.TrimSpace(strings.TrimPrefix(line, "Description:"))
			desc = strings.TrimSpace(strings.TrimPrefix(desc, "Source:"))
			if desc != "" {
				currentPkg.Description = desc
			}
		}
	}

	// Add last package if exists
	if currentPkg.Name != "" {
		packages = append(packages, currentPkg)
	}

	return packages
}

// InstallPackage installs a package
func (c *Client) InstallPackage(ctx context.Context, packageName string) error {
	resultData, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/usr/libexec/package-manager-call",
		"params":  []string{"install", packageName},
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to install package %s: %w", packageName, err)
	}

	// Check if command succeeded
	if code, exists := resultData["code"].(float64); exists && code != 0 {
		if stderr, exists := resultData["stderr"].(string); exists {
			return fmt.Errorf("package install failed: %s", stderr)
		}
		return fmt.Errorf("package install failed with code: %v", code)
	}

	return nil
}

// RemovePackage removes a package
func (c *Client) RemovePackage(ctx context.Context, packageName string) error {
	resultData, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/usr/libexec/package-manager-call",
		"params":  []string{"remove", packageName},
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to remove package %s: %w", packageName, err)
	}

	// Check if command succeeded
	if code, exists := resultData["code"].(float64); exists && code != 0 {
		if stderr, exists := resultData["stderr"].(string); exists {
			return fmt.Errorf("package remove failed: %s", stderr)
		}
		return fmt.Errorf("package remove failed with code: %v", code)
	}

	return nil
}

// UCIConfig represents a UCI configuration
type UCIConfig struct {
	Config  string            `json:"config"`
	Section string            `json:"section"`
	Type    string            `json:"type"`
	Options map[string]string `json:"options"`
}

// GetUCIConfig retrieves a UCI configuration
func (c *Client) GetUCIConfig(ctx context.Context, config string, section string) (*UCIConfig, error) {
	resultData, err := c.CallUbus(ctx, "uci", "get", map[string]interface{}{
		"config":  config,
		"section": section,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get UCI config: %w", err)
	}

	var uciConfig UCIConfig
	resultBytes, err := json.Marshal(resultData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal UCI config: %w", err)
	}
	if err := json.Unmarshal(resultBytes, &uciConfig); err != nil {
		return nil, fmt.Errorf("failed to unmarshal UCI config: %w", err)
	}

	return &uciConfig, nil
}

// SetUCIConfig sets a UCI configuration
func (c *Client) SetUCIConfig(ctx context.Context, config string, section string, options map[string]string) error {
	_, err := c.CallUbus(ctx, "uci", "set", map[string]interface{}{
		"config":  config,
		"section": section,
		"type":    section,
		"values":  options,
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to set UCI config: %w", err)
	}
	return nil
}

// CommitUCI commits UCI changes
func (c *Client) CommitUCI(ctx context.Context, config string) error {
	_, err := c.CallUbus(ctx, "uci", "commit", map[string]interface{}{
		"config": config,
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to commit UCI config: %w", err)
	}
	return nil
}

// ServiceInfo represents a service status
type ServiceInfo struct {
	Name        string            `json:"name"`
	Running     bool              `json:"running"`
	Enabled     bool              `json:"enabled"`
	Instances   map[string]ServiceInstance `json:"instances,omitempty"`
	Triggers    []interface{}     `json:"triggers,omitempty"`
}

// ServiceInstance represents a running service instance
type ServiceInstance struct {
	Running bool    `json:"running"`
	PID     int     `json:"pid"`
	Command string  `json:"command"`
	Arguments []string `json:"arguments,omitempty"`
	Terminal bool   `json:"terminal"`
	Exited  bool    `json:"exited"`
}

// ListServices lists all services and their status
func (c *Client) ListServices(ctx context.Context) ([]ServiceInfo, error) {
	// Method 1: Try service.list (procd ubus method - standard method)
	resultData, err := c.CallUbus(ctx, "service", "list", map[string]interface{}{}, nil)
	if err == nil {
		var services []ServiceInfo

		for name, svcData := range resultData {
			svc := ServiceInfo{
				Name: name,
			}

			if svcMap, ok := svcData.(map[string]interface{}); ok {
				// Check instances - procd format
				if instancesRaw, exists := svcMap["instances"]; exists {
					switch instances := instancesRaw.(type) {
					case map[string]interface{}:
						svc.Instances = make(map[string]ServiceInstance)
						for instID, instData := range instances {
							if instMap, ok := instData.(map[string]interface{}); ok {
								inst := ServiceInstance{}
								if running, ok := instMap["running"].(bool); ok {
									inst.Running = running
									if running {
										svc.Running = true
									}
								}
								if pid, ok := instMap["pid"].(float64); ok {
									inst.PID = int(pid)
								}
								if cmd, ok := instMap["command"].(string); ok {
									inst.Command = cmd
								}
								if args, ok := instMap["arguments"].([]interface{}); ok {
									for _, arg := range args {
										if argStr, ok := arg.(string); ok {
											inst.Arguments = append(inst.Arguments, argStr)
										}
									}
								}
								svc.Instances[instID] = inst
							}
						}
					}
				}

				// Check triggers (indicates if service is enabled)
				if triggersRaw, exists := svcMap["triggers"]; exists {
					switch triggers := triggersRaw.(type) {
					case []interface{}:
						svc.Triggers = triggers
						svc.Enabled = len(triggers) > 0
					}
				}
				
				// Also check for 'autostart' field
				if autostart, ok := svcMap["autostart"].(bool); ok {
					svc.Enabled = autostart
				}
			}

			services = append(services, svc)
		}

		return services, nil
	}

	// Method 2: Fallback to rc.list (older/simpler format)
	// rc.list returns: {"service_name": {"enabled": true, "running": true, "start": 12, "stop": 89}}
	resultData, err = c.CallUbus(ctx, "rc", "list", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: all methods unavailable")
	}

	var services []ServiceInfo
	for name, svcData := range resultData {
		svc := ServiceInfo{
			Name: name,
		}

		if svcMap, ok := svcData.(map[string]interface{}); ok {
			// rc.list format: direct boolean fields
			if running, ok := svcMap["running"].(bool); ok {
				svc.Running = running
			}
			if enabled, ok := svcMap["enabled"].(bool); ok {
				svc.Enabled = enabled
			}
			
			// Store start/stop priorities if present
			if start, ok := svcMap["start"].(float64); ok {
				if svc.Instances == nil {
					svc.Instances = make(map[string]ServiceInstance)
				}
				svc.Instances["start_priority"] = ServiceInstance{PID: int(start)}
			}
			if stop, ok := svcMap["stop"].(float64); ok {
				if svc.Instances == nil {
					svc.Instances = make(map[string]ServiceInstance)
				}
				svc.Instances["stop_priority"] = ServiceInstance{PID: int(stop)}
			}
		}

		services = append(services, svc)
	}

	return services, nil
}

// GetServiceStatus gets the status of a specific service
func (c *Client) GetServiceStatus(ctx context.Context, name string) (*ServiceInfo, error) {
	// Method 1: Try service.list with name parameter (procd ubus method)
	resultData, err := c.CallUbus(ctx, "service", "list", map[string]interface{}{
		"name": name,
	}, nil)
	if err == nil {
		if svcData, exists := resultData[name]; exists {
			svc := ServiceInfo{Name: name}
			if svcMap, ok := svcData.(map[string]interface{}); ok {
				// Check instances - procd format
				if instancesRaw, exists := svcMap["instances"]; exists {
					if instances, ok := instancesRaw.(map[string]interface{}); ok {
						svc.Instances = make(map[string]ServiceInstance)
						for instID, instData := range instances {
							if instMap, ok := instData.(map[string]interface{}); ok {
								inst := ServiceInstance{}
								if running, ok := instMap["running"].(bool); ok {
									inst.Running = running
									if running {
										svc.Running = true
									}
								}
								if pid, ok := instMap["pid"].(float64); ok {
									inst.PID = int(pid)
								}
								if cmd, ok := instMap["command"].(string); ok {
									inst.Command = cmd
								}
								if args, ok := instMap["arguments"].([]interface{}); ok {
									for _, arg := range args {
										if argStr, ok := arg.(string); ok {
											inst.Arguments = append(inst.Arguments, argStr)
										}
									}
								}
								svc.Instances[instID] = inst
							}
						}
					}
				}

				// Check triggers
				if triggersRaw, exists := svcMap["triggers"]; exists {
					if triggers, ok := triggersRaw.([]interface{}); ok {
						svc.Triggers = triggers
						svc.Enabled = len(triggers) > 0
					}
				}
				
				// Check autostart
				if autostart, ok := svcMap["autostart"].(bool); ok {
					svc.Enabled = autostart
				}
			}
			return &svc, nil
		}
	}

	// Method 2: Fallback to rc.list
	resultData, err = c.CallUbus(ctx, "rc", "list", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("service %s not found", name)
	}

	if svcData, exists := resultData[name]; exists {
		svc := ServiceInfo{Name: name}
		if svcMap, ok := svcData.(map[string]interface{}); ok {
			// rc.list format
			if running, ok := svcMap["running"].(bool); ok {
				svc.Running = running
			}
			if enabled, ok := svcMap["enabled"].(bool); ok {
				svc.Enabled = enabled
			}
		}
		return &svc, nil
	}

	return nil, fmt.Errorf("service %s not found", name)
}

// StartService starts a service using init.d script
func (c *Client) StartService(ctx context.Context, name string) error {
	_, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/etc/init.d/" + name,
		"params":  []string{"start"},
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to start service %s: %w", name, err)
	}
	return nil
}

// StopService stops a service using init.d script
func (c *Client) StopService(ctx context.Context, name string) error {
	_, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/etc/init.d/" + name,
		"params":  []string{"stop"},
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to stop service %s: %w", name, err)
	}
	return nil
}

// RestartService restarts a service using init.d script
func (c *Client) RestartService(ctx context.Context, name string) error {
	_, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/etc/init.d/" + name,
		"params":  []string{"restart"},
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to restart service %s: %w", name, err)
	}
	return nil
}

// EnableService enables a service to start on boot
func (c *Client) EnableService(ctx context.Context, name string) error {
	// Method 1: Try file.exec with /etc/init.d enable
	_, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/etc/init.d/" + name,
		"params":  []string{"enable"},
	}, nil)
	if err == nil {
		return nil
	}

	// Method 2: Try service.set (procd method)
	_, err = c.CallUbus(ctx, "service", "set", map[string]interface{}{
		"name":    name,
		"enabled": true,
	}, nil)
	if err == nil {
		return nil
	}

	return fmt.Errorf("failed to enable service %s: all methods unavailable", name)
}

// DisableService disables a service from starting on boot
func (c *Client) DisableService(ctx context.Context, name string) error {
	// Method 1: Try file.exec with /etc/init.d disable
	_, err := c.CallUbus(ctx, "file", "exec", map[string]interface{}{
		"command": "/etc/init.d/" + name,
		"params":  []string{"disable"},
	}, nil)
	if err == nil {
		return nil
	}

	// Method 2: Try service.set (procd method)
	_, err = c.CallUbus(ctx, "service", "set", map[string]interface{}{
		"name":    name,
		"enabled": false,
	}, nil)
	if err == nil {
		return nil
	}

	return fmt.Errorf("failed to disable service %s: all methods unavailable", name)
}

// Login authenticates with OpenWrt using ubus RPC API
func (c *Client) Login(ctx context.Context) error {
	// Login needs a special initial token for authentication
	loginToken := "00000000000000000000000000000000"
	params := map[string]interface{}{
		"username": c.Username,
		"password": c.Password,
	}

	// Try multiple possible endpoints (in order of likelihood)
	endpoints := []string{
		"/ubus",
		"/cgi-bin/ubus",
	}

	var lastErr error
	for _, endpoint := range endpoints {
		// Build request manually for login since it needs special token
		payload := UbusRequest{
			JSONRPC: "2.0",
			ID:      1,
			Method:  "call",
			Params: []interface{}{
				loginToken,
				"session",
				"login",
				params,
			},
		}

		resp, err := c.doRequest(ctx, "POST", endpoint, payload)
		if err != nil {
			lastErr = fmt.Errorf("endpoint %s failed: %w", endpoint, err)
			continue
		}

		// Check content type to avoid decoding HTML error pages
		contentType := resp.Header.Get("Content-Type")
		if contentType != "" && !contains(contentType, "application/json") {
			resp.Body.Close()
			lastErr = fmt.Errorf("endpoint %s returned non-JSON response (status: %s)", endpoint, resp.Status)
			continue
		}

		var ubusResp UbusResponse
		if err := json.NewDecoder(resp.Body).Decode(&ubusResp); err != nil {
			resp.Body.Close()
			lastErr = fmt.Errorf("endpoint %s: failed to decode login response: %w", endpoint, err)
			continue
		}
		resp.Body.Close()

		if ubusResp.Error != nil {
			lastErr = fmt.Errorf("endpoint %s: login failed: %v", endpoint, ubusResp.Error)
			continue
		}

		if len(ubusResp.Result) >= 2 {
			// Result is typically [0, {"ubus_rpc_session": "...", ...}]
			if resultMap, ok := ubusResp.Result[1].(map[string]interface{}); ok {
				if token, exists := resultMap["ubus_rpc_session"]; exists {
					if tokenStr, ok := token.(string); ok {
						c.AuthToken = tokenStr
						return nil
					}
				}
			}
		}

		lastErr = fmt.Errorf("endpoint %s: login failed: no session token in response, got: %+v", endpoint, ubusResp.Result)
	}

	return fmt.Errorf("all login endpoints failed: %w", lastErr)
}

// Logout logs out from OpenWrt
func (c *Client) Logout(ctx context.Context) error {
	_, err := c.CallUbus(ctx, "session", "logout", map[string]interface{}{}, nil)
	c.AuthToken = ""
	if err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}
	return nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, payload interface{}) (*http.Response, error) {
	req, err := c.newRequest(ctx, method, path, payload)
	if err != nil {
		return nil, err
	}

	return c.HTTPClient.Do(req)
}

func (c *Client) newRequest(ctx context.Context, method, path string, payload interface{}) (*http.Request, error) {
	var req *http.Request
	var err error

	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		req, err = http.NewRequestWithContext(ctx, method, c.BaseURL+path, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequestWithContext(ctx, method, c.BaseURL+path, nil)
		if err != nil {
			return nil, err
		}
	}

	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}

	return req, nil
}

// contains is a helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// UbusRequest represents a ubus RPC request
type UbusRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

// UbusResponse represents a ubus RPC response
type UbusResponse struct {
	Result []interface{} `json:"result"`
	Error  interface{}   `json:"error"`
}

// CallUbus makes a ubus RPC call and returns the parsed response
// object is the ubus object name (e.g., "system", "uci", "network.interface")
// method is the ubus method name (e.g., "info", "get", "dump")
// params is the method parameters map
// result is the target to unmarshal the result data into (optional, pass nil to get raw map)
func (c *Client) CallUbus(ctx context.Context, object string, method string, params map[string]interface{}, result interface{}) (map[string]interface{}, error) {
	payload := UbusRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "call",
		Params: []interface{}{
			c.AuthToken,
			object,
			method,
			params,
		},
	}

	resp, err := c.doRequest(ctx, "POST", "/ubus", payload)
	if err != nil {
		return nil, fmt.Errorf("failed to call ubus %s.%s: %w", object, method, err)
	}
	defer resp.Body.Close()

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	if contentType != "" && !contains(contentType, "application/json") {
		return nil, fmt.Errorf("expected JSON response, got %s (status: %s)", contentType, resp.Status)
	}

	var ubusResp UbusResponse
	if err := json.NewDecoder(resp.Body).Decode(&ubusResp); err != nil {
		return nil, fmt.Errorf("failed to decode ubus response: %w", err)
	}

	if ubusResp.Error != nil {
		return nil, fmt.Errorf("ubus error (%s.%s): %v", object, method, ubusResp.Error)
	}

	if len(ubusResp.Result) < 2 {
		return nil, fmt.Errorf("invalid ubus response structure for %s.%s", object, method)
	}

	// Extract the result data (usually at index 1)
	resultData, ok := ubusResp.Result[1].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid ubus response data structure for %s.%s", object, method)
	}

	// If a result target is provided, unmarshal the data into it
	if result != nil {
		resultBytes, err := json.Marshal(resultData)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal ubus result: %w", err)
		}
		if err := json.Unmarshal(resultBytes, result); err != nil {
			return nil, fmt.Errorf("failed to unmarshal ubus result: %w", err)
		}
	}

	return resultData, nil
}
