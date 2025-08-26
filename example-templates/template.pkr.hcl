packer {
  required_plugins {
    stackit = {
      source  = "github.com/stackitcloud/stackit"
      version = ">= 0.0.1"
    }
  }
}

variable "project_id"        { type = string }
variable "region"            { type = string }
variable "token"             { type = string }
variable "server_name"       { type = string }
variable "availability_zone" { type = string }
variable "machine_type"      { type = string }
variable "image_id"          { type = string }
variable "boot_volume_size"  { type = number }
variable "snapshot_name"     { type = string }

source "stackit" "image" {
  project_id        = var.project_id
  region            = var.region
  token             = var.token
  server_name       = var.server_name
  availability_zone = var.availability_zone
  machine_type      = var.machine_type
  image_id          = var.image_id
  boot_volume_size  = var.boot_volume_size
  snapshot_name     = var.snapshot_name
  mock = "My mock"
}

build {
  name    = "stackit-build"
  sources = ["source.stackit.image"]
}