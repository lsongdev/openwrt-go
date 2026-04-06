package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/lsongdev/openwrt-go/openwrt"
)

func main() {
	// Create OpenWrt client
	client := openwrt.NewClient(
		"http://192.168.1.1",
		openwrt.WithCredentials("root", "password"),
		openwrt.WithTimeout(30*time.Second),
	)

	ctx := context.Background()

	// Login
	err := client.Login(ctx)
	if err != nil {
		log.Fatalf("Failed to login: %v", err)
	}
	defer client.Logout(ctx)

	// Get system info
	fmt.Println("=== System Information ===")
	sysInfo, err := client.GetSystemInfo(ctx)
	if err != nil {
		log.Printf("Failed to get system info: %v", err)
	} else {
		fmt.Printf("Uptime: %d seconds (%.2f days)\n", sysInfo.Uptime, float64(sysInfo.Uptime)/86400)
		fmt.Printf("Load Average: %v\n", sysInfo.LoadAvg)
		fmt.Printf("Memory: Total=%s, Free=%s, Available=%s, Cached=%s\n",
			formatBytes(sysInfo.MemoryTotal),
			formatBytes(sysInfo.MemoryFree),
			formatBytes(sysInfo.MemoryAvail),
			formatBytes(sysInfo.MemoryCached),
		)
		fmt.Printf("Root FS: Total=%s, Used=%s, Free=%s\n",
			formatBytes(sysInfo.RootTotal),
			formatBytes(sysInfo.RootUsed),
			formatBytes(sysInfo.RootFree),
		)
		fmt.Printf("TMP FS: Total=%s, Used=%s, Free=%s\n",
			formatBytes(sysInfo.TmpTotal),
			formatBytes(sysInfo.TmpUsed),
			formatBytes(sysInfo.TmpFree),
		)
		if sysInfo.SwapTotal > 0 {
			fmt.Printf("Swap: Total=%s, Free=%s\n",
				formatBytes(sysInfo.SwapTotal),
				formatBytes(sysInfo.SwapFree),
			)
		}
	}

	// List packages
	fmt.Println("\n=== Packages ===")
	packages, err := client.ListPackages(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list packages: %v (package manager may not be available)", err)
	} else if len(packages) > 0 {
		fmt.Printf("Total packages: %d\n", len(packages))
		// Show first 5 packages
		count := 0
		for _, pkg := range packages {
			if count >= 5 {
				break
			}
			fmt.Printf("- %s (v%s) [%s]\n", pkg.Name, pkg.Version,
				map[bool]string{true: "installed", false: "available"}[pkg.Installed])
			count++
		}
	} else {
		fmt.Println("No packages available or package manager not installed")
	}

	// Network operations
	fmt.Println("\n=== Network Interfaces ===")
	networkSvc := openwrt.NewNetworkService(client)

	interfaces, err := networkSvc.ListInterfaces(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list interfaces: %v (ACL may need to be configured)", err)
	} else {
		for _, iface := range interfaces {
			fmt.Printf("Interface: %s\n", iface.Interface)
			fmt.Printf("  Protocol: %s\n", iface.Proto)
			fmt.Printf("  IP: %s\n", iface.IPAddr)
			fmt.Printf("  Netmask: %s\n", iface.Netmask)
			fmt.Printf("  Gateway: %s\n", iface.Gateway)
		}
	}

	// Service management
	fmt.Println("\n=== Service Management ===")
	services, err := client.ListServices(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list services: %v", err)
	} else {
		fmt.Printf("Total services: %d\n", len(services))
		// Show some key services
		serviceNames := []string{"network", "firewall", "dnsmasq", "dropbear", "uhttpd"}
		for _, svcName := range serviceNames {
			svc, err := client.GetServiceStatus(ctx, svcName)
			if err != nil {
				fmt.Printf("  %s: error getting status\n", svcName)
			} else {
				status := "stopped"
				if svc.Running {
					status = "running"
				}
				enabled := "disabled"
				if svc.Enabled {
					enabled = "enabled"
				}
				fmt.Printf("  %s: %s (%s)\n", svcName, status, enabled)
			}
		}
	}

	// Get WiFi config
	fmt.Println("\n=== WiFi Configuration ===")
	wifiConfigs, err := networkSvc.GetWifiConfig(ctx)
	if err != nil {
		log.Printf("Warning: Failed to get WiFi config: %v (ACL may need to be configured)", err)
	} else if len(wifiConfigs) > 0 {
		for _, wifi := range wifiConfigs {
			fmt.Printf("Device: %s\n", wifi.Device)
			fmt.Printf("  SSID: %s\n", wifi.SSID)
			fmt.Printf("  Encryption: %s\n", wifi.Encryption)
			fmt.Printf("  Mode: %s\n", wifi.Mode)
		}
	} else {
		fmt.Println("No WiFi devices configured")
	}

	// Get DHCP leases
	fmt.Println("\n=== DHCP Leases ===")
	leases, err := networkSvc.GetDHCPLeases(ctx)
	if err != nil {
		log.Printf("Warning: Failed to get DHCP leases: %v", err)
	} else if len(leases) > 0 {
		for _, lease := range leases {
			fmt.Printf("IP: %s, MAC: %s, Hostname: %s\n",
				lease.IPAddress, lease.MACAddress, lease.Hostname)
		}
	} else {
		fmt.Println("No DHCP leases found")
	}

	// Firewall operations
	fmt.Println("\n=== Firewall Rules ===")
	firewallSvc := openwrt.NewFirewallService(client)

	rules, err := firewallSvc.ListRules(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list firewall rules: %v (ACL may need to be configured)", err)
	} else if len(rules) > 0 {
		for _, rule := range rules {
			fmt.Printf("Rule: %s\n", rule.Name)
			fmt.Printf("  Source: %s -> Dest: %s\n", rule.Src, rule.Dest)
			fmt.Printf("  Port: %s, Proto: %s\n", rule.DestPort, rule.Proto)
			fmt.Printf("  Target: %s\n", rule.Target)
		}
	} else {
		fmt.Println("No firewall rules found or access denied")
	}

	// List firewall zones
	fmt.Println("\n=== Firewall Zones ===")
	zones, err := firewallSvc.ListZones(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list firewall zones: %v (ACL may need to be configured)", err)
	} else if len(zones) > 0 {
		for _, zone := range zones {
			fmt.Printf("Zone: %s\n", zone.Name)
			fmt.Printf("  Networks: %v\n", zone.Network)
			fmt.Printf("  Input: %s, Output: %s, Forward: %s\n",
				zone.Input, zone.Output, zone.Forward)
		}
	} else {
		fmt.Println("No firewall zones found or access denied")
	}

	// List port forwards
	fmt.Println("\n=== Port Forwards ===")
	forwards, err := firewallSvc.ListPortForwards(ctx)
	if err != nil {
		log.Printf("Warning: Failed to list port forwards: %v (ACL may need to be configured)", err)
	} else if len(forwards) > 0 {
		for _, pf := range forwards {
			fmt.Printf("Forward: %s\n", pf.Name)
			fmt.Printf("  %s:%s -> %s:%s (%s)\n",
				pf.Src, pf.SrcDport, pf.DestIP, pf.DestPort, pf.Proto)
		}
	} else {
		fmt.Println("No port forwards found or access denied")
	}

	// Example: Add a new firewall rule (commented out)
	/*
		newRule := &openwrt.FirewallRule{
			Name:     "allow-http",
			Src:      "wan",
			Dest:     "lan",
			DestPort: "80",
			Proto:    "tcp",
			Target:   "ACCEPT",
			Enabled:  true,
		}
		err = firewallSvc.AddRule(ctx, newRule)
		if err != nil {
			log.Printf("Failed to add firewall rule: %v", err)
		} else {
			// Reload firewall to apply changes
			err = firewallSvc.ReloadFirewall(ctx)
			if err != nil {
				log.Printf("Failed to reload firewall: %v", err)
			}
		}
	*/

	// Example: Service management (commented out)
	/*
		// Restart network service
		err = client.RestartService(ctx, "network")
		if err != nil {
			log.Printf("Failed to restart network: %v", err)
		}

		// Enable dnsmasq to start on boot
		err = client.EnableService(ctx, "dnsmasq")
		if err != nil {
			log.Printf("Failed to enable dnsmasq: %v", err)
		}
	*/

	// Example: UCI operations (commented out)
	/*
		// Add a new DHCP reservation
		err = client.AddUCISection(ctx, "dhcp", "host", map[string]string{
			"name":       "mydevice",
			"mac":        "00:11:22:33:44:55",
			"ip":         "192.168.1.100",
		})
		if err != nil {
			log.Printf("Failed to add DHCP reservation: %v", err)
		} else {
			// Commit changes
			err = client.CommitUCI(ctx, "dhcp")
			if err != nil {
				log.Printf("Failed to commit DHCP config: %v", err)
			}
		}

		// Delete a UCI section
		err = client.DeleteUCISection(ctx, "firewall", "old-rule")
		if err != nil {
			log.Printf("Failed to delete firewall rule: %v", err)
		}
	*/

	fmt.Println("\nDone!")
}

// formatBytes formats bytes into human-readable format
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
