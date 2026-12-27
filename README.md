# terraform-provider-protonpass

Unofficial OpenTofu and Terraform provider for [Proton Pass](https://proton.me/pass),
built on the official [`pass-cli`](https://protonpass.github.io/pass-cli/).
It is not affiliated with or endorsed by Proton AG.

> **Status: early development.** No release yet. The [design](docs/design.md) states what
> the first release must do and the rules it keeps.

## Why another Proton Pass provider

| Goal | How |
| --- | --- |
| No secret on a command line | Every secret value reaches `pass-cli` on stdin (`--from-template -`); argv carries IDs and names only. |
| No secret in state or plan | Secrets are read through **ephemeral resources** and written through **write-only attributes** (OpenTofu 1.11 or later, Terraform 1.11 or later). |
| Least-privilege automation | Personal access token (PAT) grants are resources, so item-scoped `viewer` and `editor` grants are reviewed in Git. |
| Works headless | The provider uses an existing `pass-cli` session or logs in with `PROTON_PASS_PERSONAL_ACCESS_TOKEN` from the environment. |

## Planned interface

```hcl
provider "protonpass" {}

data "protonpass_vault" "ops" {
  name = "Operations"
}

resource "protonpass_folder" "backups" {
  share_id = data.protonpass_vault.ops.share_id
  name     = "backups"
}

resource "protonpass_custom_item" "s3" {
  share_id  = data.protonpass_vault.ops.share_id
  folder_id = protonpass_folder.backups.id
  title     = "BACKUP_S3_CREDENTIALS"

  hidden_fields_wo = {
    access_key_id     = var.backup_access_key_id
    secret_access_key = var.backup_secret_access_key # ephemeral variable
  }
  hidden_fields_wo_version = 1
}

resource "protonpass_pat_access" "backup_job_reads_s3" {
  pat_name = "backup-job"
  share_id = data.protonpass_vault.ops.share_id
  item_id  = protonpass_custom_item.s3.item_id
  role     = "viewer"
}

ephemeral "protonpass_item_field" "token" {
  share_id = data.protonpass_vault.ops.share_id
  title    = "API_TOKEN"
  field    = "Secret"
}
```

## Development

Requirements: Go 1.26 or later, `pass-cli` 2.8 or later (below 3.0),
OpenTofu 1.11 or later.

```bash
go vet ./...
go test ./...
go build -o terraform-provider-protonpass .
```

The unit tests replace `pass-cli` with the test binary itself, record every
argv and stdin, and fail if a canary secret reaches argv or a diagnostic.

Implemented so far: the provider (`cli_path`, `pass-cli` version check) and
the `protonpass_vault` data source.

## License

[MPL-2.0](LICENSE).
