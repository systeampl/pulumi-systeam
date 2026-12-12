---
page_title: "systeam_notification_channel Resource - systeam"
subcategory: ""
description: |-
  Manages a notification channel.
---

# systeam_notification_channel (Resource)

Manages a notification channel.

Store webhook URLs as encrypted Pulumi config secrets before running `pulumi up` (for example: `pulumi config set --secret slackWebhookUrl "https://hooks.slack.com/services/T000/B000/XXXX"` and `pulumi config set --secret webhookUrl "https://alerts.example.com/hook"`).

## Example Usage

<!--Start PulumiCodeChooser -->
```typescript
import * as pulumi from "@pulumi/pulumi";
import * as systeam from "@pulumi/systeam";

const config = new pulumi.Config();
const slackWebhookUrl = config.requireSecret("slackWebhookUrl");
const webhookUrl = config.requireSecret("webhookUrl");

const email = new systeam.NotificationChannel("email", {
    name: "Ops Email",
    channelType: "email",
    organizationId: 1,
    config: {
        recipients: "ops@example.com,oncall@example.com",
    },
});
const slack = new systeam.NotificationChannel("slack", {
    name: "Ops Slack",
    channelType: "slack",
    organizationId: 1,
    config: {
        webhook_url: slackWebhookUrl,
    },
});
const webhook = new systeam.NotificationChannel("webhook", {
    name: "Ops Webhook",
    channelType: "webhook",
    organizationId: 1,
    config: {
        url: webhookUrl,
    },
});
```
```python
import pulumi
import pulumi_systeam as systeam

config = pulumi.Config()
slack_webhook_url = config.require_secret("slackWebhookUrl")
webhook_url = config.require_secret("webhookUrl")

email = systeam.NotificationChannel(
    "email",
    name="Ops Email",
    channel_type="email",
    organization_id=1,
    config={
        "recipients": "ops@example.com,oncall@example.com",
    },
)
slack = systeam.NotificationChannel(
    "slack",
    name="Ops Slack",
    channel_type="slack",
    organization_id=1,
    config={
        "webhook_url": slack_webhook_url,
    },
)
webhook = systeam.NotificationChannel(
    "webhook",
    name="Ops Webhook",
    channel_type="webhook",
    organization_id=1,
    config={
        "url": webhook_url,
    },
)
```
```csharp
using System.Collections.Generic;
using Pulumi;
using Systeam = Pulumi.Systeam;

return await Deployment.RunAsync(() =>
{
    var config = new Config();
    var slackWebhookUrl = config.RequireSecret("slackWebhookUrl");
    var webhookUrl = config.RequireSecret("webhookUrl");

    var email = new Systeam.NotificationChannel("email", new()
    {
        Name = "Ops Email",
        ChannelType = "email",
        OrganizationId = 1,
        Config =
        {
            { "recipients", "ops@example.com,oncall@example.com" },
        },
    });

    var slack = new Systeam.NotificationChannel("slack", new()
    {
        Name = "Ops Slack",
        ChannelType = "slack",
        OrganizationId = 1,
        Config =
        {
            { "webhook_url", slackWebhookUrl },
        },
    });

    var webhook = new Systeam.NotificationChannel("webhook", new()
    {
        Name = "Ops Webhook",
        ChannelType = "webhook",
        OrganizationId = 1,
        Config =
        {
            { "url", webhookUrl },
        },
    });
});
```
```go
package main

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
	"github.com/systeampl/pulumi-systeam/sdk/go/systeam"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cfg := config.New(ctx, "")
		slackWebhookUrl := cfg.RequireSecret("slackWebhookUrl")
		webhookUrl := cfg.RequireSecret("webhookUrl")

		_, err := systeam.NewNotificationChannel(ctx, "email", &systeam.NotificationChannelArgs{
			Name:           pulumi.String("Ops Email"),
			ChannelType:    pulumi.String("email"),
			OrganizationId: pulumi.Int(1),
			Config: pulumi.StringMap{
				"recipients": pulumi.String("ops@example.com,oncall@example.com"),
			},
		})
		if err != nil {
			return err
		}
		_, err = systeam.NewNotificationChannel(ctx, "slack", &systeam.NotificationChannelArgs{
			Name:           pulumi.String("Ops Slack"),
			ChannelType:    pulumi.String("slack"),
			OrganizationId: pulumi.Int(1),
			Config: pulumi.StringMap{
				"webhook_url": slackWebhookUrl,
			},
		})
		if err != nil {
			return err
		}
		_, err = systeam.NewNotificationChannel(ctx, "webhook", &systeam.NotificationChannelArgs{
			Name:           pulumi.String("Ops Webhook"),
			ChannelType:    pulumi.String("webhook"),
			OrganizationId: pulumi.Int(1),
			Config: pulumi.StringMap{
				"url": webhookUrl,
			},
		})
		return err
	})
}
```
```yaml
configuration:
  slackWebhookUrl:
    type: string
    secret: true
  webhookUrl:
    type: string
    secret: true
resources:
  email:
    type: systeam:NotificationChannel
    properties:
      name: Ops Email
      channelType: email
      organizationId: 1
      config:
        recipients: ops@example.com,oncall@example.com
  slack:
    type: systeam:NotificationChannel
    properties:
      name: Ops Slack
      channelType: slack
      organizationId: 1
      config:
        webhook_url: ${slackWebhookUrl}
  webhook:
    type: systeam:NotificationChannel
    properties:
      name: Ops Webhook
      channelType: webhook
      organizationId: 1
      config:
        url: ${webhookUrl}
```
<!--End PulumiCodeChooser -->

## Schema

### Required

- `channel_type` (String) Channel type.
- `config` (Map of String) Channel configuration as key-value string pairs. Keys depend on `channel_type`, e.g. email: `{ recipients = "ops@example.com,oncall@example.com" }` (comma-separated string); slack/discord/msteams: `{ webhook_url = "https://..." }`; webhook: `{ url = "https://..." }`.
- `name` (String) Notification channel name.

### Optional

- `is_active` (Boolean) Whether the channel is active.
- `organization_id` (Number) Organization ID that owns this channel.

### Read-Only

- `id` (Number) Notification channel ID.
