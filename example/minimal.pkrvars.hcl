# Minimal configuration — only required fields.
# Usage: packer build -var-file=example/minimal.pkrvars.hcl example/template.pkr.hcl

service_account_key_path = "sa-key.json"
project_id               = "b6919590-2081-4f5b-81ed-2d8eef06db82"
image_id                 = "13521a55-8f5a-4098-b9d7-7e9653fe52df"
image_name               = "image-minimal"
