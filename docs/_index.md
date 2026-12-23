---
title: SysChecks
meta_desc: Use the SysChecks provider for Pulumi to manage uptime checks, on-call schedules, escalation policies, notification channels and status pages as code.
layout: package
---

The SysChecks provider for Pulumi lets you manage [SysChecks](https://syschecks.com) resources as part of your Pulumi programs: projects, uptime checks and SLOs, notification channels, on-call schedules, escalation policies, maintenance windows, status pages, teams, services and integration keys. SysChecks is hosted uptime monitoring with on-call, incident management and public status pages in one product; it has a free plan.

The provider is bridged from the [SysChecks Terraform provider](https://registry.terraform.io/providers/systeampl/systeam). The plugin binary is downloaded from [GitHub releases](https://github.com/systeampl/pulumi-systeam/releases) on first use.

## Installation

{{< chooser language "typescript,python,go,csharp,java,yaml,hcl" >}}
{{% choosable language typescript %}}

There is no published Node.js SDK yet. Generate one locally from the package:

```bash
pulumi package add systeam
```

{{% /choosable %}}
{{% choosable language python %}}

pip:

Add `pulumi-systeam` to `requirements.txt`, then run:

```bash
pip install -r requirements.txt
```

uv:

```bash
uv add pulumi-systeam
```

Poetry:

```bash
poetry add pulumi-systeam
```

The package is on [PyPI](https://pypi.org/project/pulumi-systeam/) and is imported as `pulumi_systeam`.

{{% /choosable %}}
{{% choosable language go %}}

There is no published Go SDK yet. Generate one locally from the package:

```bash
pulumi package add systeam
```

{{% /choosable %}}
{{% choosable language csharp %}}

There is no published .NET SDK yet. Generate one locally from the package:

```bash
pulumi package add systeam
```

{{% /choosable %}}
{{% choosable language java %}}

There is no published Java SDK yet. Generate one locally from the package:

```bash
pulumi package add systeam
```

{{% /choosable %}}
{{% choosable language yaml %}}

```bash
pulumi package add systeam
```

{{% /choosable %}}
{{% choosable language hcl %}}

The package is bridged from the `systeampl/systeam` Terraform provider. Declare it in your program, then run `pulumi install`:

```hcl
terraform {
  required_providers {
    systeam = {
      source  = "systeampl/systeam"
      version = ">= 0.5.5"
    }
  }
}
```

```bash
pulumi install
```

{{% /choosable %}}
{{< /chooser >}}

## Example Usage

The program below creates a project and an HTTPS uptime check in it. Python is the published SDK, so the example is in Python; the resources and arguments are the same in every language (camelCase outside Python). Set the provider configuration first (see [Configuration](#configuration)).

```python
import pulumi
import pulumi_systeam as systeam

org = systeam.get_organization(slug="my-org")

project = systeam.Project(
    "production",
    name="Production Services",
    organization_id=org.id,
)

# Resource ids are strings in Pulumi; numeric foreign keys take int.
check = systeam.Check(
    "api-health",
    name="API Health Check",
    project_id=project.id.apply(int),
    type="uptime",
    url="https://api.example.com/health",
    interval=60,
    timeout=10,
)

pulumi.export("check_id", check.id)
```


## Configuration

- `apiUrl` (Required) - Base URL of the SysChecks API, `https://syschecks.com` for the hosted service. May also be set with the `SYSTEAM_API_URL` environment variable.
- `apiToken` (Required, Secret) - A SysChecks personal access token (starts with `pat_`), created under Profile, API tokens. May also be set with the `SYSTEAM_API_TOKEN` environment variable.

```bash
pulumi config set systeam:apiUrl https://syschecks.com
pulumi config set systeam:apiToken pat_xxxxxxxx --secret
```

## Resources

- [SysChecks documentation](https://syschecks.com/docs)
- [Infrastructure as code with SysChecks](https://syschecks.com/docs/iac)
- [Source code and issues](https://github.com/systeampl/pulumi-systeam)
