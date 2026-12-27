# Design

Audience: contributors and reviewers. This is the contract for the first
release; code that breaks a rule here is a bug.

## Context

Proton Pass has an official CLI, `pass-cli`, with JSON output and personal
access tokens (PATs) that can be granted access to a whole vault or to one
item, with the roles `viewer`, `editor` or `manager`
([PAT docs](https://protonpass.github.io/pass-cli/commands/personal-access-token/)).

An existing community provider, `planeopscc/protonpass`, manages vaults and
items but passes secret values to `pass-cli` as command-line arguments, where
other local users can read them with `ps`
([its security guide](https://registry.terraform.io/providers/planeopscc/protonpass/latest/docs/guides/security-state)).

OpenTofu 1.11 added ephemeral resources and write-only attributes, which keep
values out of state and plan files
([OpenTofu ephemerality](https://opentofu.org/docs/language/ephemerality/)).

## Rules

1. **Secrets travel on stdin only.** argv may hold vault names, share IDs,
   item IDs, titles, field names and roles. A unit test runs every command
   path against a fake `pass-cli` and fails if a canary value appears in argv,
   in an environment variable other than the PAT, in a log or in a diagnostic.
2. **Secrets never persist.** Secret inputs are write-only attributes; secret
   outputs come only from ephemeral resources. Managed resources store IDs,
   titles and non-secret metadata only.
3. **No silent overwrite.** Creating an item whose title already exists in
   the target vault and folder fails unless the configuration imports it.
4. **Grants name their item.** `protonpass_pat_access` requires `item_id`
   unless `allow_whole_vault = true` is set explicitly.
5. **The CLI is pinned and checked.** The provider reads `pass-cli --version`
   at configure time and refuses versions outside the tested range.

## Scope of the first release

| Kind | Name | Notes |
| --- | --- | --- |
| Data source | `protonpass_vault` | Look up by name; returns `share_id` and `vault_id`. |
| Resource | `protonpass_folder` | Create, rename, delete; nested folders through `parent_id`. |
| Resource | `protonpass_custom_item` | Text fields as normal attributes; hidden fields write-only with a version counter. |
| Resource | `protonpass_pat_access` | Item-scoped grant to an existing PAT; no secret involved. |
| Ephemeral | `protonpass_item_field` | Read one field of one item for providers, provisioners and write-only attributes. |

Out of scope at first: creating PATs (their value has no safe sink yet),
login, card and identity items, and sharing vaults with other users.

## Open problem: updates

`pass-cli item update` accepts values only as `--field name=value` arguments.
Until it reads a template from stdin, changing a write-only hidden field
cannot meet rule 1. The first release therefore **replaces** the item when
`hidden_fields_wo_version` changes: it creates the new item from stdin, then
deletes the old one. A replacement gets a new item ID, so item-scoped PAT
grants that reference it are replaced too. An upstream request for
`item update --from-template -` would remove this cost.

## Testing

- Unit tests with a fake `pass-cli` that records argv, stdin and environment
  and asserts rule 1.
- Acceptance tests (`TF_ACC=1`) against a dedicated throwaway vault, with a
  PAT that holds `manager` on that vault only.
- `tofu test` examples under `examples/`.

## Release

GoReleaser builds signed archives for Linux, macOS and Windows on amd64 and
arm64. Releases are GPG-signed for the Terraform Registry and listed in the
OpenTofu Registry.
