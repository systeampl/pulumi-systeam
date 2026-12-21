# Pulumi Provider for Syschecks (SysTeam)

A [Pulumi](https://www.pulumi.com/) provider for **Syschecks** (SysTeam
Healthchecks), wrapping the official
[Terraform provider](https://github.com/systeampl/terraform-provider-systeam)
via the Pulumi-Terraform Bridge. **Full parity — all 15 resources**, identical
behaviour to Terraform.

## Installation

Install the Python SDK:

```bash
pip install pulumi_systeam
```

## Configuration

Via environment variables:

```bash
export SYSTEAM_API_URL=https://syschecks.com    # base URL (no /api suffix)
export SYSTEAM_API_TOKEN=pat_xxxxx              # a Personal Access Token
```

Or in Pulumi config:

```bash
pulumi config set systeam:apiUrl https://syschecks.com
pulumi config set --secret systeam:apiToken pat_xxxxx
```

## Resources

`Project`, `Check`, `CheckSlo`, `NotificationChannel`, `EscalationPolicy`,
`OncallSchedule`, `StatusPage`, `MaintenanceWindow`, `IntegrationKey`, `Team`,
`Service`, `Playbook`, `LifecycleWatch`, `ContactMethod`,
`AgentRegistrationToken`.

Data sources: `get_organization()`, `get_project()`, `get_team()`, `get_service()`,
`get_escalation_policy()`, `get_oncall_schedule()`, `get_notification_channel()`.

Run Now (running a check immediately) is not a resource: it is an imperative action, not
declared state, so this provider has no resource or data source for it. Use the
`syschecks checks run-now` CLI, the Go or Python SDK, the Ansible module
`systeampl.monitoring.check_run_now` or the Salt function `systeam_monitoring.check_run_now`.

## Example

```python
import pulumi_systeam as systeam

org = systeam.get_organization(slug="my-org")
project = systeam.Project("production", name="Production", organization_id=org.id)

check = systeam.Check(
    "api-health",
    name="API Health",
    type="uptime",
    project_id=project.id.apply(int),
    url="https://api.example.com/healthz",
    interval=60,
)

systeam.CheckSlo(
    "api-slo",
    check_id=check.id.apply(int),
    target_percentage=99.9,
    window_days=30,
)
```

### Resource IDs and numeric foreign keys

Pulumi resource `.id` outputs (e.g. `project.id`, `check.id`, `escalation_policy.id`)
are always `Output[str]` per the Pulumi resource model, while SysChecks foreign-key
inputs (`project_id`, `check_id`, `escalation_policy_id`, `organization_id`,
`check_ids`, etc.) expect integers. Convert resource `.id` outputs with `.apply(int)`:

- `project_id=project.id.apply(int)`
- `check_id=check.id.apply(int)`
- `check_ids=[check.id.apply(int)]`
- Data sources such as `systeam.get_organization()` already return `org.id` as an `int`.

See [examples/python/](examples/python/) for a complete example.

## How it works

This provider is generated from the Terraform provider's schema via the
Pulumi-Terraform Bridge, so every resource behaves exactly as its Terraform
counterpart. To regenerate after a Terraform provider change:

```bash
make generate_sdk
```

## Learn more

[SysChecks](https://syschecks.com) is uptime monitoring, status pages and on-call in one platform.

- [Infrastructure as code with SysChecks: Terraform/OpenTofu, Pulumi, Salt](https://syschecks.com/docs/iac)
- [API reference](https://syschecks.com/docs/api)
- [Uptime and API monitoring from 17 locations](https://syschecks.com/features/multi-location-monitoring)
- [Status pages](https://syschecks.com/features/status-pages)
- [On-call, escalations and incident management](https://syschecks.com/features/incident-management)
- [SLA / SLO reporting](https://syschecks.com/docs/sla-slo)
- [AI model deprecation and shutdown dates](https://syschecks.com/ai-model-shutdowns)
- [Pricing](https://syschecks.com/pricing)

## License

Apache 2.0.
