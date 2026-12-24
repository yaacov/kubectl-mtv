---
layout: default
title: "Chapter 26: Command Reference"
parent: "VII. Reference and Appendices"
nav_order: 1
---

This chapter provides a comprehensive reference for all `kubectl-mtv` commands, subcommands, and their flags. Commands are organized by functionality to help you quickly find the right tool for your migration tasks.

## Global Flags

These flags are available for all `kubectl-mtv` commands:

| **Flag** | **Short** | **Type** | **Default** | **Description** |
|----------|-----------|----------|-------------|-----------------|
| `--verbose` | `-v` | int | 0 | Verbose output level (0=silent, 1=info, 2=debug, 3=trace) |
| `--all-namespaces` | `-A` | bool | false | List resources across all namespaces |
| `--use-utc` | | bool | false | Format timestamps in UTC instead of local timezone |
| `--inventory-url` | `-i` | string | `$MTV_INVENTORY_URL` | Base URL for the inventory service |
| `--inventory-insecure-skip-tls` | | bool | `$MTV_INVENTORY_INSECURE_SKIP_TLS` | Skip TLS verification for inventory service connections |
| `--kubeconfig` | | string | | Path to the kubeconfig file |
| `--context` | | string | | The name of the kubeconfig context to use |
| `--namespace` | `-n` | string | | If present, the namespace scope for this CLI request |
| `--no-color` | | bool | `$NO_COLOR` | Disable colored output (also respects NO_COLOR env var) |

## Positional Name Shorthand

All commands that accept `--name` (`-M`) also accept the resource name as the
first positional argument. The two forms are mutually exclusive — use one or the
other, not both.

```bash
# These pairs are equivalent:
kubectl mtv get plan --name my-migration
kubectl mtv get plan my-migration

kubectl mtv describe provider --name vsphere-prod
kubectl mtv describe provider vsphere-prod

kubectl mtv delete plan --name old-plan
kubectl mtv delete plan old-plan

kubectl mtv start plan --name my-migration
kubectl mtv start plan my-migration
```

This shorthand works with every verb: `get`, `describe`, `create`, `delete`,
`patch`, `start`, `cancel`, `cutover`, `archive`, and `unarchive`.

## Resource Management Commands

### get - Retrieve Resources

Get various MTV resources including plans, providers, mappings, and inventory.

#### get plan [--name PLAN_NAME]

Retrieve migration plans.

```bash
kubectl mtv get plan [--name plan-name] [flags]
kubectl mtv get plans [flags]  # Alias
```

**Flags:**
- `--name, -M`: Plan name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--watch, -w`: Watch for changes
- `--vms`: Get VMs status in the migration plan (requires plan name)
- `--disk`: Get disk transfer status in the migration plan (requires plan name)
- `--vms-table`: Show all VMs across plans in a flat table with source/target inventory details
- `--query, -q`: Query filter using TSL syntax (works with plan list and `--vms-table`)
- `--inventory-url, -i`: Base URL for the inventory service

**VMs Table Examples:**

The `--vms-table` flag produces a flat table of all VMs across plans with columns: VM, SOURCE STATUS, SOURCE IP, TARGET, TARGET IP, TARGET STATUS, PLAN, PLAN STATUS, and PROGRESS.

```bash
# Show all VMs across all plans in a flat table
kubectl mtv get plans --vms-table

# Show VMs for a specific plan in a table
kubectl mtv get plan --name my-migration --vms-table

# Filter VMs table by plan status
kubectl mtv get plans --vms-table --query "where planStatus = 'Failed'"

# Filter VMs table by source power state
kubectl mtv get plans --vms-table --query "where sourceStatus = 'poweredOn'"

# Export VMs table as JSON
kubectl mtv get plans --vms-table --output json

# Watch VMs table for real-time updates
kubectl mtv get plans --vms-table --watch
```

#### get provider [--name PROVIDER_NAME]

Retrieve migration providers.

```bash
kubectl mtv get provider [--name provider-name] [flags]
kubectl mtv get providers [flags]  # Alias
```

**Flags:**
- `--name, -M`: Provider name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--query, -q`: Query filter using TSL syntax
- `--watch, -w`: Watch for changes

#### get mapping [--name MAPPING_NAME]

Retrieve network and storage mappings. Use `get mapping` to list all mappings, or use the `network`/`storage` subcommands to filter by type.

```bash
kubectl mtv get mapping [--name mapping-name] [flags]
kubectl mtv get mappings [flags]  # Alias
kubectl mtv get mapping network [--name mapping-name] [flags]
kubectl mtv get mapping storage [--name mapping-name] [flags]
```

**Flags:**
- `--name, -M`: Mapping name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--query, -q`: Query filter using TSL syntax
- `--watch, -w`: Watch for changes

**Examples:**
```bash
# List all mappings (network + storage)
kubectl mtv get mappings

# List only network mappings
kubectl mtv get mapping network

# List only storage mappings
kubectl mtv get mapping storage

# Get a specific network mapping
kubectl mtv get mapping network --name prod-networks
```

#### get host [--name HOST_NAME]

Retrieve migration hosts (ESXi hosts for vSphere).

```bash
kubectl mtv get hosts [flags]                    # List all hosts
kubectl mtv get host --name <host-name> [flags]  # Get specific host
```

**Flags:**
- `--name, -M`: Host name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--query, -q`: Query filter using TSL syntax
- `--watch, -w`: Watch for changes

#### get hook [--name HOOK_NAME]

Retrieve migration hooks.

```bash
kubectl mtv get hooks [flags]                    # List all hooks
kubectl mtv get hook --name <hook-name> [flags]  # Get specific hook
```

**Flags:**
- `--name, -M`: Hook name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--query, -q`: Query filter using TSL syntax
- `--watch, -w`: Watch for changes

#### get conversion [--name CONVERSION_NAME]

Retrieve Conversion CR resources (requires `feature_use_conversion_cr` setting enabled).

```bash
kubectl mtv get conversions [flags]                          # List all conversions
kubectl mtv get conversion --name <conversion-name> [flags]  # Get specific conversion
```

**Flags:**
- `--name, -M`: Conversion name (optional, omit to list all)
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--query, -q`: Query filter using TSL syntax (e.g., `"where phase = 'Running'"`)
- `--watch, -w`: Watch for changes

### get inventory - Query Provider Inventory

Get inventory resources from providers using the Tree Search Language (TSL) for advanced filtering.

The following table lists all 31 inventory resource types, grouped by provider:

| **Group** | **Resource** | **Aliases** | **Providers** |
|-----------|-------------|-------------|---------------|
| General | `vm` | `vms` | All |
| | `host` | `hosts` | vSphere, oVirt, Nutanix, Hyper-V |
| | `network` | `networks` | All |
| | `storage` | `storages` | All |
| | `datacenter` | `datacenters` | vSphere, oVirt |
| | `cluster` | `clusters` | vSphere, oVirt, Nutanix, Hyper-V |
| | `disk` | `disks` | vSphere, oVirt, Hyper-V |
| | `namespace` | `namespaces` | OpenShift |
| | `provider` | `providers` | All (inventory status) |
| vSphere | `datastore` | `datastores` | vSphere |
| | `folder` | `folders` | vSphere |
| | `vsphere-custom-field-def` | `vsphere-custom-field-defs`, `vsphere-customfielddefs` | vSphere |
| oVirt | `disk-profile` | `diskprofiles`, `disk-profiles` | oVirt |
| | `nic-profile` | `nicprofiles`, `nic-profiles` | oVirt |
| | `ovirt-server-cpu` | `ovirt-server-cpus`, `ovirt-servercpus` | oVirt |
| OpenStack | `instance` | `instances` | OpenStack |
| | `image` | `images` | OpenStack |
| | `flavor` | `flavors` | OpenStack |
| | `project` | `projects` | OpenStack |
| | `volume` | `volumes` | OpenStack |
| | `volume-type` | `volumetypes`, `volume-types` | OpenStack |
| | `snapshot` | `snapshots` | OpenStack |
| | `subnet` | `subnets` | OpenStack |
| | `openstack-region` | `openstack-regions` | OpenStack |
| Kubernetes | `pvc` | `pvcs`, `persistentvolumeclaims` | OpenShift |
| | `data-volume` | `datavolumes`, `data-volumes` | OpenShift |
| | `openshift-instance-type` | `openshift-instance-types`, `openshift-instancetypes` | OpenShift |
| | `openshift-cluster-instance-type` | `openshift-cluster-instance-types`, `openshift-clusterinstancetypes` | OpenShift |
| | `openshift-kubevirt` | `openshift-kubevirts` | OpenShift |
| EC2 | `ec2-instance` | `ec2-instances` | EC2 |
| | `ec2-volume` | `ec2-volumes` | EC2 |
| | `ec2-volume-type` | `ec2-volumetypes`, `ec2-volume-types` | EC2 |
| | `ec2-network` | `ec2-networks` | EC2 |
| | `ec2-snapshot` | `ec2-snapshots` | EC2 |
| Nutanix | `nutanix-image` | `nutanix-images` | Nutanix |
| AAP | `job-template` | `job-templates`, `jobtemplates` | AAP (controller-level) |

