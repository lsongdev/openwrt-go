package openwrt

import (
	"context"
	"fmt"
)

// FirewallService handles firewall-related operations
type FirewallService struct {
	client *Client
}

// FirewallRule represents a firewall rule
type FirewallRule struct {
	Name         string `json:"name"`
	Src          string `json:"src"`
	Dest         string `json:"dest"`
	SrcIP        string `json:"src_ip,omitempty"`
	DestIP       string `json:"dest_ip,omitempty"`
	SrcPort      string `json:"src_port,omitempty"`
	DestPort     string `json:"dest_port"`
	Proto        string `json:"proto"`
	Target       string `json:"target"`
	Enabled      bool   `json:"enabled"`
	InterfaceIn  string `json:"interface_in,omitempty"`
	InterfaceOut string `json:"interface_out,omitempty"`
}

// FirewallZone represents a firewall zone
type FirewallZone struct {
	Name    string   `json:"name"`
	Network []string `json:"network"`
	Input   string   `json:"input"`
	Output  string   `json:"output"`
	Forward string   `json:"forward"`
	Masq    bool     `json:"masq"`
	MtuFix  bool     `json:"mtu_fix"`
}

// PortForward represents a port forwarding rule
type PortForward struct {
	Name     string `json:"name"`
	Src      string `json:"src"`
	SrcDport string `json:"src_dport"`
	DestIP   string `json:"dest_ip"`
	DestPort string `json:"dest_port"`
	Proto    string `json:"proto"`
	Enabled  bool   `json:"enabled"`
}

// NewFirewallService creates a new firewall service
func NewFirewallService(client *Client) *FirewallService {
	return &FirewallService{client: client}
}

