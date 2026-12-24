---
layout: default
title: "Chapter 25: Settings Management"
parent: "VI. Operational Excellence, Debugging, and AI Integration"
nav_order: 7
---

The `settings` command lets you view and configure ForkliftController settings directly from the command line. You can inspect current values, enable feature flags, tune performance parameters, adjust container resource limits, and revert any setting to its default. All command examples are verified against the implementation.

## Overview

ForkliftController configuration is stored in the ForkliftController custom resource. The `settings` command provides a convenient interface to read and write individual settings without manually editing YAML.

Settings are organized into categories:

| **Category** | **Description** |
|--------------|-----------------|
| image | Container images (VDDK, virt-v2v, custom FQINs) |
| feature | Feature flags (warm migration, copy offload, live migration, MCP server) |
| performance | Performance tuning (max concurrent VMs, precopy interval, timeouts) |
| debug | Debugging (controller log level) |
| virt-v2v | virt-v2v container resource limits and extra arguments |
| populator | Volume populator container resources |
| hook | Hook container resources |
| ova | OVA provider server container resources |
| hyperv | HyperV provider server container resources |
| mcp-server | MCP server integration settings (Lightspeed) |
| aap | Ansible Automation Platform connection and authentication |

Settings are discovered from the **installed ForkliftController CRD** at runtime, so the available fields, types, and defaults always match the operator version in use on the connected cluster — there is no built-in snapshot to go stale. Unknown or newly added fields show up automatically under the `unclassified` category.

Two views are available:

- **Default view** (`kubectl mtv settings`): the operator's **feature flags** (the `feature` category) — 23 settings today: `controller_ovirt_warm_migration`, `controller_retain_populator_pods`, `controller_retain_precopy_importer_pods`, `controller_static_udn_ip_addresses`, `controller_vsphere_incremental_backup`, `feature_auth_required`, `feature_cli_download`, `feature_copy_appliance`, `feature_copy_offload`, `feature_mcp_server`, `feature_ocp_live_migration`, `feature_ova_appliance_management`, `feature_split_virt_customize`, `feature_ui_plugin`, `feature_use_conversion_cr`, `feature_validation`, `feature_vmware_system_serial_number`, `feature_volume_populator`, `feature_vsphere_vmware_driver_removal`, `feature_windows_registry_network_config`, `feature_windows_wait_for_reboot`, `feature_xfs_repair_ignore`, `wait_for_final_snapshot_consolidation`.
- **All view** (`kubectl mtv settings --all`): every setting present in the installed CRD, including hidden ones (AAP, container images, resource limits, and more).

> **Note:** Setting *values* and *defaults* in this chapter are illustrative. Run `kubectl mtv settings --output json` (or `--all`) to see the exact values and defaults for the installed operator version.

## Subcommands

### View Settings

```bash
# View the feature flags
kubectl mtv settings

# Equivalent explicit form
kubectl mtv settings get

# View every setting in the installed CRD, including hidden ones
kubectl mtv settings --all
```

### Get a Specific Setting

```bash
kubectl mtv settings get --setting controller_max_vm_inflight
```

### Set a Setting Value

```bash
kubectl mtv settings set --setting controller_max_vm_inflight --value 30
```

### Unset a Setting (Revert to Default)

```bash
kubectl mtv settings unset --setting controller_max_vm_inflight
```

## Flags

| **Flag** | **Short** | **Default** | **Description** |
|----------|-----------|-------------|-----------------|
| `--output` | `-o` | `table` | Output format: `table`, `json`, `yaml`, `markdown` |
| `--all` | | `false` | Show every setting in the installed CRD, including hidden ones (not just the feature flags) |

## Commonly Used Settings