All inventory subcommands support these common flags:
- `--provider, -p`: Provider name (required, except for `job-template` and `provider`)
- `--query, -q`: TSL query filter
- `--output, -o`: Output format (table, json, yaml, markdown; `planvms` for VMs)
- `--watch, -w`: Watch for changes
- `--extended`: Show extended information (where supported)

#### get inventory vms --provider PROVIDER_NAME

Retrieve virtual machines from provider inventory.

```bash
kubectl mtv get inventory vms --provider <provider-name> [flags]
```

**Flags:**
- `--provider, -p`: Provider name (required)
- `--query, -q`: [TSL](../27-tsl-tree-search-language-reference) query filter (e.g., "where powerState = 'poweredOn'")
- `--output, -o`: Output format (table, json, yaml, markdown, planvms)
- `--watch, -w`: Watch for changes
- `--templates`: Include vSphere templates in the listing (marked `isTemplate: true`); hidden by default
- `--inventory-url`: Inventory service URL override

**Examples:**
```bash
# List all VMs
kubectl mtv get inventory vms --provider my-vsphere-provider

# Filter powered-on VMs with more than 4GB RAM
kubectl mtv get inventory vms --provider my-vsphere-provider --query "where powerState = 'poweredOn' and memory.size > 4096"

# Export VMs in planvms format for migration planning
kubectl mtv get inventory vms --provider my-vsphere-provider --output planvms > vms.yaml

# List vSphere templates (hidden by default)
kubectl mtv get inventory vms --provider my-vsphere-provider --templates --query "where isTemplate = true"
```

#### get inventory networks --provider PROVIDER_NAME

Retrieve networks from provider inventory.

```bash
kubectl mtv get inventory networks --provider <provider-name> [flags]
```

#### get inventory storages --provider PROVIDER_NAME

Retrieve storage resources from provider inventory.

```bash
kubectl mtv get inventory storages --provider <provider-name> [flags]
```

#### get inventory hosts --provider PROVIDER_NAME

Retrieve hosts from provider inventory.

```bash
kubectl mtv get inventory hosts --provider <provider-name> [flags]
```

#### get inventory namespaces --provider PROVIDER_NAME

Retrieve namespaces from provider inventory.

```bash
kubectl mtv get inventory namespaces --provider <provider-name> [flags]
```

#### get inventory job-template

Retrieve AAP (Ansible Automation Platform) job templates from the inventory service. Requires AAP to be configured on the ForkliftController (`aap_url` and `aap_token_secret_name` settings).

```bash
kubectl mtv get inventory job-template [flags]
```

**Flags:**
- `--query, -q`: TSL query filter (e.g., `"where name ~= 'migration.*'"`)
- `--output, -o`: Output format (table, json, yaml, markdown)

**Examples:**
```bash
# List all AAP job templates
kubectl mtv get inventory job-template

# Filter by name
kubectl mtv get inventory job-template --query "where name ~= 'pre-.*'"

# Output as JSON
kubectl mtv get inventory job-template --output json
```

All inventory subcommands support the same flags as `get inventory vms`.

### describe - Detailed Resource Information

Get detailed information about specific resources.

#### describe plan --name PLAN_NAME

```bash
kubectl mtv describe plan --name <plan-name> [flags]
```

**Flags:**
- `--name, -M`: Plan name (required)
- `--with-vms`: Include list of VMs in the plan specification
- `--vm`: VM name to describe (switches to VM description mode)
- `--watch, -w`: Watch VM status with live updates (only when --vm is used)
- `--diagnostics, -D`: Include diagnostics (pod logs, events, configuration context)
- `--scan-log-lines`: Number of log lines to scan for diagnostics (default: 500, max: 10000)
- `--show-log-lines`: Number of log lines to display in diagnostics output (default: 10, max: 500)
- `--output, -o`: Output format (table, json, yaml, markdown)

#### describe provider --name PROVIDER_NAME

```bash
kubectl mtv describe provider --name <provider-name> [flags]
```

**Flags:**
- `--name, -M`: Provider name (required)
- `--output, -o`: Output format (table, json, yaml, markdown)

#### describe mapping network --name NAME / describe mapping storage --name NAME

```bash
kubectl mtv describe mapping network --name <mapping-name> [flags]
kubectl mtv describe mapping storage --name <mapping-name> [flags]
```

**Flags:**
- `--name, -M`: Mapping name (required)
- `--output, -o`: Output format (table, json, yaml, markdown)

#### describe host --name HOST_NAME

```bash
kubectl mtv describe host --name <host-name> [flags]
```

**Flags:**
- `--name, -M`: Host name (required)
- `--output, -o`: Output format (table, json, yaml, markdown)

#### describe hook --name HOOK_NAME

```bash
kubectl mtv describe hook --name <hook-name> [flags]
```

**Flags:**
- `--name, -M`: Hook name (required)
- `--output, -o`: Output format (table, json, yaml, markdown)

#### describe conversion --name CONVERSION_NAME

Display detailed information about a Conversion resource including spec, status, phase, snapshot state, inspection results, and conditions.

```bash
kubectl mtv describe conversion --name <conversion-name> [flags]
```

**Flags:**
- `--name, -M`: Conversion name (required)
- `--output, -o`: Output format (table, json, yaml, markdown)

### delete - Remove Resources

Delete MTV resources. To delete multiple resources at once, pass a comma-separated
list to `--name, -M` (e.g., `--name plan1,plan2,plan3`). You can also use `--names` as an
alias for `--name`.

#### delete plan --name PLAN_NAME

```bash
kubectl mtv delete plan --name <plan-name> [flags]
```

**Flags:**
- `--name, -M`: Plan name(s) to delete (comma-separated)
- `--all`: Delete all migration plans in the namespace
- `--skip-archive`: Skip archiving and delete the plan immediately
- `--clean-all`: Archive, delete VMs on failed migration, then delete

#### delete provider --name PROVIDER_NAME

```bash
kubectl mtv delete provider --name <provider-name> [flags]
```

#### delete mapping network --name NAME / delete mapping storage --name NAME

```bash
kubectl mtv delete mapping network --name <mapping-name> [flags]
kubectl mtv delete mapping storage --name <mapping-name> [flags]
```

#### delete host --name HOST_NAME

```bash
kubectl mtv delete host --name <host-name> [flags]
```

#### delete hook --name HOOK_NAME

```bash
kubectl mtv delete hook --name <hook-name> [flags]
```

## Resource Creation Commands

### create - Create New Resources

Create various MTV resources.

#### create provider --name PROVIDER_NAME

Create a new migration provider.

```bash
kubectl mtv create provider --name <name> [flags]
```

**Common Flags:**
- `--type, -t`: Provider type (openshift, vsphere, ovirt, openstack, ova, ec2, azure, hyperv)
- `--secret`: Secret containing provider credentials (name or namespace/name)
- `--url, -U`: Provider URL (omit for local OpenShift host provider)
- `--username, -u`: Provider credentials username
- `--password, -p`: Provider credentials password
- `--cacert`: Provider CA certificate (use @filename to load from file)
- `--provider-insecure-skip-tls`: Skip TLS verification when connecting to the provider
- `--dry-run`: Output Provider CR(s) to stdout instead of creating them
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when `--dry-run` is used

