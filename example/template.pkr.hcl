packer {
  required_plugins {
    stackit = {
      source  = "github.com/stackitcloud/stackit"
      version = ">= 0.0.1"
    }
  }
}

# --- Authentication ---
variable "service_account_key_path" { 
  type = string 
}

variable "endpoint" {
  type    = string
  default = ""
}

# --- Project & Region ---
variable "project_id" { 
  type = string 
}

variable "region" {
  type    = string
  default = "eu01"
}

variable "availability_zone" {
  type    = string
  default = "eu01-1"
}

# --- Server ---
variable "machine_type" {
  type    = string
  default = "g1.1"
}

variable "image_id" {
  type    = string
  default = ""
}

variable "boot_volume_size" {
  type    = number
  default = 4
}

# --- Networking ---
variable "network_id" {
  type    = string
  default = ""
}

variable "security_group_id" {
  type    = string
  default = ""
}

# --- Image Output ---
variable "image_name" {
  type    = string
  default = ""
}

variable "labels" {
  type    = map(string)
  default = {}
}


# --- SSH ---
variable "keypair_name" {
  type    = string
  default = ""
}

variable "ssh_username" {
  type    = string
  default = "ubuntu"
}

source "stackit" "demo" {
  service_account_key_path = var.service_account_key_path
  project_id        = var.project_id
  region            = var.region
  availability_zone = var.availability_zone
  machine_type     = var.machine_type
  image_id         = var.image_id
  boot_volume_size = var.boot_volume_size
  network_id        = var.network_id
  security_group_id = var.security_group_id
  image_name         = var.image_name
  labels             = var.labels
  endpoint           = var.endpoint
  

  keypair_name = var.keypair_name
  communicator = "ssh"
  ssh_port     = 22
  ssh_username = var.ssh_username
  ssh_timeout  = "1m"
}

build {
  sources = ["source.stackit.demo"]

  provisioner "file" {
    content     = "hello from packer\n"
    destination = "/tmp/hello.txt"
  }

  provisioner "shell" {
    inline_shebang = "/usr/bin/env bash"
    inline = [
      "set -euxo pipefail",
      "export DEBIAN_FRONTEND=noninteractive",
      "sudo apt-get update -y",
      "sudo apt-get install -y --no-install-recommends nano",
      "nano --version || true"
    ]
  }
}
