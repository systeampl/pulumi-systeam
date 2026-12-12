import json

import pulumi
import pulumi_systeam as systeam

# Provider configured via env vars: SYSTEAM_API_URL=https://syschecks.com, SYSTEAM_API_TOKEN=pat_...

# Look up organization
org = systeam.get_organization(slug="my-org")

# Create a project
project = systeam.Project(
    "my-project",
    name="Production Services",
    organization_id=org.id,
)

# Create a check (geo_monitoring_enabled omitted so the server applies its per-type default).
# Pulumi resource `.id` outputs are strings, so convert to int for numeric foreign-key fields.
check = systeam.Check(
    "api-health",
    name="API Health Check",
    project_id=project.id.apply(int),
    type="uptime",
    url="https://api.example.com/health",
    interval=60,
    timeout=10,
    bot_ua_comparison_enabled=True,
    bot_ua_interval=1800,
)

# Create notification channel
slack_channel = systeam.NotificationChannel(
    "slack-alerts",
    name="Slack Alerts",
    organization_id=org.id,
    channel_type="slack",
    config={
        "webhook_url": "https://hooks.slack.com/services/T000/B000/XXXX",
    },
)

# Create SLO
slo = systeam.CheckSlo(
    "api-slo",
    check_id=check.id.apply(int),
    target_percentage=99.9,
    window_days=30,
)

# Create a playbook with strict PlaybookConditions and a wait step
playbook = systeam.Playbook(
    "escalate-after-wait",
    organization_id=org.id,
    name="Wait and notify",
    trigger_type="check_status_change",
    is_active=True,
    trigger_conditions=json.dumps(
        {
            "logic": "AND",
            "conditions": [
                {"field": "status", "operator": "equals", "value": "DOWN"},
            ],
        }
    ),
    steps=[
        systeam.PlaybookStepArgs(
            step_order=1,
            name="Wait before notifying",
            action_type="wait",
            config=json.dumps({"minutes": 2}),
        ),
        systeam.PlaybookStepArgs(
            step_order=2,
            name="Send custom alert",
            action_type="send_custom_notification",
            config=slack_channel.id.apply(
                lambda cid: json.dumps(
                    {"channel_id": int(cid), "message": "Check still DOWN after 2m"}
                )
            ),
        ),
    ],
)

pulumi.export("check_id", check.id)
pulumi.export("project_id", project.id)
pulumi.export("playbook_id", playbook.id)
