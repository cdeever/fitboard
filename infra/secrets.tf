# Garmin's Personal API key, in this tenant's OpenBao namespace (ADR-0021 of
# Deevnet). `make garmin-key` asks for it and writes it; it is never in a file
# here, nor in the plan or the state. If OpenBao loses it, paste it again.

variable "garmin_key" {
  type        = string
  default     = ""
  sensitive   = true
  ephemeral   = true
  description = "Set by `make garmin-key` only. Every other plan and apply leaves the key alone."
}

locals {
  # Raised by `make garmin-key` for each new key; 0 is none yet. Commit it.
  garmin_key_version = tonumber(trimspace(file("${path.module}/garmin-key.version")))
  garmin_key_count   = var.backend_workload && local.garmin_key_version > 0 ? 1 : 0
}

resource "deevnet_secret" "garmin" {
  count           = local.garmin_key_count
  tenant          = deevnet_tenant.this.name
  path            = "backend/garmin"
  data_wo         = { api_key = var.garmin_key != "" ? var.garmin_key : null }
  data_wo_version = max(1, local.garmin_key_version) # 0 is refused, even with a count of 0
}

# The backend workload may read that and nothing else. Deleting this cuts it off.
resource "deevnet_secret_reader" "backend" {
  count    = local.garmin_key_count
  tenant   = deevnet_tenant.this.name
  name     = "backend"
  workload = deevnet_workload.backend[0].name
  paths    = [deevnet_secret.garmin[0].path]
}

# What `make deploy` in services/fitboardd gives OpenBao Agent; empty until
# there is a key.
output "garmin_reader" {
  sensitive = true
  value = [for r in deevnet_secret_reader.backend : {
    addr      = r.addr
    namespace = r.namespace
    role_id   = r.role_id
    secret_id = r.secret_id
  }]
}