> Most settings below require `--all` — the default view shows only the feature flags (the `feature` category): `controller_ovirt_warm_migration`, `controller_retain_populator_pods`, `controller_retain_precopy_importer_pods`, `controller_static_udn_ip_addresses`, `controller_vsphere_incremental_backup`, `feature_auth_required`, `feature_cli_download`, `feature_copy_appliance`, `feature_copy_offload`, `feature_mcp_server`, `feature_ocp_live_migration`, `feature_ova_appliance_management`, `feature_split_virt_customize`, `feature_ui_plugin`, `feature_use_conversion_cr`, `feature_validation`, `feature_vmware_system_serial_number`, `feature_volume_populator`, `feature_vsphere_vmware_driver_removal`, `feature_windows_registry_network_config`, `feature_windows_wait_for_reboot`, `feature_xfs_repair_ignore`, `wait_for_final_snapshot_consolidation``.

### Feature Flags

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `feature_copy_offload` | bool | true | Enable storage array offload (XCOPY) — default view |
| `feature_ocp_live_migration` | bool | true | Enable cross-cluster OpenShift live migration — default view |
| `feature_ova_appliance_management` | bool | true | Enable appliance management for OVF-based providers — default view |
| `feature_windows_registry_network_config` | bool | false | Enable Windows registry-based network configuration — default view |
| `feature_windows_wait_for_reboot` | bool | true | Wait for Windows VM reboot after migration — default view |
| `feature_mcp_server` | bool | false | Enable MCP server feature in the operator — default view |
| `feature_copy_appliance` | bool | false | Enable copy-appliance based disk transfer for vSphere (alternative to VDDK/NBD) — default view |
| `feature_vmware_system_serial_number` | bool | true | Use VMware system serial number for migrated VMs — default view |
| `controller_vsphere_incremental_backup` | bool | true | Enable CBT-based warm migration for vSphere — default view |
| `controller_ovirt_warm_migration` | bool | true | Enable warm migration from oVirt — default view |
| `feature_vsphere_vmware_driver_removal` | bool | false | Enable VMware driver removal during vSphere migrations — default view |
| `controller_static_udn_ip_addresses` | bool | true | Assign static IPs to the default pod network interface in UDN-enabled namespaces (OCP 4.20+) — default view |

### Performance Tuning

These settings are hidden in the default view; use `--all` to see them.

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `controller_max_vm_inflight` | int | 20 | Maximum concurrent VM migrations |
| `controller_precopy_interval` | int | 60 | Minutes between warm migration precopies |
| `controller_max_concurrent_reconciles` | int | 10 | Maximum concurrent controller reconciles |
| `controller_snapshot_removal_timeout_minuts` | int | 120 | Timeout for snapshot removal (minutes) |
| `controller_filesystem_overhead` | int | 10 | Filesystem overhead percentage |
| `controller_multus_network_name_always_qualified` | bool | false | Always qualify Multus network names with namespace (namespace/name format) |

### Container Images

These settings are hidden in the default view; use `--all` to see them.

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `vddk_image` | string | (empty) | VDDK container image for vSphere migrations |
| `virt_v2v_image_fqin` | string | (empty) | Custom virt-v2v container image |

### Container Resources (virt-v2v)

Hidden in the default view; use `--all`.

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `virt_v2v_container_limits_cpu` | string | 4000m | virt-v2v container CPU limit |
| `virt_v2v_container_limits_memory` | string | 8Gi | virt-v2v container memory limit |
| `virt_v2v_container_requests_cpu` | string | 1000m | virt-v2v container CPU request |
| `virt_v2v_container_requests_memory` | string | 1Gi | virt-v2v container memory request |

### Debugging

Hidden in the default view; use `--all`.

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `controller_log_level` | int | 3 | Controller log verbosity (0-9) |

### MCP Server

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `feature_mcp_server` | bool | false | Enable MCP server feature in the operator — default view |
| `mcp_server_lightspeed_integration` | bool | true | Enable Lightspeed integration for MCP server — `--all` |
| `mcp_server_lightspeed_set_mcp_gate` | bool | false | Set MCP gate for Lightspeed — `--all` |

### AAP (Ansible Automation Platform)

Hidden in the default view; use `--all`.

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `aap_url` | string | (empty) | Base URL for the AAP server |
| `aap_token_secret_name` | string | (empty) | Name of the Secret containing the AAP API token |
| `aap_timeout` | int | (unset) | Default timeout in seconds for AAP job polling |
| `aap_insecure_skip_verify` | bool | false | Skip TLS certificate verification for AAP |
| `aap_ca_secret_name` | string | (empty) | Name of the Secret containing a custom CA for AAP |

See [Chapter 29: AAP Integration](29-aap-integration.md) for full AAP setup and usage documentation.

### Additional Settings (`--all`)

The following settings are hidden in the default view and available via `--all` (and via `settings set` / `settings unset`):

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `inventory_service_scheme` | string | https | Scheme used to reach the inventory service (`http` or `https`) |
| `controller_cors_allowed_origins` | list | (empty) | CORS allowed origins for the inventory/provider web API (space- or comma-separated; rendered as a space-separated list) |
| `controller_policy_agent_worker_limit` | int | 10 | Policy agent worker limit |
| `controller_provider_pending_timeout_seconds` | int | 120 | Provider validation pending timeout (seconds) |
| `controller_vsphere_tag_fetch_concurrency` | int | 10 | vSphere tag fetch concurrency |
| `controller_importer_retry` | int | 3 | Importer pod retry limit |
| `controller_hook_retry` | int | 3 | Hook job failure/retry limit |
| `controller_conversion_pod_pending_timeout` | int | 5 | Minutes a conversion pod may stay Pending before it is failed (`0` disables) |
| `controller_stale_conversion_timeout` | int | 180 | Seconds to wait for a stale conversion pod/CR to terminate before force-deleting it |
| `controller_hyperv_warm_copy_scratch_factor` | float | 0.3 | HyperV warm-copy delta staging ephemeral-storage request as a fraction of the largest PVC capacity (must be > 0) |
| `controller_netapp_shift_disk_perms_init_requests_cpu` | string | 10m | NetApp Shift disk-permission init container CPU request |
| `controller_netapp_shift_disk_perms_init_requests_memory` | string | 32Mi | NetApp Shift disk-permission init container memory request |
| `controller_netapp_shift_disk_perms_init_limits_cpu` | string | 200m | NetApp Shift disk-permission init container CPU limit |
| `controller_netapp_shift_disk_perms_init_limits_memory` | string | 64Mi | NetApp Shift disk-permission init container memory limit |
| `populator_nutanix_nfs_image_fqin` | string | (empty) | Nutanix NFS populator image |
| `populator_nutanix_http_image_fqin` | string | (empty) | Nutanix HTTP populator image |
| `populator_nutanix_http_container_limits_memory` | string | 512Mi | Nutanix HTTP Volume Populator memory limit |
| `populator_nutanix_http_container_requests_memory` | string | 128Mi | Nutanix HTTP Volume Populator memory request |
| `controller_nutanix_http_max_inflight_central` | int | 2 | Max concurrent Nutanix HTTP populator downloads per Prism Central provider |
| `controller_nutanix_http_max_inflight_element` | int | 10 | Max concurrent Nutanix HTTP populator downloads per Prism Element provider |
| `deep_inspection_container_limits_cpu` | string | 2000m | Deep inspection CPU limit |
| `deep_inspection_container_limits_memory` | string | 4Gi | Deep inspection memory limit |
| `deep_inspection_container_requests_cpu` | string | 100m | Deep inspection CPU request |
| `deep_inspection_container_requests_memory` | string | 512Mi | Deep inspection memory request |

Float values are plain numbers (e.g. `0.5`). List values accept whitespace- or comma-separated items:

```bash
kubectl mtv settings set --setting controller_cors_allowed_origins \
  --value "https://console.example.com https://ops.example.com"
