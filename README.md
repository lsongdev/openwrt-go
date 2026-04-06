# OpenWrt Go SDK

A Go SDK for interacting with OpenWrt routers using the same ubus RPC API as LuCI web interface.

## Overview

This library communicates with OpenWrt using the **ubus JSON-RPC API** (`/ubus` endpoint), which is the same backend that LuCI web interface uses. This ensures compatibility and consistency with LuCI's behavior.
 
## Installation

```bash
go get github.com/lsongdev/openwrt-go
```

## Features

- **System Management**: Retrieve system information, reboot, package management via opkg
- **Service Management**: Start/stop/restart/enable/disable services (network, firewall, dnsmasq, etc.)
- **Network Management**: Configure network interfaces, WiFi, DHCP with proper service reload
- **Firewall Management**: Manage firewall rules, zones, port forwarding with reload support
- **UCI Configuration**: Full UCI operations including get, set, add, delete, rename, commit

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/lsongdev/openwrt-go/openwrt"
)

func main() {
    // Create client
    client := openwrt.NewClient(
        "http://192.168.1.1",
        openwrt.WithCredentials("root", "password"),
    )

    ctx := context.Background()

    // Login
    err := client.Login(ctx)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Logout(ctx)

    // Get system info
    info, err := client.GetSystemInfo(ctx)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Connected to: %s\n", info.Hostname)
}
```

## API Reference

### Client

- `NewClient(baseURL, options...)` - Create a new OpenWrt client
- `Login(ctx)` - Authenticate with OpenWrt
- `Logout(ctx)` - Logout from OpenWrt
- `GetSystemInfo(ctx)` - Get system information
- `Reboot(ctx)` - Reboot the router (via ubus)
- `ListPackages(ctx)` - List available packages (via opkg)
- `InstallPackage(ctx, name)` - Install a package (via opkg)
- `RemovePackage(ctx, name)` - Remove a package (via opkg)
- `GetUCIConfig(ctx, config, section)` - Get UCI configuration
- `GetUCIConfigFull(ctx, config)` - Get entire UCI config file
- `SetUCIConfig(ctx, config, section, options)` - Set UCI configuration
- `AddUCISection(ctx, config, type, options)` - Add new UCI section
- `DeleteUCISection(ctx, config, section)` - Delete UCI section
- `RenameUCISection(ctx, config, old, new)` - Rename UCI section
- `RenameUCIOption(ctx, config, section, old, new)` - Rename UCI option
- `CommitUCI(ctx, config)` - Commit UCI changes

### Service Management

- `ListServices(ctx)` - List all services and their status
- `GetServiceStatus(ctx, name)` - Get specific service status
- `StartService(ctx, name)` - Start a service
- `StopService(ctx, name)` - Stop a service
- `RestartService(ctx, name)` - Restart a service
- `EnableService(ctx, name)` - Enable service to start on boot
- `DisableService(ctx, name)` - Disable service from starting on boot

### Network Service

- `ListInterfaces(ctx)` - List all network interfaces
- `GetInterface(ctx, name)` - Get specific interface
- `CreateInterface(ctx, iface)` - Create new interface
- `UpdateInterface(ctx, name, iface)` - Update interface
- `DeleteInterface(ctx, name)` - Delete interface (proper UCI delete)
- `RestartInterface(ctx, name)` - Restart interface (down/up via ubus)
- `GetWifiConfig(ctx)` - Get WiFi configuration
- `SetWifiConfig(ctx, wifi)` - Set WiFi configuration (with service reload)
- `GetDHCPLeases(ctx)` - Get DHCP leases
- `RestartNetwork(ctx)` - Restart network service
- `ReloadNetwork(ctx)` - Reload network configuration

### Firewall Service

- `ListRules(ctx)` - List firewall rules
- `AddRule(ctx, rule)` - Add firewall rule
- `UpdateRule(ctx, name, rule)` - Update firewall rule
- `DeleteRule(ctx, name)` - Delete firewall rule (proper UCI delete)
- `ListZones(ctx)` - List firewall zones
- `AddZone(ctx, zone)` - Add firewall zone
- `ListPortForwards(ctx)` - List port forwarding rules
- `AddPortForward(ctx, pf)` - Add port forwarding rule
- `RestartFirewall(ctx)` - Restart firewall service (with commit)
- `ReloadFirewall(ctx)` - Reload firewall configuration

## Examples

See the [examples](examples/) directory for more detailed usage examples.

## License

MIT License
