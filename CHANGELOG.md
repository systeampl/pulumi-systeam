# Changelog

All notable changes to `pulumi-systeam` are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.3] - 2026-12-14

Rebuilt against published `github.com/systeampl/terraform-provider-systeam v0.5.3`.

### Changed
- **`Check.http_headers` is write-only:** The SysChecks API now masks every custom header value as `"********"`. Inherits the upstream `terraform-provider-systeam v0.5.3` change: configured header values stay in state and are never refreshed from the API, drift is reported only when the set of header names differs, and removing `http_headers` from the program clears all headers on the check. `http_headers` is no longer a computed output.
- Importing a check cannot recover header values; the first `pulumi up` after import sends the values from the program. Documented in the `Check` resource docs (`provider/docs/check.md`, overriding the upstream Terraform page whose import section the bridge could not convert).
- Regenerated `schema.json` and the Python SDK. The regeneration also fixes `pulumi_systeam.config` to import `_utilities` from the parent package (`from .. import _utilities`).

## [0.5.2] - 2026-12-12

Rebuilt against published `github.com/systeampl/terraform-provider-systeam v0.5.2` and `github.com/systeampl/syschecks-go v0.6.2`.

### Fixed
- **`Check.escalation_policy_id` on create:** Inherits upstream `terraform-provider-systeam v0.5.2` fix so creating a `Check` with `escalation_policy_id=policy.id.apply(int)` persists the escalation policy on initial `pulumi up` without `inconsistent result after apply`.

## [0.5.1] - 2026-12-12

Rebuilt against published `github.com/systeampl/terraform-provider-systeam v0.5.1`.

### Fixed
- **`NotificationChannel` masked secret config preservation:** Inherits upstream `terraform-provider-systeam v0.5.1` fix so secret-bearing channels (Slack `webhook_url`, Discord, Teams, webhook `url` + server-generated `signing_secret`, etc.) no longer fail with inconsistent-result errors or perpetual preview diffs when the backend returns `"******"`.
- **Python examples & documentation (`.apply(int)` for resource `.id` and `get_organization(slug=...)`):** Fixed `README.md`, `README-pypi.md`, and `examples/python/__main__.py` to pass `project.id.apply(int)` and `check.id.apply(int)` into integer foreign-key fields (avoiding `Expected a Number`), pass the required `slug` argument to `systeam.get_organization(slug="my-org")`, and documented why Pulumi resource `.id` outputs are `Output[str]` while data-source IDs like `get_organization(slug=...).id` are already `int`.

## [0.5.0] - 2026-12-11

Rebuilt against published `github.com/systeampl/terraform-provider-systeam v0.5.0` and
`github.com/systeampl/syschecks-go v0.6.0` (curated OpenAPI spec
`backend_source_sha: 092977b31a4501727e6a0468b49be86a3de856b4`,
`curated_sha256: 23378ac9c04f8eb9bdc664a21b3e1895aa75919660165f460d9b219628104c7a`).

### Breaking / Behavioral Changes
- **`Check.geo_monitoring_enabled`**: No longer defaults to `False` client-side when omitted. Leaving it unset delegates the per-check-type default to the server (matching Terraform v0.5.0 and the web UI). Existing v0.4.0 stack states preserve their stored value with zero diff.
- **`Playbook.trigger_conditions`**: The backend now enforces strict `PlaybookConditions` JSON (`{"logic":"AND"|"OR","conditions":[{"field":"...","operator":"...","value":"..."}]}`) and rejects unknown keys. Update any free-form JSON maps before applying.
- **`IntegrationKey.alert_timeout_seconds`**: Now updates in place via `PATCH` without rotating the creation-only secret `token`.

### Added
- **Full write-field parity across all 15 bridged resources (0 unmapped fields against pinned `.syschecks-contract.json`):**
  - `Check`: `bot_ua_comparison_enabled`, `bot_ua_interval`, `geo_excluded_locations`, `owner_user_id`, `flap_detection_enabled`, `flap_threshold`, `flap_window_minutes`, `pagespeed_enabled`, `pagespeed_interval` (server-defaulted when unset), `pagespeed_budget_score`, `pagespeed_budget_load_ms`, `pagespeed_budget_size_kb`, `pagespeed_excluded_locations`, `dns_change_detection_enabled`, `dns_change_alert_channel_ids`, `dns_dnssec_enabled`.
  - `StatusPage`: `organization_id`, `accent_color`, `theme`, `show_inbound_incidents`, `inbound_min_severity`.
  - `MaintenanceWindow`: `show_on_status_page`, `notify_before_minutes`, plus UTC instant-equality preservation for `start_time`/`end_time`.
  - `EscalationPolicy`: `reminder_interval_minutes`.
  - `OncallSchedule`: nullable participant `user_id` + `pending_membership_id`, `rotation_start`, `rotation_end`, `rotation_length`, `rotation_unit`.
  - `IntegrationKey`: `alert_timeout_seconds` (in-place `PATCH`).
  - `Playbook`: `is_active` and `"wait"` step `action_type`.
  - `Service`: `slack_channel`, `metadata_json`.
- Pinned `.syschecks-spec.json` and `.syschecks-contract.json` with offline schema-parity, secret-annotation, and doc-hygiene tests (`provider/provider_test.go`).
- Added `.github/workflows/ci.yml` testing Go provider build/vet/tests and Python SDK wheel build/import.
- Fixed `examples/python/__main__.py` to match the generated `pulumi_systeam` Python SDK signatures.

### Fixed
- Marked `NotificationChannel.config` as secret (`secret: true` for both inputs and outputs) so webhook URLs, bot tokens, and channel credentials are always encrypted in Pulumi stack state.
- `StatusPage` now sends `organization_id` on create (in `v0.4.0` status pages were created without `organization_id`, leaving `organization_id = NULL` under personal scope).
- Set `PluginDownloadURL` to `github://api.github.com/systeampl/pulumi-systeam` in `provider/resources.go` (emitted into `schema.json` and `sdk/python/pulumi_systeam/pulumi-plugin.json`) so `pip install pulumi_systeam && pulumi up` automatically downloads `pulumi-resource-systeam` from GitHub Releases instead of failing with HTTP 403 against `get.pulumi.com`.

## [0.4.0] - 2026-09-05

- Rebuilt against `terraform-provider-systeam v0.4.1` (DOM assertions / selector-scoped content matching).