**OpenShift Provider Flags:**
- `--provider-token, -T`: Provider authentication token

**vSphere Provider Flags:**
- `--vddk-init-image`: Virtual Disk Development Kit (VDDK) container init image path
- `--sdk-endpoint`: SDK endpoint type for vSphere provider (vcenter or esxi)
- `--use-vddk-aio-optimization`: Enable VDDK AIO optimization for vSphere provider
- `--vddk-buf-size-in-64k`: VDDK buffer size in 64K units
- `--vddk-buf-count`: VDDK buffer count
- `--esxi-clone-method`: ESXi clone method (vib or ssh)

**OpenStack Provider Flags:**
- `--provider-domain-name`: OpenStack domain name
- `--provider-project-name`: OpenStack project name
- `--provider-region-name`: OpenStack region name
- `--region`: Alias for `--provider-region-name`

**EC2 Provider Flags:**
- `--ec2-region`: AWS region where source EC2 instances are located
- `--target-region`: Target region for migrations (defaults to provider region)
- `--target-az`: Target availability zone for migrations (auto-detected from worker nodes if omitted)
- `--target-access-key-id`: Target AWS account access key ID (for cross-account migrations)
- `--target-secret-access-key`: Target AWS account secret access key (for cross-account migrations)
- `--auto-target-credentials`: Automatically fetch target AWS credentials from cluster

**Azure Provider Flags:**
- `--azure-tenant-id`: Azure AD tenant ID (credential, stored in secret)
- `--azure-subscription-id`: Azure subscription ID containing source VMs (credential, stored in secret)
- `--azure-client-id`: Azure service principal application (client) ID (credential, stored in secret)
- `--azure-client-secret`: Azure service principal secret (credential, stored in secret)
- `--azure-resource-group`: Azure resource group containing source VMs (optional credential, stored in secret; omit to inventory the whole subscription)
- `--azure-target-region`: Target region for cross-region migrations (optional, stored in settings)
- `--azure-snapshot-sku`: Snapshot SKU (Standard_LRS, Standard_ZRS, Premium_LRS; default: Standard_ZRS; stored in settings)
- `--azure-snapshot-resource-group`: Resource group for snapshots (required when `--azure-resource-group` is omitted; stored in settings)
- `--azure-volume-snapshot-class`: VolumeSnapshotClass name override (optional, stored in settings)

