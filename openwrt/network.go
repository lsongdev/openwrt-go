package openwrt

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// NetworkService handles network-related operations
type NetworkService struct {
	client *Client
}

// NetworkInterface represents a network interface
type NetworkInterface struct {
	Interface string   `json:"interface"`
	Device    string   `json:"device"`
	Proto     string   `json:"proto"`
	IPAddr    string   `json:"ipaddr"`
	Netmask   string   `json:"netmask"`
	Gateway   string   `json:"gateway"`
	DNS       []string `json:"dns"`
	Up        bool     `json:"up"`
	Auto      bool     `json:"auto"`
}

// WifiConfig represents WiFi configuration
type WifiConfig struct {
	Device     string `json:"device"`
	Channel    int    `json:"channel"`
	SSID       string `json:"ssid"`
	Encryption string `json:"encryption"`
	Key        string `json:"key"`
	Mode       string `json:"mode"`
	Disabled   bool   `json:"disabled"`
}

// DHCPLease represents a DHCP lease entry
type DHCPLease struct {
	IPAddress  string `json:"ip_address"`
	MACAddress string `json:"mac_address"`
	Hostname   string `json:"hostname"`
	Expires    int    `json:"expires"`
}

// NewNetworkService creates a new network service
func NewNetworkService(client *Client) *NetworkService {
	return &NetworkService{client: client}
}

