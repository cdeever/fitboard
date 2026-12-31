# OpenBao Agent for fitboardd: keeps the Garmin key in memory-backed /run.
# deploy.sh fills in the address and the namespace.
vault {
  address = "@ADDR@"
  ca_cert = "/etc/fitboardd/deevnet-root-ca.pem"
}

auto_auth {
  method {
    type      = "approle"
    namespace = "@NAMESPACE@"
    config {
      role_id_file_path                   = "/run/credentials/fitboardd-secrets.service/role_id"
      secret_id_file_path                 = "/run/credentials/fitboardd-secrets.service/secret_id"
      remove_secret_id_file_after_reading = false
    }
  }
}

template_config {
  static_secret_render_interval = "5m"
  exit_on_retry_failure         = true
}

template {
  contents             = "{{ with secret \"secrets/data/backend/garmin\" }}{{ .Data.data.api_key }}{{ end }}"
  destination          = "/run/fitboardd-secrets/garmin-key"
  perms                = "0600"
  error_on_missing_key = true
}
