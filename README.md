# Packer Plugin – STACKIT

This repository contains the **STACKIT Packer plugin**, originally bootstrapped from the [HashiCorp Packer Plugin Scaffolding](https://github.com/hashicorp/packer-plugin-scaffolding).
It enables building and provisioning servers on **STACKIT IaaS** (similar to the OpenStack builder) and creating reusable images.

## Features

- **Builder**: `stackit`
  - Creates a STACKIT server
  - Imports and attaches SSH keypairs
  - Allocates and attaches a Public IP
  - Supports provisioning via Packer communicators (e.g. `ssh`, `shell`)
  - Creates an image from the server
  - Cleans up all temporary resources (server, IP, keypair)

## Configuration

### Authentication

| Parameter | Required | Default | Description |
|---|---|---|---|
| `service_account_key_path` | **Yes** | — | Path to the STACKIT service account key JSON file. Can also be set via `STACKIT_SERVICE_ACCOUNT_KEY_PATH`. |
| `endpoint` | No | — | Custom API endpoint URL for the STACKIT SDK. Useful for targeting QA or testing environments. |

### Project & Region

| Parameter | Required | Default | Description |
|---|---|---|---|
| `project_id` | **Yes** | — | STACKIT project UUID. |
| `region` | No | `eu01` | Region to deploy in. |
| `availability_zone` | No | `eu01-1` | Availability zone for the server. |

### Server

| Parameter | Required | Default | Description |
|---|---|---|---|
| `machine_type` | No | `g1.1` | VM size / flavor. |
| `image_id` | **Yes** | — | Base image UUID to build from. |
| `boot_volume_size` | No | `4` | Boot volume size in GB. |
| `user_data` | No | — | Cloud-init / user data script passed to the server on first boot. |

### Networking

| Parameter | Required | Default | Description |
|---|---|---|---|
| `network_id` | No | — | Network UUID. If empty, a temporary network is created and cleaned up automatically. |
| `security_group_id` | No | — | Security Group UUID. If empty, a temporary security group is created and cleaned up automatically. |

### Image Output

| Parameter | Required | Default | Description |
|---|---|---|---|
| `image_name` | No | `packer-<timestamp>` | Name of the output image. Also used as the base name for all auto-created resources (server, network, security group, keypair). |
| `labels` | No | `{}` | Map of key-value pairs to apply as labels to the created image. |


### SSH

| Parameter | Required | Default | Description |
|---|---|---|---|
| `keypair_name` | No | `<image_name>-keypair` | SSH keypair name. If empty, generated from `image_name`. |
| `ssh_username` | No | `ubuntu` | SSH username to connect with. |

### Auto-Generated Resource Names

When `image_name` is set (e.g. `my-app`), all auto-created resources are named consistently:

| Resource | Generated Name |
|---|---|
| Server | `my-app-server` |
| Network | `my-app-network` |
| Security Group | `my-app-sg` |
| Keypair | `my-app-keypair` |
| Test Server | `my-app-test-server` |

If `image_name` is not set, it defaults to `packer-<timestamp>`.

## Requirements

- [Go](https://golang.org/doc/install) ≥ **1.20**
- [Packer](https://developer.hashicorp.com/packer) ≥ **1.10**
- [packer-plugin-sdk](https://github.com/hashicorp/packer-plugin-sdk) ≥ **0.5.2**

## Build from Source

Clone the repository and run:

```bash
go generate ./...
make dev
```

This will build the plugin binary:

- On Linux/macOS → `packer-plugin-stackit`
- On Windows → `packer-plugin-stackit.exe`

## Install the Plugin

After building, install the binary into Packer’s plugin directory:

```bash
packer plugins install --path ./packer-plugin-stackit github.com/stackitcloud/stackit
```

Alternatively, you can copy it manually:

```bash
export PACKER_PLUGIN_PATH="$HOME/.config/packer/plugins"
mkdir -p "$PACKER_PLUGIN_PATH/github.com/stackitcloud/stackit/packer-plugin-stackit"
cp ./packer-plugin-stackit "$PACKER_PLUGIN_PATH/github.com/stackitcloud/stackit/packer-plugin-stackit/"
```

## Example Build

Example templates are provided in the `example/` folder:

- `template.pkr.hcl` — Main Packer template with all variables
- `minimal.pkrvars.hcl` — Only required fields
- `full.pkrvars.hcl` — Every field explicitly set

1. Change into the example directory:

```bash
cd example
```

2. Initialize the plugins:

```bash
packer init .
```

3. Validate and build:

```bash
packer validate -var-file=minimal.pkrvars.hcl .
packer build -var-file=minimal.pkrvars.hcl .
```

### Typical Build Flow

- Generate and import temporary SSH keypair
- Create STACKIT server
- Attach public IP and connect via SSH
- Run provisioners (e.g. `apt-get update`, install packages, copy files)
- Create an image from the server
- Cleanup: delete server, public IP, and temporary keypair