kubectl mtv settings set --setting controller_hyperv_warm_copy_scratch_factor --value 0.5
```

### Copy Appliance Settings (`--all`)

When `feature_copy_appliance` is enabled, additional settings are available via `--all`. Note that `feature_copy_appliance` itself is visible in the default view:

| **Setting** | **Type** | **Default** | **Description** |
|-------------|----------|-------------|-----------------|
| `copy_appliance_template_builder_image_fqin` | string | (empty) | Builder image for copy appliance templates |
| `copy_appliance_template_base_disk_container_image_fqin` | string | (empty) | Base disk container image for copy appliance templates |
| `copy_appliance_template_cpu` | string | 2 | CPU cores for copy appliance template |
| `copy_appliance_template_memory_mib` | string | 4096 | Memory in MiB for copy appliance template |
| `copy_appliance_ssh_user` | string | root | SSH user for copy appliance connections |

```bash
# View copy-appliance settings
kubectl mtv settings --all | grep copy_appliance

# Configure copy appliance template resources
kubectl mtv settings set --setting copy_appliance_template_cpu --value 4
kubectl mtv settings set --setting copy_appliance_template_memory_mib --value 8192
```

## Default View vs `--all`

The `settings` command has two views:

- **Default** (`kubectl mtv settings` / `kubectl mtv settings get`): the operator's feature flags (the `feature` category). Everything else is hidden and only shown with `--all`.
- **All** (`--all`): every setting present in the installed ForkliftController CRD, including hidden ones — controller, inventory, API, UI plugin, validation, CLI download, OVA proxy container resources, ConfigMap names, and advanced options.

```bash
# Show the feature flags
kubectl mtv settings

# Show all settings present in the installed CRD, including hidden ones
kubectl mtv settings --all

# Get a specific setting
kubectl mtv settings get --setting inventory_container_limits_memory --all
```

`settings set` and `settings unset` work with any setting name present in the installed CRD. Setting names that do not exist in the installed CRD are rejected (`unknown setting: ...`), and values are validated against the CRD schema type before patching.

## Example Workflows

### View All Current Settings

```bash
kubectl mtv settings
```

### Check a Specific Value

```bash
kubectl mtv settings get --setting controller_max_vm_inflight
```

### Enable a Feature Flag

```bash
kubectl mtv settings set --setting feature_ocp_live_migration --value true
```

### Increase Concurrent VM Migrations

```bash
kubectl mtv settings set --setting controller_max_vm_inflight --value 40
```

### Increase virt-v2v Memory for Large VMs

```bash
kubectl mtv settings set --setting virt_v2v_container_limits_memory --value 16Gi
kubectl mtv settings set --setting virt_v2v_container_requests_memory --value 4Gi
```

### Raise Controller Log Level for Debugging

```bash
kubectl mtv settings set --setting controller_log_level --value 5
```

### Revert a Setting to Its Default

```bash
kubectl mtv settings unset --setting controller_max_vm_inflight
```

### Export Settings as JSON

```bash
kubectl mtv settings --output json
```

## Next Steps

After configuring settings:

1. **Verify System Health**: Confirm the system is operating correctly in [Chapter 24: System Health Checks](../24-system-health-checks)
2. **Review Command Reference**: See all available commands in [Chapter 26: Command Reference](../26-command-reference)

---

*Previous: [Chapter 24: System Health Checks](../24-system-health-checks)*
*Next: [Chapter 26: Command Reference](../26-command-reference)*
