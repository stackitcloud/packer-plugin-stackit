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

| Parameter | Type | Description |
|---|---|---|
| `project_id` | string | STACKIT Project UUID |
| `token` | string | Auth token (or `STACKIT_TOKEN` env) |
| `region` | string | e.g. `eu01` |
| `network_id` | string | Network UUID for the server |
| `availability_zone` | string | e.g. `eu01-1` |
| `machine_type` | string | Server flavor (e.g. `g1.1`) |
| `image_id` | string | Source Image UUID |
| `boot_volume_size` | int | Disk size in GB |
| `image_name` | string | Name of the final image (default: generated) |
| `server_name` | string | Name of temporary server (default: generated) |
| `security_group_id` | string | Security Group UUID |
| `keypair_name` | string | SSH Keypair name (default: generated) |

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

An example template is provided in the `example/` folder.

1. Change into the example directory:

```bash
cd example
```

2. Initialize the plugins:

```bash
packer init .
```

3. Validate the template:

```bash
packer validate -var-file=vars.pkrvars.hcl .
```

4. Run the build:

```bash
packer build -var-file=vars.pkrvars.hcl .
```

### Typical Build Flow

- Generate and import temporary SSH keypair
- Create STACKIT server
- Attach public IP and connect via SSH
- Run provisioners (e.g. `apt-get update`, install packages, copy files)
- Create an image from the server
- Cleanup: delete server, public IP, and temporary keypair
