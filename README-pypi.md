# Pulumi provider for Syschecks (SysTeam)

Manage your **[Syschecks](https://syschecks.com)** (SysTeam Monitoring) stack as
code with [Pulumi](https://www.pulumi.com/): monitoring checks, projects, status
pages, on-call schedules, escalation policies, SLOs, integration keys, teams,
services, contact methods, lifecycle watches and multi-stage incident
**playbooks**.

Generated from the official
[Terraform provider](https://github.com/systeampl/terraform-provider-systeam)
via the Pulumi-Terraform Bridge — **full parity, identical behaviour** across
all 15 resources.

## Installation

```bash
pip install pulumi_systeam
```

## Configuration

Via environment variables:

```bash
export SYSTEAM_API_URL=https://syschecks.com    # base URL, no /api suffix
export SYSTEAM_API_TOKEN=pat_xxxxx              # a Personal Access Token
```

Or with Pulumi config:

```bash
pulumi config set systeam:apiUrl https://syschecks.com
pulumi config set --secret systeam:apiToken pat_xxxxx
```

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
`check_ids`, etc.) expect integers. Convert resource `.id` outputs with `.apply(int)`
(data sources such as `systeam.get_organization()` already return `org.id` as an `int`).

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

## Links

- Homepage: <https://syschecks.com>
- Source & issues: <https://github.com/systeampl/pulumi-systeam>
- License: Apache-2.0