**HyperV Provider Flags:**
- `--smb-url`: SMB share URL for HyperV (e.g., //server/share)
- `--smb-user`: SMB username (defaults to HyperV username)
- `--smb-password`: SMB password (defaults to HyperV password)

**Examples:**
```bash
# vSphere provider
kubectl mtv create provider --name my-vsphere --type vsphere \
  --url https://vcenter.example.com/sdk \
  --username administrator@vsphere.local \
  --password VMware1! \
  --vddk-init-image quay.io/kubev2v/vddk:8.0.1

# OpenShift provider
kubectl mtv create provider --name my-openshift --type openshift \
  --url https://api.openshift.example.com:6443 \
  --provider-token sha256~abc123...

# oVirt provider
kubectl mtv create provider --name my-ovirt --type ovirt \
  --url https://ovirt-engine.example.com/ovirt-engine/api \
  --username admin@internal \
  --password oVirtPassword123

# OpenStack provider
kubectl mtv create provider --name my-openstack --type openstack \
  --url https://keystone.example.com:5000/v3 \
  --username admin --password secret \
  --provider-domain-name Default \
  --provider-project-name admin

# EC2 provider
kubectl mtv create provider --name my-ec2 --type ec2 \
  --ec2-region us-east-1 \
  --username AKIAIOSFODNN7EXAMPLE \
  --password wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY

# HyperV provider
kubectl mtv create provider --name my-hyperv --type hyperv \
  --url https://192.168.1.100 \
  --username Administrator --password secret \
  --smb-url '//192.168.1.100/VMShare'
```

#### create plan --name PLAN_NAME

Create a new migration plan. Only `--name`, `--source`, and `--vms` are required. All other flags are optional and have sensible defaults — only set them when you need to override the default behavior. In particular, network/storage mappings are auto-generated from provider inventory when omitted.

```bash
kubectl mtv create plan --name <name> --source <provider> --vms <vm-selection> [flags]
```

**Required Flags:**
- `--name, -M`: Plan name
- `--source, -S`: Source provider name (supports namespace/name pattern)
- `--vms`: List of VM names, file path (@file.yaml), or query string ('where ...')

**Optional Provider and Mapping Flags (omit to use auto-detected defaults):**
- `--target, -t`: Target provider name (auto-detects first OpenShift provider when omitted)
- `--network-mapping`: Network mapping name (omit to auto-generate from inventory)
- `--storage-mapping`: Storage mapping name (omit to auto-generate from inventory)
- `--network-pairs`: Network mapping pairs, comma-separated (omit to auto-generate)
- `--storage-pairs`: Storage mapping pairs, comma-separated with semicolon parameters (omit to auto-generate). With offloadPlugin=csiVolumeImport, offloadVendor is primera3par|ontap only. With offloadPlugin=vsphereNfs, offloadVendor is pureFlashArray only, volumeMode must be Filesystem, and offloadMigrationHosts is not allowed
- `--default-target-network`: Override the default target network for auto-generated mapping
- `--default-target-storage-class`: Override the default storage class for auto-generated mapping

**Optional Plan Configuration Flags:**
- `--description`: Plan description
- `--target-namespace`: Target namespace for migrated VMs (default: plan namespace)
- `--transfer-network`: NAD (NetworkAttachmentDefinition) for disk transfer; namespace/name or name in plan namespace
- `--migration-type, -m`: Migration type: cold, warm, live, conversion, or template (default: cold). `template` imports vSphere VM templates as `VirtualMachineTemplate` objects (VMware only, CNV 5.0+; selected VMs must all be vSphere templates)
- `--warm`: Enable warm migration (legacy flag; use --migration-type=warm instead)

**Optional Storage Enhancement Flags:**
- `--default-volume-mode`: Default volume mode (Filesystem|Block)
- `--default-access-mode`: Default access mode (ReadWriteOnce|ReadWriteMany|ReadOnlyMany)
- `--default-offload-plugin`: Default offload plugin type (vsphere|vsphereNfs|csiVolumeImport)
- `--default-offload-secret`: Existing offload secret name
- `--default-offload-vendor`: Default offload plugin vendor

**Optional Storage Array Offload Flags:**
- `--offload-vsphere-username`: vSphere username for offload secret
- `--offload-vsphere-password`: vSphere password for offload secret
- `--offload-vsphere-url`: vSphere vCenter URL for offload secret
- `--offload-storage-username`: Storage array username for offload secret
- `--offload-storage-password`: Storage array password for offload secret
- `--offload-storage-endpoint`: Storage array management endpoint URL
- `--offload-cacert`: CA certificate for offload secret
- `--offload-insecure-skip-tls`: Skip TLS verification for offload connections

**Optional Target VM Placement Flags:**
- `--target-labels, -L`: Target labels for VMs (key1=value1,key2=value2)
- `--target-node-selector`: Target node selector for VM scheduling
- `--target-affinity`: Target affinity using [KARL](../28-karl-kubernetes-affinity-rule-language-reference) syntax
- `--target-power-state`: Target power state: on, off, or auto (default: match source)

**Optional Convertor Pod Flags:**
- `--convertor-labels`: Labels for virt-v2v convertor pods
- `--convertor-node-selector`: Node selector for convertor pod scheduling
- `--convertor-affinity`: Convertor affinity using [KARL](../28-karl-kubernetes-affinity-rule-language-reference) syntax

**Optional Template and Customization Flags:**
- `--pvc-name-template`: Go template for PVC names (keep rendered name ≤40 chars)
- `--volume-name-template`: Go template for volume interface names (vSphere only)
- `--network-name-template`: Go template for network interface names (vSphere only)

**Optional Conversion and Guest Conversion Flags:**
- `--conversion-temp-storage-class`: Storage class for temporary conversion PVCs (useful for large VM migrations)
- `--conversion-temp-storage-size`: Size of temporary conversion PVC (e.g. '30Gi', '1Ti')
- `--customization-scripts`: ConfigMap (namespace/name or name); script keys: N_win_firstboot_*.ps1, N_linux_run_*.sh, N_linux_firstboot_*.sh
- `--skip-zone-node-selector`: Skip zone-based node selector for migrated VMs (EC2 only)

**Optional Advanced Flags:**
- `--preserve-cluster-cpu-model`: Preserve CPU model from oVirt/RHV cluster (oVirt/RHV only)
- `--preserve-static-ips`: Preserve static IPs during migration (vSphere/Hyper-V/oVirt/Nutanix; default: true)
- `--offload-populator-priority-class`: Existing PriorityClass for vSphere XCOPY populator pods (not used by vsphereNfs)
- `--skip-nic-mac-address`: Do not copy the source NIC MAC address (vSphere only; default: false)
- `--skip-nic-pci-address`: Do not copy the source NIC PCI address (vSphere only; default: false)
- `--migrate-shared-disks`: Migrate shared disks (default: true)
- `--skip-guest-conversion`: Skip guest conversion process
- `--delete-guest-conversion-pod`: Delete guest conversion pod after successful migration
- `--delete-vm-on-fail-migration`: Delete target VM when migration fails
- `--install-legacy-drivers`: Install legacy Windows drivers (true/false/auto)
- `--use-compatibility-mode`: Use compatibility devices for bootability (default: true)
- `--enable-nested-virtualization`: Enable nested virtualization on target VMs (true/false/auto)
- `--xfs-compatibility`: Use XFS-compatible virt-v2v image (disables BTRFS support for this plan)
- `--rdm-as-lun`: Map VMware RDM disks as LUN devices (SCSI passthrough) in the target VM (vSphere only)
- `--scsi-reservation`: Enable SCSI persistent reservation for shared RDM LUN disks (requires `--rdm-as-lun`, vSphere only)
- `--pre-copy-source-disks`: Enable two-phase disk transfer for Hyper-V: init container converts VHDX to raw via qemu-img, then virt-v2v does in-place guest customization (Hyper-V only)
- `--selinux-relabel-at-boot`: Defer SELinux relabeling until the guest's first boot after conversion
- `--selinux-relabel-exclude`: Guest directories excluded from SELinux relabeling during conversion (repeatable)
- `--tag-mapping-disabled`: Disable vSphere tag-to-label conversion entirely (vSphere only)
- `--tag-mapping-label-tags`: Only convert these vSphere tag categories to labels (comma-separated, vSphere only)
- `--default-offload-migration-hosts`: Default dedicated ESXi host IDs for XCOPY migrations (+-separated, e.g. host-10+host-11)
- `--run-preflight-inspection`: Run preflight on VM base disks before disk transfer (warm vSphere only; default: true)
- `--archived`: Whether this plan should be archived (default: false)
- `--pvc-name-template-use-generate-name`: Use generateName instead of name for PVC name template (default: true)
- `--service-account`: DNS-1123 subdomain name of ServiceAccount for migration pods in target namespace (overrides global setting)

**Optional Hook Flags:**
- `--pre-hook`: Existing Hook resource name in plan namespace (all VMs)
- `--post-hook`: Existing Hook resource name in plan namespace (all VMs)

**Examples:**
```bash
# Minimal plan — only required flags; target and mappings are auto-detected
kubectl mtv create plan --name my-migration \
  --source my-vsphere \
  --vms vm-web-01,vm-db-02,vm-app-03

# Override migration type (default is cold)
kubectl mtv create plan --name production-migration \
  --source vsphere-prod \
  --vms "where powerState = 'poweredOn' and name like 'prod-%'" \
  --migration-type warm

# Override auto-generated mappings with inline pairs
kubectl mtv create plan --name custom-map \
  --source vsphere-prod \
  --vms "app-vm,cache-vm" \
  --network-pairs "VM Network:default" \
  --storage-pairs "datastore1:fast-ssd"

# Plan with storage offloading (advanced use case)
kubectl mtv create plan --name offload-migration \
  --source vsphere-datacenter \
  --storage-pairs "tier1-ds:flashsystem-gold;offloadPlugin=vsphere;offloadVendor=flashsystem" \
  --offload-vsphere-username vcenter-svc@vsphere.local \
  --offload-storage-username flashsystem-admin \
  --vms "large-vm-01"
```

#### create mapping network --name NAME / create mapping storage --name NAME

Create network or storage mappings.

```bash
kubectl mtv create mapping network --name <name> [flags]
kubectl mtv create mapping storage --name <name> [flags]
```

**Network Mapping Flags:**
- `--source, -S`: Source provider name
- `--target, -T`: OpenShift target provider name
- `--network-pairs`: Network mapping pairs
- `--dry-run`: Output mapping CR to stdout instead of creating it
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when `--dry-run` is used

**Storage Mapping Flags:**
- `--source, -S`: Source provider name
- `--target, -T`: OpenShift target provider name
- `--storage-pairs`: Storage mapping pairs with enhanced options
- `--default-volume-mode`: Default volume mode
- `--default-access-mode`: Default access mode
- `--default-offload-plugin`: Default offload plugin type
- `--default-offload-secret`: Default offload secret name
- `--default-offload-vendor`: Default offload plugin vendor
- `--dry-run`: Output mapping CR to stdout instead of creating it
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when `--dry-run` is used

**Storage Array Offload Flags:** (Same as create plan)

**Examples:**
```bash
# Network mapping
kubectl mtv create mapping network --name prod-networks \
  --source vsphere-prod --target openshift-prod \
  --network-pairs "Production VLAN:prod-network,Management:mgmt-network"

# Storage mapping with offloading
kubectl mtv create mapping storage --name enterprise-storage \
  --source vsphere-prod --target openshift-prod \
  --storage-pairs "premium-ds:flashsystem-tier1;offloadPlugin=vsphere;offloadVendor=flashsystem" \
  --offload-vsphere-username admin@vsphere.local
```

#### create host --host-id HOST_ID

Create migration hosts for vSphere environments.

> **Important:** The `--host-id` flag expects **inventory host IDs** (e.g. `host-8`), not display
> names or IP addresses. Use `kubectl-mtv get inventory host --provider <name>` to list available IDs.

```bash
kubectl mtv create host --host-id <id> [flags]
```

**Flags:**
- `--host-id`: Inventory host ID(s) to create, comma-separated (required); use `get inventory host` to list IDs
- `--provider, -p`: vSphere provider name (required)
- `--ip-address`: IP address for disk transfer (mutually exclusive with --network-adapter)
- `--network-adapter`: Network adapter name to get IP from inventory (mutually exclusive with --ip-address)
- `--existing-secret`: Existing secret with host credentials
- `--username`: Host username (creates new secret if no --existing-secret provided)
- `--password`: Host password (creates new secret if no --existing-secret provided)
- `--host-insecure-skip-tls`: Skip TLS verification for host connections
- `--cacert`: CA certificate for host authentication
- `--dry-run`: Output Host CR(s) to stdout instead of creating them
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when `--dry-run` is used

**Examples:**
```bash
# List available host IDs first
kubectl mtv get inventory host --provider my-vsphere-provider

# Host with direct IP
kubectl mtv create host --host-id host-8 \
  --provider my-vsphere-provider \
  --ip-address 192.168.1.10

# Host with network adapter lookup
kubectl mtv create host --host-id host-12 \
  --provider my-vsphere-provider \
  --network-adapter "Management Network" \
  --username root --password ESXiPassword123
```

#### create hook --name HOOK_NAME

Create migration hooks for custom automation. Hooks can be local (image-based) or AAP (Ansible Automation Platform) hooks. The two types are mutually exclusive.

```bash
kubectl mtv create hook --name <name> [flags]
```

**Local Hook Flags:**
- `--image`: Container image to run (default: quay.io/kubev2v/hook-runner)
- `--playbook`: Ansible playbook as plain YAML or @file (stored base64 in CR)
- `--service-account`: Service account for hook execution
- `--deadline`: Hook execution deadline in seconds
- `--dry-run`: Output Hook CR to stdout instead of creating it
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when `--dry-run` is used

**AAP Hook Flags** (mutually exclusive with `--image` and `--playbook`):
- `--aap-job-template-id`: AAP job template ID (required for AAP hooks)
- `--aap-url`: Per-hook AAP base URL (overrides controller default)
- `--aap-token-secret`: Per-hook AAP token Secret name (overrides controller default)
- `--aap-timeout`: Per-hook AAP job poll timeout in seconds (overrides controller default)

**Examples:**
```bash
# Local hook with inline playbook
kubectl mtv create hook --name backup-hook \
  --playbook "- hosts: localhost\n  tasks:\n  - debug: msg='Backup complete'"

# Local hook with playbook file
kubectl mtv create hook --name database-backup \
  --playbook @backup-playbook.yml \
  --service-account hook-runner-sa \
  --deadline 300

# AAP hook triggering job template #42
kubectl mtv create hook --name aap-backup --aap-job-template-id 42

# AAP hook with per-hook overrides
kubectl mtv create hook --name aap-validate \
  --aap-job-template-id 55 \
  --aap-url "https://aap-staging.example.com" \
  --aap-timeout 900
```

#### create vddk-image

Build VDDK container images for VMware environments.

```bash
kubectl mtv create vddk-image [flags]
```

**Flags:**
- `--tar`: Path to VMware VDDK tar.gz file (required)
- `--tag`: Container image tag (required)
- `--build-dir`: Build directory (optional, uses temp dir if not set)
- `--runtime`: Container runtime (auto, podman, docker)
- `--platform`: Target platform (amd64, arm64)
- `--dockerfile`: Path to custom Dockerfile
- `--push`: Push image after build
- `--push-insecure-skip-tls`: Skip TLS verification when pushing to the registry
- `--set-controller-image`: Configure the pushed image as global vddk_image in ForkliftController (requires --push)

**Examples:**
```bash
# Build VDDK image
kubectl mtv create vddk-image \
  --tar ~/VMware-vix-disklib-8.0.1.tar.gz \
  --tag quay.io/myorg/vddk:8.0.1

# Build and push
kubectl mtv create vddk-image \
  --tar ~/VMware-vix-disklib-8.0.1.tar.gz \
  --tag quay.io/myorg/vddk:8.0.1 --push

# Build, push, and set as global VDDK image
kubectl mtv create vddk-image \
  --tar ~/VMware-vix-disklib-8.0.1.tar.gz \
  --tag quay.io/myorg/vddk:8.0.1 --push --set-controller-image
```

## Plan Lifecycle Commands

Commands that accept multiple resource names use comma-separated values in `--name, -M`
(e.g., `--name plan1,plan2,plan3`). You can also use `--names` as an alias for `--name`.

### start - Begin Migration

Start migration plans.

#### start plan / start plans

```bash
kubectl mtv start plan --name <plan-name> [flags]       # Start one plan
kubectl mtv start plans --name plan1,plan2,plan3 [flags]  # Start multiple plans
```

Start one or more migration plans. For cold migrations, the migration begins immediately.
For warm migrations, you can optionally specify a cutover time.

**Flags:**
- `--name, -M`: Plan name(s) to start (comma-separated)
- `--cutover, -c`: Cutover time in ISO8601 format (e.g., 2026-12-31T23:00:00Z). Defaults to 1 hour from start for warm migrations
- `--all`: Start all migration plans in the namespace
- `--dry-run`: Output Migration CR(s) to stdout instead of creating them
- `--output, -o`: Output format for dry-run (json, yaml). Defaults to yaml when --dry-run is used

### cancel - Stop Migration

Cancel running migration plans.

#### cancel plan --name PLAN_NAME

```bash
kubectl mtv cancel plan --name <plan-name> --vms <vm-names> [flags]
```

Cancel specific VMs in a running migration plan while allowing other VMs to continue.

**Flags:**
- `--name, -M`: Plan name (required)
- `--vms`: List of VM names to cancel (comma-separated) or path to file containing VM names (prefix with @) (required)

### cutover - Complete Warm Migration

Perform cutover for warm migrations.

#### cutover plan / cutover plans

```bash
kubectl mtv cutover plan --name <plan-name> [flags]      # Cutover one plan
kubectl mtv cutover plans --name plan1,plan2 [flags]    # Cutover multiple plans
```

Complete the cutover phase for warm migration plans.

**Flags:**
- `--name, -M`: Plan name(s) to cutover (comma-separated)
- `--cutover, -c`: Cutover time in ISO8601 format. Defaults to current time if not specified
- `--all`: Set cutover time for all migration plans in the namespace
- `--vm, --vms`: VM name(s) or ID(s) to limit the cutover to (comma-separated). Requires a single `--name`; if omitted, the cutover applies to the whole plan

```bash
# Cutover a specific VM only, other VMs in the plan are unaffected
kubectl mtv cutover plan --name my-warm-migration --cutover 2026-12-31T23:00:00Z --vms vm-1
```

### archive - Archive Plans

Archive completed migration plans.

#### archive plan / archive plans

```bash
kubectl mtv archive plan --name <plan-name> [flags]     # Archive one plan
kubectl mtv archive plans --name plan1,plan2 [flags]    # Archive multiple plans
```

Archive one or more migration plans.

**Flags:**
- `--name, -M`: Plan name(s) to archive (comma-separated)
- `--all`: Archive all migration plans in the namespace

### unarchive - Restore Plans

Restore archived migration plans.

#### unarchive plan / unarchive plans

```bash
kubectl mtv unarchive plan --name <plan-name> [flags]   # Unarchive one plan
kubectl mtv unarchive plans --name plan1,plan2 [flags]  # Unarchive multiple plans
```

Restore one or more archived migration plans.

**Flags:**
- `--name, -M`: Plan name(s) to unarchive (comma-separated)
- `--all`: Unarchive all migration plans in the namespace

## Resource Modification Commands

### patch - Modify Existing Resources

Modify existing MTV resources.

#### patch plan --plan-name PLAN_NAME

Update migration plan settings.

```bash
kubectl mtv patch plan --plan-name <plan-name> [flags]
```

**Plan-Level Flags:**
- `--description`: Plan description
- `--migration-type`: Update migration type (cold, warm, live, conversion, or template). Switching to/from `template` is allowed; invalid combinations surface as critical plan conditions, not CLI errors
- `--transfer-network`: NAD (NetworkAttachmentDefinition) for disk transfer; namespace/name or name
- `--target-namespace`: Target namespace for migrated VMs
- `--target-labels`: Update target VM labels
- `--target-node-selector`: Update target node selector
- `--target-affinity`: Update target affinity rules using KARL syntax
- `--target-power-state`: Target power state for VMs after migration (on, off, auto)
- `--convertor-labels`: Update convertor pod labels
- `--convertor-node-selector`: Update convertor node selector
- `--convertor-affinity`: Update convertor affinity rules using KARL syntax
- `--conversion-temp-storage-class`: Storage class for temporary conversion PVCs
- `--conversion-temp-storage-size`: Size of temporary conversion PVC
- `--customization-scripts`: ConfigMap (namespace/name or name); script keys: N_win_firstboot_*.ps1, N_linux_run_*.sh, N_linux_firstboot_*.sh
- `--skip-zone-node-selector`: Skip zone-based node selector (EC2 only)
- `--preserve-cluster-cpu-model`: Preserve CPU model from oVirt/RHV cluster (oVirt/RHV only)
- `--preserve-static-ips`: Preserve static IPs during migration (vSphere/Hyper-V/oVirt/Nutanix)
- `--offload-populator-priority-class`: Existing PriorityClass for vSphere XCOPY populator pods (not used by vsphereNfs)
- `--skip-nic-mac-address`: Do not copy the source NIC MAC address (vSphere only)
- `--skip-nic-pci-address`: Do not copy the source NIC PCI address (vSphere only)
- `--install-legacy-drivers`: Install legacy Windows drivers (true/false/auto)
- `--use-compatibility-mode`: Use compatibility devices when skipGuestConversion is true
- `--enable-nested-virtualization`: Enable nested virtualization on target VMs (true/false/auto)
- `--xfs-compatibility`: Use XFS-compatible virt-v2v image (disables BTRFS support for this plan)
- `--pvc-name-template`: Go template for PVC names (keep rendered name ≤40 chars)
- `--volume-name-template`: Go template for volume interface names (vSphere only)
- `--network-name-template`: Go template for network interface names (vSphere only)
- `--migrate-shared-disks`: Migrate disks shared between multiple VMs
- `--skip-guest-conversion`: Skip the guest conversion process
- `--delete-guest-conversion-pod`: Delete guest conversion pod after successful migration
- `--delete-vm-on-fail-migration`: Delete target VM when migration fails
- `--run-preflight-inspection`: Run preflight on VM base disks before disk transfer (warm vSphere only)
- `--rdm-as-lun`: Map VMware RDM disks as LUN devices (vSphere only)
- `--scsi-reservation`: Enable SCSI persistent reservation for shared RDM LUN disks (requires `--rdm-as-lun`, vSphere only) (true/false)
- `--pre-copy-source-disks`: Enable two-phase disk transfer for Hyper-V (Hyper-V only) (true/false)
- `--selinux-relabel-at-boot`: Defer SELinux relabeling until the guest's first boot after conversion (true/false)
- `--selinux-relabel-exclude`: Guest directories excluded from SELinux relabeling during conversion (repeatable)
- `--tag-mapping-disabled`: Disable vSphere tag-to-label conversion entirely (vSphere only) (true/false)
- `--tag-mapping-label-tags`: Only convert these vSphere tag categories to labels (comma-separated, vSphere only)
- `--service-account`: DNS-1123 subdomain name of ServiceAccount for migration pods
- `--warm`: Enable warm migration (legacy; use --migration-type=warm instead)
- `--archived`: Whether this plan should be archived
- `--pvc-name-template-use-generate-name`: Use generateName instead of name for PVC name template

**Examples:**
```bash
# Change migration type
kubectl mtv patch plan --plan-name my-migration --migration-type warm

# Update placement settings
kubectl mtv patch plan --plan-name my-migration \
  --target-affinity "REQUIRE pods(app=database) on node" \
  --convertor-affinity "PREFER nodes(storage=true) on node"
```

#### patch planvm --plan-name PLAN_NAME --vm-name VM_NAME

Update settings for individual VMs within a plan.

```bash
kubectl mtv patch planvm --plan-name <plan-name> --vm-name <vm-name> [flags]
```

**VM-Specific Flags:**
- `--target-name`: Custom target VM name
- `--instance-type`: Override instance type on the target (EC2)
- `--root-disk`: Primary boot disk selection
- `--target-power-state`: VM power state after migration (on, off, auto)
- `--luks-secret`: Kubernetes Secret name containing LUKS disk decryption keys
- `--nbde-clevis`: Enable passphrase-less NBDE/Clevis disk unlocking via TANG server
- `--delete-vm-on-fail-migration`: Delete target VM when migration fails (ignored when plan-level is true)
- `--enable-nested-virtualization`: Enable nested virtualization for this VM (true/false/auto; auto clears VM override)
- `--migrate-shared-disks`: Migrate shared disks for this VM (true/false/auto; auto clears VM override to inherit plan setting)
- `--rdm-as-lun`: Map VMware RDM disks as LUN devices for this VM, overrides plan-level setting (vSphere only, true/false/auto)
- `--scsi-reservation`: Enable SCSI persistent reservation for shared RDM LUN disks for this VM, overrides plan-level setting (vSphere only, true/false/auto)
- `--exclude-disks`: vSphere bus addresses to skip during migration (comma-separated, e.g. scsi0:1,scsi0:2). Empty value clears the list. vSphere only
- `--selinux-relabel-at-boot`: Defer SELinux relabeling until first boot for this VM, overrides plan-level setting (true/false/auto)
- `--selinux-relabel-exclude`: Directories excluded from SELinux relabeling for this VM (comma-separated). Empty value clears the list
- `--add-pre-hook`: Existing Hook resource name in plan namespace (pre-migration)
- `--add-post-hook`: Existing Hook resource name in plan namespace (post-migration)
- `--remove-hook`: Remove a hook from this VM by hook name
- `--clear-hooks`: Clear all hooks for the VM
- `--pvc-name-template`: Go template for PVC names for this VM (keep rendered name ≤40 chars)
- `--volume-name-template`: Go template for volume interface names (vSphere only)
- `--network-name-template`: Go template for network interface names (vSphere only)

**Examples:**
```bash
# Customize VM name and instance type
kubectl mtv patch planvm --plan-name my-migration --vm-name vm-web-01 \
  --target-name web-server-prod \
  --instance-type large

# Add hooks to a VM
kubectl mtv patch planvm --plan-name my-migration --vm-name vm-db-01 \
  --add-pre-hook backup-hook \
  --add-post-hook validation-hook

# Enable NBDE/Clevis for encrypted VM
kubectl mtv patch planvm --plan-name my-migration --vm-name vm-encrypted \
  --nbde-clevis true
```

#### patch mapping --name MAPPING_NAME

Update network or storage mappings.

```bash
kubectl mtv patch mapping network --name <mapping-name> [flags]
kubectl mtv patch mapping storage --name <mapping-name> [flags]
```

**Network Mapping Update Flags:**
- `--add-pairs`: Add new network mapping pairs
- `--update-pairs`: Update existing network mapping pairs
- `--remove-pairs`: Remove network mapping pairs (specify source names)

**Storage Mapping Update Flags:**
- `--add-pairs`: Add new storage mapping pairs
- `--update-pairs`: Update existing storage mapping pairs
- `--remove-pairs`: Remove storage mapping pairs (specify source names)
- `--default-volume-mode`: Default volume mode for new/updated storage pairs (Filesystem or Block)
- `--default-access-mode`: Default access mode for new/updated storage pairs (ReadWriteOnce, ReadWriteMany, or ReadOnlyMany)
- `--default-offload-plugin`: Default offload plugin type for new/updated storage pairs (vsphere|vsphereNfs|csiVolumeImport)
- `--default-offload-secret`: Default offload plugin secret name for new/updated storage pairs
- `--default-offload-vendor`: Default offload plugin vendor for new/updated storage pairs
- `--default-offload-migration-hosts`: Default dedicated ESXi host IDs for XCOPY migrations (+-separated, e.g. host-10+host-11)

**Examples:**
```bash
# Add network mapping pairs
kubectl mtv patch mapping network --name prod-networks \
  --add-pairs "DMZ Network:security/dmz-net,Backup Network:ignored"

# Update storage mapping pairs
kubectl mtv patch mapping storage --name enterprise-storage \
  --update-pairs "premium-ds:ultra-fast-ssd;volumeMode=Block"

# Set default storage options for new pairs
kubectl mtv patch mapping storage --name enterprise-storage \
  --default-volume-mode Block \
  --default-access-mode ReadWriteMany \
  --add-pairs "shared-ds:ceph-rbd"
```

#### patch hook --name HOOK_NAME

Update an existing migration hook.

```bash
kubectl mtv patch hook --name <hook-name> [flags]
```

**Local Hook Update Flags:**
- `--image`: Update container image URL
- `--playbook`: Update Ansible playbook as plain YAML or @file (stored base64 in CR)
- `--service-account`: Update service account
- `--deadline`: Update hook deadline in seconds

**AAP Hook Update Flags:**
- `--aap-job-template-id`: Set/change AAP job template ID
- `--aap-url`: Set/change per-hook AAP base URL
- `--aap-token-secret`: Set/change per-hook AAP token Secret name
- `--aap-timeout`: Set/change per-hook AAP job poll timeout in seconds
- `--clear-aap`: Remove AAP configuration (requires `--image` or `--playbook` for resulting local hook)

**Examples:**
```bash
# Update local hook image
kubectl mtv patch hook --name my-hook --image my-registry/hook:v2

# Switch local hook to AAP hook
kubectl mtv patch hook --name my-hook --aap-job-template-id 42 --image ""

# Switch AAP hook back to local hook
kubectl mtv patch hook --name my-hook --clear-aap --image quay.io/kubev2v/hook-runner

# Update AAP hook timeout
kubectl mtv patch hook --name my-hook --aap-timeout 900
```

#### patch provider --name PROVIDER_NAME

Update provider settings.

```bash
kubectl mtv patch provider --name <provider-name> [flags]
```

**Common Provider Update Flags:**
- `--url`: Update provider URL
- `--username`: Update username
- `--password`: Update password
- `--provider-token`: Update authentication token
- `--cacert`: Update CA certificate
- `--provider-insecure-skip-tls`: Update TLS verification setting

**vSphere Provider Update Flags:**
- `--vddk-init-image`: Update VDDK init image
- `--use-vddk-aio-optimization`: Update VDDK AIO optimization
- `--vddk-buf-size-in-64k`: Update VDDK buffer size
- `--vddk-buf-count`: Update VDDK buffer count
- `--esxi-clone-method`: Update ESXi clone method (vib or ssh)

**OpenStack Provider Update Flags:**
- `--provider-domain-name`: Update OpenStack domain name
- `--provider-project-name`: Update OpenStack project name
- `--provider-region-name`: Update OpenStack region name
- `--region`: Alias for `--provider-region-name`

**EC2 Provider Update Flags:**
- `--ec2-region`: Update AWS region for source EC2 instances
- `--target-region`: Update target region for migrations
- `--target-az`: Update target availability zone (auto-detected from worker nodes on create if omitted)
- `--target-access-key-id`: Update target AWS account access key ID
- `--target-secret-access-key`: Update target AWS account secret access key
- `--auto-target-credentials`: Auto-fetch target AWS credentials from cluster

**Azure Provider Update Flags:**
- `--azure-tenant-id`: Update Azure AD tenant ID (updates secret)
- `--azure-subscription-id`: Update Azure subscription ID (updates secret)
- `--azure-client-id`: Update service principal client ID (updates secret)
- `--azure-client-secret`: Update service principal secret (updates secret)
- `--azure-resource-group`: Update resource group (updates secret)
- `--azure-target-region`: Update target region for cross-region migrations (updates settings)
- `--azure-snapshot-sku`: Update snapshot SKU (Standard_LRS, Standard_ZRS, Premium_LRS; updates settings)
- `--azure-snapshot-resource-group`: Update snapshot resource group (updates settings)
- `--azure-volume-snapshot-class`: Update VolumeSnapshotClass name override (updates settings)

**HyperV Provider Update Flags:**
- `--smb-url`: Update SMB share URL
- `--smb-user`: Update SMB username
- `--smb-password`: Update SMB password

## AI Integration Commands

### mcp-server - Model Context Protocol Server

Start the MCP server for AI assistant integration.

```bash
kubectl mtv mcp-server [flags]
```

**Flags:**
- `--http`: Run in HTTP mode using Streamable HTTP transport
- `--port`: Port to listen on for HTTP mode (default: 8080)
- `--host`: Host address to bind to for HTTP mode (default: 127.0.0.1)
- `--cert-file`: Path to TLS certificate file
- `--key-file`: Path to TLS private key file
- `--output-format`: Default output format for commands: markdown, text (table), or json (default: markdown)
- `--server`: Kubernetes API server URL (passed to kubectl via --server flag)
- `--token`: Kubernetes authentication token (passed to kubectl via --token flag)
- `--certificate-authority`: Path to a CA certificate file for Kubernetes API TLS verification
- `--insecure-skip-tls-verify`: Skip TLS certificate verification for Kubernetes API connections
- `--max-response-chars`: Max characters for text output (0=unlimited). Helps small LLMs by truncating long responses
- `--read-only`: Run in read-only mode (disables write operations)

**Modes:**
- **Default (Stdio)**: For direct AI assistant integration
- **HTTP Mode**: Streamable HTTP server with optional TLS and per-request auth

**Examples:**
```bash
# Stdio mode (default) - for AI assistant integration
kubectl mtv mcp-server

# HTTP server mode
kubectl mtv mcp-server --http --port 8080

# HTTPS server mode with TLS
kubectl mtv mcp-server --http --port 8443 \
  --cert-file /path/to/cert.pem \
  --key-file /path/to/key.pem

# Read-only mode with custom Kubernetes API
kubectl mtv mcp-server --http --read-only \
  --server https://api.cluster.example.com:6443 \
  --token sha256~abc123
```

## Health and Settings Commands

### health - System Health Check

Run comprehensive diagnostics on the MTV/Forklift system.

```bash
kubectl mtv health [flags]
```

**Flags:**
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--skip-logs`: Skip pod log analysis for faster execution
- `--log-lines`: Number of log lines per pod to analyze (default: 100)
- `--namespace, -n`: Scope providers and plans to a namespace
- `--all-namespaces, -A`: Scan providers and plans across all namespaces

**Checks performed:**
1. Cluster platform info (OpenShift/Kubernetes version, KubeVirt/OpenShift Virtualization version)
2. Operator installation and version
3. ForkliftController status and feature flags
4. Forklift pod health (status, restarts, OOM)
5. Pod log analysis (errors and warnings)
6. Provider connectivity and readiness
7. Migration plan status

**Examples:**
```bash
# Quick health check
kubectl mtv health

# JSON output for automation
kubectl mtv health --output json

# Fast check without log analysis
kubectl mtv health --skip-logs

# Cluster-wide check
kubectl mtv health --all-namespaces

# Namespace-scoped check
kubectl mtv health --namespace production
```

### settings - ForkliftController Settings Management

View and configure ForkliftController settings.

#### settings get [--setting SETTING]

Get current setting values. Settings are discovered from the installed ForkliftController CRD at runtime; the available fields, types, and defaults match the operator version in use. `--setting` accepts any setting present in the installed CRD; values are validated against the CRD schema type when set.

```bash
kubectl mtv settings [flags]
kubectl mtv settings get [--setting <setting-name>] [flags]
```

**Flags:**
- `--output, -o`: Output format (table, json, yaml, markdown)
- `--all`: Show every setting in the installed CRD, including hidden ones (not just the feature flags)

**Examples:**
```bash
# View the feature flags
kubectl mtv settings

# View every setting present in the installed CRD, including hidden ones
kubectl mtv settings --all

# Get a specific setting
kubectl mtv settings get --setting controller_max_vm_inflight

# Output as JSON
kubectl mtv settings --output json
```

#### settings set --setting SETTING --value VALUE

Set a ForkliftController setting value.

```bash
kubectl mtv settings set --setting <setting-name> --value <value>
```

**Examples:**
```bash
# Increase concurrent VM migrations
kubectl mtv settings set --setting controller_max_vm_inflight --value 40

# Enable a feature flag
kubectl mtv settings set --setting feature_ocp_live_migration --value true

# Change log level
kubectl mtv settings set --setting controller_log_level --value 5

# Set virt-v2v memory limit
kubectl mtv settings set --setting virt_v2v_container_limits_memory --value 16Gi
```

#### settings unset --setting SETTING

Remove a setting to revert it to the default value.

```bash
kubectl mtv settings unset --setting <setting-name>
```

**Examples:**
```bash
# Revert max concurrent VMs to default
kubectl mtv settings unset --setting controller_max_vm_inflight

# Revert log level to default
kubectl mtv settings unset --setting controller_log_level
```

## Utility Commands

### version - Version Information

Display version information.

```bash
kubectl mtv version [flags]
```

Shows the `kubectl-mtv` version, build information, and runtime details.

**Flags:**
- `--client`: Print only the client version (skip cluster connectivity)
- `--output, -o`: Output format (table, json, yaml, markdown)

### help - Help and Reference

Get help for any command, browse help topics, or output machine-readable command schemas.

```bash
kubectl mtv help [command]
kubectl mtv help [topic]
kubectl mtv help --machine [command] [flags]
```

#### Human-Readable Help

```bash
# Show general help
kubectl mtv help

# Get help for a specific command
kubectl mtv help get plan
kubectl mtv help create provider
```

#### Help Topics

Built-in reference topics are available for domain-specific languages:

| **Topic** | **Description** |
|-----------|-----------------|
| `tsl` | Tree Search Language (TSL) query syntax reference |
| `karl` | Kubernetes Affinity Rule Language (KARL) syntax reference |

```bash
# Learn about the TSL query language
kubectl mtv help tsl

# Learn about the KARL affinity syntax
kubectl mtv help karl

# Learn about storage copy-offload configuration
kubectl mtv help offload
```

#### Machine-Readable Output

Use `--machine` to output command schemas in JSON or YAML for integration with
MCP servers, automation tools, and AI assistants.

| **Flag** | **Type** | **Default** | **Description** |
|----------|----------|-------------|-----------------|
| `--machine` | bool | false | Enable machine-readable output |
| `--short` | bool | false | Omit long descriptions and examples (with `--machine`) |
| `-o`, `--output` | string | `json` | Output format: `json` or `yaml` |
| `--read-only` | bool | false | Include only read-only commands |
| `--write` | bool | false | Include only write commands |
| `--include-global-flags` | bool | true | Include global flags in output |

```bash
# Output complete command schema as JSON
kubectl mtv help --machine

# Output schema for a single command
kubectl mtv help --machine get plan

# Output schema for all "get" commands
kubectl mtv help --machine get

# Condensed schema without long descriptions or examples
kubectl mtv help --machine --short

# Output in YAML format
kubectl mtv help --machine --output yaml

# Only read-only commands
kubectl mtv help --machine --read-only

# Get TSL reference in machine-readable format
kubectl mtv help --machine tsl
```

## Query Language (TSL) Syntax

> **Full Reference**: See [Chapter 27: TSL - Tree Search Language Reference](../27-tsl-tree-search-language-reference) for the complete TSL reference.

The [Tree Search Language (TSL)](../27-tsl-tree-search-language-reference) is used with inventory commands for advanced filtering:

### Basic Syntax

```
kubectl mtv get inventory vms --provider <provider> --query "where <condition>"
```

### Operators

| **Operator** | **Description** | **Example** |
|--------------|-----------------|-------------|
| `=` | Equal | `name = 'vm-01'` |
| `!=`, `<>` | Not equal | `powerState != 'poweredOff'` |
| `>`, `>=` | Greater than (or equal) | `memoryMB > 4096` |
| `<`, `<=` | Less than (or equal) | `cpuCount <= 2` |
| `+`, `-`, `*`, `/`, `%` | Arithmetic | `memoryMB / 1024 > 4` |
| `like` | Pattern match (case-sensitive, `%` wildcard) | `name like 'web-%'` |
| `ilike` | Pattern match (case-insensitive) | `name ilike 'WEB-%'` |
| `~=` | Regex match | `name ~= 'prod-.*'` |
| `~!` | Regex not match | `name ~! 'test-.*'` |
| `in` | In list | `powerState in ['poweredOn', 'suspended']` |
| `not in` | Not in list | `powerState not in ['poweredOff']` |
| `between` | Range | `memoryMB between 4096 and 16384` |
| `is null` | Null check | `description is null` |
| `is not null` | Not null check | `guestIP is not null` |
| `and` | Logical AND | `powerState = 'poweredOn' and memoryMB > 2048` |
| `or` | Logical OR | `name like 'web-%' or name like 'app-%'` |
| `not` | Logical NOT | `not powerState = 'poweredOff'` |

### Functions

| **Function** | **Description** | **Example** |
|--------------|-----------------|-------------|
| `len(field)` | Length of array | `len(disks) > 1` |
| `sum(field[*].sub)` | Sum of numeric values | `sum(disks[*].capacityInBytes) > 107374182400` |
| `any(field[*].sub)` | Any element matches | `any(concerns[*].category = 'Critical')` |
| `all(field[*].sub)` | All elements match | `all(disks[*].capacityGB >= 20)` |

### Array Access and SI Units

| **Feature** | **Syntax** | **Example** |
|-------------|------------|-------------|
| Index access | `field[N]` | `disks[0].capacityGB > 100` |
| Wildcard | `field[*].sub` | `disks[*].datastore.id` |
| SI units | `Ki, Mi, Gi, Ti, Pi` | `memory > 4Gi` (= 4294967296) |

### Query Examples

```bash
# Powered-on VMs with more than 4GB RAM
kubectl mtv get inventory vms --provider vsphere-prod --query "where powerState = 'poweredOn' and memoryMB > 4096"

# VMs with names starting with "prod-"
kubectl mtv get inventory vms --provider vsphere-prod --query "where name like 'prod-%'"

# VMs with multiple disks and large total capacity
kubectl mtv get inventory vms --provider vsphere-prod --query "where len(disks) > 1 and sum(disks[*].capacityInBytes) > 53687091200"

# VMs in specific power states
kubectl mtv get inventory vms --provider vsphere-prod --query "where powerState in ['poweredOn', 'suspended']"

# Complex query with multiple conditions
kubectl mtv get inventory vms --provider vsphere-prod --query "where (name like 'web-%' or name like 'app-%') and powerState = 'poweredOn' and memoryMB between 2048 and 8192"

# Regex match and not-match
kubectl mtv get inventory vms --provider vsphere-prod --query "where name ~= 'prod-.*' and name ~! 'test-.*'"
```

## KARL Syntax (Kubernetes Affinity Rule Language)

> **Full Reference**: See [Chapter 28: KARL - Kubernetes Affinity Rule Language Reference](../28-karl-kubernetes-affinity-rule-language-reference) for the complete KARL reference.

[KARL](../28-karl-kubernetes-affinity-rule-language-reference) is used for advanced scheduling with `--target-affinity` and `--convertor-affinity` flags:

### Rule Types

| **Rule Type** | **Description** |
|---------------|-----------------|
| `REQUIRE` | Hard affinity (must be satisfied) |
| `PREFER` | Soft affinity (preferred but not required) |
| `AVOID` | Hard anti-affinity (must be avoided) |
| `REPEL` | Soft anti-affinity (avoided when possible) |

### Topology Keys

| **Topology** | **Description** |
|--------------|-----------------|
| `node` | Specific node placement |
| `zone` | Availability zone placement |
| `region` | Region-based placement |

### KARL Examples

```bash
# Require co-location with database pods
--target-affinity "REQUIRE pods(app=database) on node"

# Prefer nodes with SSD storage
--target-affinity "PREFER nodes(storage=ssd) on node"

# Avoid nodes running cache workloads
--target-affinity "AVOID nodes(workload=cache) on node"

# Distribute across zones
--target-affinity "REPEL pods(app=myapp) on zone"
```

## Common Command Patterns

### Migration Workflow

```bash
# 1. Create providers
kubectl mtv create provider --name vsphere-source --type vsphere --url https://vcenter.company.com --username admin --password pass123
kubectl mtv create provider --name openshift-target --type openshift --url https://api.openshift.company.com:6443 --provider-token sha256~token

# 2. Create mappings (optional)
kubectl mtv create mapping network --name net-mapping --source vsphere-source --target openshift-target --network-pairs "VLAN100:prod-network"
kubectl mtv create mapping storage --name stor-mapping --source vsphere-source --target openshift-target --storage-pairs "datastore1:premium-ssd"

# 3. Create migration plan
kubectl mtv create plan --name my-migration --source vsphere-source --target openshift-target --vms vm1,vm2,vm3 --migration-type warm

# 4. Start migration
kubectl mtv start plan --name my-migration

# 5. Monitor progress
kubectl mtv get plan --name my-migration --watch

# 6. Complete warm migration (if applicable)
kubectl mtv cutover plan --name my-migration
```

### Inventory Exploration

```bash
# List all VMs
kubectl mtv get inventory vms --provider vsphere-source

# Filter and explore
kubectl mtv get inventory vms --provider vsphere-source --query "where powerState = 'poweredOn'"
kubectl mtv get inventory vms --provider vsphere-source --query "where memory.size > 4096" --output json

# Export for planning
kubectl mtv get inventory vms --provider vsphere-source --output planvms > migration-candidates.yaml
```

### Troubleshooting

```bash
# Verbose output for debugging
kubectl mtv get plan --name my-migration -v=2

# Detailed resource information
kubectl mtv describe plan --name my-migration
kubectl mtv describe provider --name vsphere-source

# Check inventory connectivity
kubectl mtv get inventory vms --provider vsphere-source -v=3
```

---

*Previous: [Chapter 25: Settings Management](../25-settings-management)*  
*Next: [Chapter 27: TSL - Tree Search Language Reference](../27-tsl-tree-search-language-reference)*
