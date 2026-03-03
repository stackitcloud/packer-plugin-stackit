# Full configuration — every field explicitly set.
# Usage: packer build -var-file=full.pkrvars.hcl template.pkr.hcl

service_account_key_path = "sa-key.json"
project_id               = "b6919590-2081-4f5b-81ed-2d8eef06db82"

# endpoint = "https://iaas.api.eu01.qa.stackit.cloud"
region                   = "eu01"
availability_zone        = "eu01-1"
machine_type             = "g1.1"
image_id                 = "13521a55-8f5a-4098-b9d7-7e9653fe52df"
network_id               = "8dd61b49-93f9-45b0-9e10-c5dfbf9fb438"
security_group_id        = "450d8e1e-1a1f-44b5-9f47-e2cb9717921c"
boot_volume_size         = 4
image_name               = "packer-image-full"
labels = {
  environment = "production"
  team        = "platform"
}