// ListInterfaces lists all network interfaces
func (ns *NetworkService) ListInterfaces(ctx context.Context) ([]NetworkInterface, error) {
	resultData, err := ns.client.CallUbus(ctx, "network.interface", "dump", map[string]interface{}{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list interfaces: %w", err)
	}

	// Parse the dump response which returns {"interface": [...]}
	interfaceList, ok := resultData["interface"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid network interface list structure")
	}

	var interfaces []NetworkInterface
	for _, ifaceData := range interfaceList {
		ifaceMap, ok := ifaceData.(map[string]interface{})
		if !ok {
			continue
		}

		iface := NetworkInterface{}
		// Parse interface name - try multiple possible locations
		if name, ok := ifaceMap["interface"].(string); ok {
			iface.Interface = name
		} else if ifc, ok := ifaceMap["interface"].(map[string]interface{}); ok {
			// Sometimes interface name is nested
			if name, ok := ifc["name"].(string); ok {
				iface.Interface = name
			}
		}
		if device, ok := ifaceMap["l3_device"].(string); ok {
			iface.Device = device
		} else if device, ok := ifaceMap["device"].(string); ok {
			iface.Device = device
		}
		if proto, ok := ifaceMap["proto"].(string); ok {
			iface.Proto = proto
		}
		if up, ok := ifaceMap["up"].(bool); ok {
			iface.Up = up
		}
		if auto, ok := ifaceMap["autostart"].(bool); ok {
			iface.Auto = auto
		}

		// Parse IPv4 address - try multiple possible field names
		// Try "ipv4-address" first (ubus format)
		if ipv4Addr, ok := ifaceMap["ipv4-address"].([]interface{}); ok && len(ipv4Addr) > 0 {
			if addrMap, ok := ipv4Addr[0].(map[string]interface{}); ok {
				if addr, ok := addrMap["address"].(string); ok {
					iface.IPAddr = addr
				}
				if mask, ok := addrMap["mask"].(float64); ok {
					// Convert CIDR mask to dotted decimal
					maskInt := uint32(mask)
					maskIP := uint32(0xFFFFFFFF << (32 - maskInt))
					iface.Netmask = fmt.Sprintf("%d.%d.%d.%d",
						(maskIP>>24)&0xFF,
						(maskIP>>16)&0xFF,
						(maskIP>>8)&0xFF,
						maskIP&0xFF)
				}
			}
		} else if ip, ok := ifaceMap["ipaddr"].(string); ok {
			// Fallback to direct "ipaddr" field
			iface.IPAddr = ip
			// Try to get netmask
			if netmask, ok := ifaceMap["netmask"].(string); ok {
				iface.Netmask = netmask
			}
		}

		// Parse route information - try multiple possible structures
		if route, ok := ifaceMap["route"].([]interface{}); ok && len(route) > 0 {
			if routeMap, ok := route[0].(map[string]interface{}); ok {
				if gateway, ok := routeMap["nexthop"].(string); ok {
					iface.Gateway = gateway
				}
			}
		} else if gw, ok := ifaceMap["gateway"].(string); ok {
			// Fallback to direct "gateway" field
			iface.Gateway = gw
		}

		// Parse DNS servers
		if dns, ok := ifaceMap["dns-server"].([]interface{}); ok {
			for _, d := range dns {
				if dnsStr, ok := d.(string); ok {
					iface.DNS = append(iface.DNS, dnsStr)
				}
			}
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

// GetInterface retrieves a specific network interface
func (ns *NetworkService) GetInterface(ctx context.Context, name string) (*NetworkInterface, error) {
	config, err := ns.client.GetUCIConfig(ctx, "network", name)
	if err != nil {
		return nil, fmt.Errorf("failed to get interface %s: %w", name, err)
	}

	iface := &NetworkInterface{
		Interface: name,
		Proto:     config.Options["proto"],
		IPAddr:    config.Options["ipaddr"],
		Netmask:   config.Options["netmask"],
		Gateway:   config.Options["gateway"],
	}

	return iface, nil
}

// CreateInterface creates a new network interface
func (ns *NetworkService) CreateInterface(ctx context.Context, iface *NetworkInterface) error {
	options := map[string]string{
		"proto":   iface.Proto,
		"ipaddr":  iface.IPAddr,
		"netmask": iface.Netmask,
		"gateway": iface.Gateway,
	}

	err := ns.client.SetUCIConfig(ctx, "network", iface.Interface, options)
	if err != nil {
		return fmt.Errorf("failed to create interface %s: %w", iface.Interface, err)
	}

	return ns.client.CommitUCI(ctx, "network")
}

// UpdateInterface updates an existing network interface
func (ns *NetworkService) UpdateInterface(ctx context.Context, name string, iface *NetworkInterface) error {
	options := map[string]string{
		"proto":   iface.Proto,
		"ipaddr":  iface.IPAddr,
		"netmask": iface.Netmask,
		"gateway": iface.Gateway,
	}

	err := ns.client.SetUCIConfig(ctx, "network", name, options)
	if err != nil {
		return fmt.Errorf("failed to update interface %s: %w", name, err)
	}

	return ns.client.CommitUCI(ctx, "network")
}

// DeleteInterface deletes a network interface
func (ns *NetworkService) DeleteInterface(ctx context.Context, name string) error {
	// Delete the UCI section
	err := ns.client.DeleteUCISection(ctx, "network", name)
	if err != nil {
		return fmt.Errorf("failed to delete interface %s: %w", name, err)
	}

	// Commit the changes
	return ns.client.CommitUCI(ctx, "network")
}

// RestartInterface restarts a network interface using ubus
func (ns *NetworkService) RestartInterface(ctx context.Context, name string) error {
	// First bring down the interface
	_, err := ns.client.CallUbus(ctx, "network.interface", "down", map[string]interface{}{
		"interface": name,
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to bring down interface %s: %w", name, err)
	}

	// Then bring it back up
	_, err = ns.client.CallUbus(ctx, "network.interface", "up", map[string]interface{}{
		"interface": name,
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to bring up interface %s: %w", name, err)
	}

	return nil
}

// GetWifiConfig retrieves WiFi configuration from UCI
func (ns *NetworkService) GetWifiConfig(ctx context.Context) ([]WifiConfig, error) {
	// Get wireless config from UCI like LuCI does
	resultData, err := ns.client.CallUbus(ctx, "uci", "get", map[string]interface{}{
		"config": "wireless",
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get WiFi config: %w", err)
	}

	// Parse UCI wireless config
	uciConfig := resultData

	// Try "sections" first, then "values" (UCI returns "values")
	var sections map[string]interface{}
	if secs, ok := uciConfig["sections"].(map[string]interface{}); ok {
		sections = secs
	} else if vals, ok := uciConfig["values"].(map[string]interface{}); ok {
		sections = vals
	} else {
		// Fallback to direct structure
		sections = uciConfig
	}

	var wifiConfigs []WifiConfig
	for sectionName, sectionData := range sections {
		section, ok := sectionData.(map[string]interface{})
		if !ok {
			continue
		}

		// Check if this is a wifi-device or wifi-iface section
		if sectionType, ok := section[".type"].(string); ok {
			if sectionType == "wifi-device" || sectionType == "wifi-iface" {
				wifi := WifiConfig{
					Device: sectionName,
				}

				if val, ok := section["device"].(string); ok {
					wifi.Device = val
				}
				if val, ok := section["ssid"].(string); ok {
					wifi.SSID = val
				}
				if val, ok := section["encryption"].(string); ok {
					wifi.Encryption = val
				}
				if val, ok := section["key"].(string); ok {
					wifi.Key = val
				}
				if val, ok := section["mode"].(string); ok {
					wifi.Mode = val
				}
				if val, ok := section["channel"].(string); ok {
					fmt.Sscanf(val, "%d", &wifi.Channel)
				}
				if val, ok := section["disabled"].(string); ok {
					wifi.Disabled = val == "1" || val == "true"
				}

				wifiConfigs = append(wifiConfigs, wifi)
			}
		}
	}

	return wifiConfigs, nil
}

// SetWifiConfig sets WiFi configuration
func (ns *NetworkService) SetWifiConfig(ctx context.Context, wifi *WifiConfig) error {
	options := map[string]string{
		"ssid":       wifi.SSID,
		"encryption": wifi.Encryption,
		"key":        wifi.Key,
		"mode":       wifi.Mode,
	}

	// Set the WiFi config
	err := ns.client.SetUCIConfig(ctx, "wireless", wifi.Device, options)
	if err != nil {
		return fmt.Errorf("failed to set WiFi config: %w", err)
	}

	// Commit wireless configuration
	err = ns.client.CommitUCI(ctx, "wireless")
	if err != nil {
		return fmt.Errorf("failed to commit wireless config: %w", err)
	}

	// Reload wireless service
	_, err = ns.client.CallUbus(ctx, "service", "reload", map[string]interface{}{
		"name": "network",
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to reload network service: %w", err)
	}

	return nil
}

// GetDHCPLeases retrieves DHCP lease information by reading /etc/dhcp.leases
func (ns *NetworkService) GetDHCPLeases(ctx context.Context) ([]DHCPLease, error) {
	// Read DHCP leases file via ubus file.exec
	resultData, err := ns.client.CallUbus(ctx, "file", "read", map[string]interface{}{
		"path": "/etc/dhcp.leases",
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get DHCP leases: %w", err)
	}

	content, ok := resultData["data"].(string)
	if !ok {
		return nil, nil
	}

	// Parse /etc/dhcp.leases format:
	// timestamp MAC address IP address hostname client_id
	var leases []DHCPLease
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 4 {
			lease := DHCPLease{
				IPAddress:  fields[2],
				MACAddress: fields[1],
				Hostname:   fields[3],
			}
			// Parse timestamp
			if ts, err := strconv.ParseInt(fields[0], 10, 64); err == nil {
				lease.Expires = int(ts)
			}
			leases = append(leases, lease)
		}
	}

	return leases, nil
}

// RestartNetwork restarts the entire network service using ubus
func (ns *NetworkService) RestartNetwork(ctx context.Context) error {
	// Restart the network service via ubus
	_, err := ns.client.CallUbus(ctx, "service", "restart", map[string]interface{}{
		"name": "network",
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to restart network service: %w", err)
	}

	return nil
}

// ReloadNetwork reloads network configuration without restarting (via UCI commit)
func (ns *NetworkService) ReloadNetwork(ctx context.Context) error {
	// Commit network configuration
	err := ns.client.CommitUCI(ctx, "network")
	if err != nil {
		return fmt.Errorf("failed to commit network config: %w", err)
	}

	// Reload network service
	_, err = ns.client.CallUbus(ctx, "service", "reload", map[string]interface{}{
		"name": "network",
	}, nil)
	if err != nil {
		return fmt.Errorf("failed to reload network service: %w", err)
	}

	return nil
}
