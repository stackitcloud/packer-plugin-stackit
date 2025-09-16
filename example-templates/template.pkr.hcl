packer {
  required_plugins {
    stackit = {
      source  = "github.com/stackitcloud/stackit"
      version = ">= 0.0.1"
    }
  }
}

variable "network_id" { type = string }
variable "project_id" { type = string }
variable "region" { type = string }
variable "token" { type = string }
variable "server_name" { type = string }
variable "availability_zone" { type = string }
variable "machine_type" { type = string }
variable "image_id" { type = string }
variable "boot_volume_size" { type = number }
variable "snapshot_name" { type = string }
variable "security_group_id" { type = string }

source "stackit" "demo" {
  project_id        = var.project_id
  network_id        = var.network_id
  region            = var.region
  token             = var.token
  server_name       = var.server_name
  availability_zone = var.availability_zone
  machine_type      = var.machine_type
  image_id          = var.image_id
  boot_volume_size  = var.boot_volume_size
  snapshot_name     = var.snapshot_name
  security_group_id = var.security_group_id

  communicator = "ssh"
  ssh_port     = 22
  ssh_username = "ubuntu"
  ssh_timeout  = "1m"
}

build {
  name    = "packer"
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