// ListRules lists all firewall rules
func (fs *FirewallService) ListRules(ctx context.Context) ([]FirewallRule, error) {
	resultData, err := fs.client.CallUbus(ctx, "uci", "get", map[string]interface{}{
		"config": "firewall",
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewall rules: %w", err)
	}

	// Try "sections" first, then "values" (UCI returns "values")
	var sections map[string]interface{}
	if secs, ok := resultData["sections"].(map[string]interface{}); ok {
		sections = secs
	} else if vals, ok := resultData["values"].(map[string]interface{}); ok {
		sections = vals
	} else {
		sections = resultData
	}

	var rules []FirewallRule
	for sectionName, sectionData := range sections {
		section, ok := sectionData.(map[string]interface{})
		if !ok {
			continue
		}

		// Only process rule sections
		if sectionType, ok := section[".type"].(string); ok && sectionType == "rule" {
			rule := FirewallRule{
				Name:    sectionName,
				Enabled: true, // Default enabled unless specified
			}

			if val, ok := section["src"].(string); ok {
				rule.Src = val
			}
			if val, ok := section["dest"].(string); ok {
				rule.Dest = val
			}
			if val, ok := section["src_ip"].(string); ok {
				rule.SrcIP = val
			}
			if val, ok := section["dest_ip"].(string); ok {
				rule.DestIP = val
			}
			if val, ok := section["src_port"].(string); ok {
				rule.SrcPort = val
			}
			if val, ok := section["dest_port"].(string); ok {
				rule.DestPort = val
			}
			if val, ok := section["proto"].(string); ok {
				rule.Proto = val
			}
			if val, ok := section["target"].(string); ok {
				rule.Target = val
			}
			if val, ok := section["enabled"].(string); ok {
				rule.Enabled = val != "0" && val != "false"
			}
			if val, ok := section["name"].(string); ok {
				rule.Name = val
			}

			rules = append(rules, rule)
		}
	}

	return rules, nil
}

// AddRule adds a firewall rule
func (fs *FirewallService) AddRule(ctx context.Context, rule *FirewallRule) error {
	options := map[string]string{
		"src":       rule.Src,
		"dest":      rule.Dest,
		"dest_port": rule.DestPort,
		"proto":     rule.Proto,
		"target":    rule.Target,
	}

	if rule.SrcIP != "" {
		options["src_ip"] = rule.SrcIP
	}
	if rule.DestIP != "" {
		options["dest_ip"] = rule.DestIP
	}

	err := fs.client.SetUCIConfig(ctx, "firewall", rule.Name, options)
	if err != nil {
		return fmt.Errorf("failed to add firewall rule %s: %w", rule.Name, err)
	}

	return fs.client.CommitUCI(ctx, "firewall")
}

// UpdateRule updates a firewall rule
func (fs *FirewallService) UpdateRule(ctx context.Context, name string, rule *FirewallRule) error {
	options := map[string]string{
		"src":       rule.Src,
		"dest":      rule.Dest,
		"dest_port": rule.DestPort,
		"proto":     rule.Proto,
		"target":    rule.Target,
	}

	if rule.SrcIP != "" {
		options["src_ip"] = rule.SrcIP
	}
	if rule.DestIP != "" {
		options["dest_ip"] = rule.DestIP
	}

	err := fs.client.SetUCIConfig(ctx, "firewall", name, options)
	if err != nil {
		return fmt.Errorf("failed to update firewall rule %s: %w", name, err)
	}

	return fs.client.CommitUCI(ctx, "firewall")
}

// DeleteRule deletes a firewall rule
func (fs *FirewallService) DeleteRule(ctx context.Context, name string) error {
	// Delete the UCI section
	err := fs.client.DeleteUCISection(ctx, "firewall", name)
	if err != nil {
		return fmt.Errorf("failed to delete firewall rule %s: %w", name, err)
	}

	// Commit the changes
	return fs.client.CommitUCI(ctx, "firewall")
}

// ListZones lists all firewall zones
func (fs *FirewallService) ListZones(ctx context.Context) ([]FirewallZone, error) {
	resultData, err := fs.client.CallUbus(ctx, "uci", "get", map[string]interface{}{
		"config": "firewall",
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewall zones: %w", err)
	}

	// Try "sections" first, then "values" (UCI returns "values")
	var sections map[string]interface{}
	if secs, ok := resultData["sections"].(map[string]interface{}); ok {
		sections = secs
	} else if vals, ok := resultData["values"].(map[string]interface{}); ok {
		sections = vals
	} else {
		sections = resultData
	}

	var zones []FirewallZone
	for sectionName, sectionData := range sections {
		section, ok := sectionData.(map[string]interface{})
		if !ok {
			continue
		}

		// Only process zone sections
		if sectionType, ok := section[".type"].(string); ok && sectionType == "zone" {
			zone := FirewallZone{
				Name: sectionName,
			}

			if val, ok := section["name"].(string); ok {
				zone.Name = val
			}
			if val, ok := section["network"].(string); ok {
				zone.Network = []string{val}
			}
			if val, ok := section["input"].(string); ok {
				zone.Input = val
			}
			if val, ok := section["output"].(string); ok {
				zone.Output = val
			}
			if val, ok := section["forward"].(string); ok {
				zone.Forward = val
			}
			if val, ok := section["masq"].(string); ok {
				zone.Masq = val == "1" || val == "true"
			}
			if val, ok := section["mtu_fix"].(string); ok {
				zone.MtuFix = val == "1" || val == "true"
			}

			zones = append(zones, zone)
		}
	}

	return zones, nil
}

// AddZone adds a firewall zone
func (fs *FirewallService) AddZone(ctx context.Context, zone *FirewallZone) error {
	options := map[string]string{
		"name":    zone.Name,
		"input":   zone.Input,
		"output":  zone.Output,
		"forward": zone.Forward,
	}

	err := fs.client.SetUCIConfig(ctx, "firewall", zone.Name, options)
	if err != nil {
		return fmt.Errorf("failed to add firewall zone %s: %w", zone.Name, err)
	}

	return fs.client.CommitUCI(ctx, "firewall")
}

// ListPortForwards lists port forwarding rules
func (fs *FirewallService) ListPortForwards(ctx context.Context) ([]PortForward, error) {
	resultData, err := fs.client.CallUbus(ctx, "uci", "get", map[string]interface{}{
		"config": "firewall",
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list port forwards: %w", err)
	}

	// Try "sections" first, then "values" (UCI returns "values")
	var sections map[string]interface{}
	if secs, ok := resultData["sections"].(map[string]interface{}); ok {
		sections = secs
	} else if vals, ok := resultData["values"].(map[string]interface{}); ok {
		sections = vals
	} else {
		sections = resultData
	}

	var forwards []PortForward
	for sectionName, sectionData := range sections {
		section, ok := sectionData.(map[string]interface{})
		if !ok {
			continue
		}

		// Only process redirect sections (port forwards)
		if sectionType, ok := section[".type"].(string); ok && sectionType == "redirect" {
			pf := PortForward{
				Name:    sectionName,
				Enabled: true,
			}

			if val, ok := section["name"].(string); ok {
				pf.Name = val
			}
			if val, ok := section["src"].(string); ok {
				pf.Src = val
			}
			if val, ok := section["src_dport"].(string); ok {
				pf.SrcDport = val
			}
			if val, ok := section["dest_ip"].(string); ok {
				pf.DestIP = val
			}
			if val, ok := section["dest_port"].(string); ok {
				pf.DestPort = val
			}
			if val, ok := section["proto"].(string); ok {
				pf.Proto = val
			}
			if val, ok := section["enabled"].(string); ok {
				pf.Enabled = val != "0" && val != "false"
			}

			forwards = append(forwards, pf)
		}
	}

	return forwards, nil
}

// AddPortForward adds a port forwarding rule
func (fs *FirewallService) AddPortForward(ctx context.Context, pf *PortForward) error {
	options := map[string]string{
		"src":       pf.Src,
		"src_dport": pf.SrcDport,
		"dest_ip":   pf.DestIP,
		"dest_port": pf.DestPort,
		"proto":     pf.Proto,
	}

	err := fs.client.SetUCIConfig(ctx, "firewall", pf.Name, options)
	if err != nil {
		return fmt.Errorf("failed to add port forward %s: %w", pf.Name, err)
	}

	return fs.client.CommitUCI(ctx, "firewall")
}

// RestartFirewall restarts the firewall service using ubus
func (fs *FirewallService) RestartFirewall(ctx context.Context) error {
	// Commit firewall configuration first
	err := fs.client.CommitUCI(ctx, "firewall")
	if err != nil {
		return fmt.Errorf("failed to commit firewall config: %w", err)
	}

	// Restart firewall service via ubus
	_, err = fs.client.CallUbus(ctx, "service", "restart", map[string]interface{}{
		"name": "firewall",
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to restart firewall service: %w", err)
	}

	return nil
}

// ReloadFirewall reloads the firewall configuration without full restart
func (fs *FirewallService) ReloadFirewall(ctx context.Context) error {
	// Commit firewall configuration
	err := fs.client.CommitUCI(ctx, "firewall")
	if err != nil {
		return fmt.Errorf("failed to commit firewall config: %w", err)
	}

	// Reload firewall service
	_, err = fs.client.CallUbus(ctx, "service", "reload", map[string]interface{}{
		"name": "firewall",
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to reload firewall service: %w", err)
	}

	return nil
}
