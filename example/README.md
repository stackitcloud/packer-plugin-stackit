# Set packer plugin path

export PACKER_PLUGIN_PATH="$HOME/.config/packer/plugins"

packer validate -var-file=vars.pkrvars.hcl .

packer build -var-file=vars.pkrvars.hcl .
