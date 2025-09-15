packer {
  required_plugins {
    stackit = {
      source  = "github.com/stackitcloud/stackit"
      version = ">= 0.0.1"
    }
  }
}

variable "network_id"        { type = string }
variable "project_id"        { type = string }
variable "region"            { type = string }
variable "token"             { type = string }
variable "server_name"       { type = string }
variable "availability_zone" { type = string }
variable "machine_type"      { type = string }
variable "image_id"          { type = string }
variable "boot_volume_size"  { type = number }
variable "snapshot_name"     { type = string }
variable "security_group_id" { type = string }

source "stackit" "image" {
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
  mock = "My mock"

  communicator = "ssh"
  ssh_port     = 22
  ssh_username = "ubuntu"
  ssh_timeout  = "1m"
}

build {
  name    = "stackit-build"
  sources = ["source.stackit.image"]

  provisioner "shell" {
    inline_shebang = "/usr/bin/env bash"
    inline = [
      "set -euxo pipefail",
      "echo 'packer OK $(date -Is)' | sudo tee /etc/packer-ok",
      "if command -v apt-get >/dev/null 2>&1; then sudo apt-get update -y && sudo apt-get install -y curl; "  ,
      "elif command -v dnf >/dev/null 2>&1; then sudo dnf -y install curl; ",
      "elif command -v zypper >/dev/null 2>&1; then sudo zypper -n install curl; ",
      "else echo 'no known pkg mgr'; fi",
      "curl --version || true"
    ]
  }

  provisioner "file" {
    content     = "hello from packer\n"
    destination = "/tmp/hello.txt"
  }

  provisioner "shell" {
    inline_shebang = "/usr/bin/env bash"
    inline = [
      "set -e",
      "ls -l /tmp/hello.txt",
      "cat /etc/packer-ok || true"
    ]
  }
}