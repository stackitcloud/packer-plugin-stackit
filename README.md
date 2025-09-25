# Packer Plugin – STACKIT

This repository contains the **STACKIT Packer plugin**, originally bootstrapped from the [HashiCorp Packer Plugin Scaffolding](https://github.com/hashicorp/packer-plugin-scaffolding).  
It enables building and provisioning servers on **STACKIT IaaS** (similar to the OpenStack builder) and creating reusable images.

---

## Features

- **Builder**: `stackit`
  - Creates a STACKIT server
  - Imports and attaches SSH keypairs
  - Allocates and attaches a Public IP
  - Supports provisioning via Packer communicators (e.g. `ssh`, `shell`)
  - Creates an image from the server
  - Cleans up all temporary resources (server, IP, keypair)

---

## Requirements

- [Go](https://golang.org/doc/install) ≥ **1.20**
- [Packer](https://developer.hashicorp.com/packer) ≥ **1.10**
- [packer-plugin-sdk](https://github.com/hashicorp/packer-plugin-sdk) ≥ **0.5.2**

---

## Build from Source

Clone the repository and run:

```bash
go generate ./...
make dev
```

This will build the plugin binary:

- On Linux/macOS → `packer-plugin-stackit`
- On Windows → `packer-plugin-stackit.exe`

---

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

👉 Note: there is no `packer plugins list` command — you can simply try `packer init` or `packer build` to confirm that the plugin is loaded correctly.

---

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

---

### Typical Build Flow

- Generate and import temporary SSH keypair
- Create STACKIT server
- Attach public IP and connect via SSH
- Run provisioners (e.g. `apt-get update`, install packages, copy files)
- Create an image from the server
- Cleanup: delete server, public IP, and temporary keypair

---

## Running Acceptance Tests

Once installed locally, run:

```bash
PACKER_ACC=1 go test -count 1 -v ./... -timeout=120m
```

---

## Next Steps

- Extend the builder with more options (flavors, volumes, security groups, etc.)
- Add provisioners or post-processors if needed
- Register the plugin on the [Packer integrations portal](https://developer.hashicorp.com/packer/integrations)
