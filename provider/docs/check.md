---
page_title: "systeam_check Resource - systeam"
subcategory: ""
description: |-
  Manages a health check.
---

# systeam_check (Resource)

Manages a health check.

## Custom HTTP headers are write-only

The SysChecks API never returns custom header values: every value in
`http_headers` comes back as `"********"`. The provider therefore keeps the
values from your program in state and never refreshes them from the API.

- A header value changed outside Pulumi (web UI, API) is **not** detected;
  the next update that changes `http_headers` sends the configured values again.
- A header **name** added or removed outside Pulumi is detected: `pulumi preview`
  shows a change to `http_headers` and `pulumi up` restores the configured set.
- Removing `http_headers` from the program clears all headers on the check
  (the provider sends `{}`).

Importing an existing check cannot recover header values: after import the
state holds the header names with masked values, so the first `pulumi preview`
shows a change to `http_headers` (displayed as a secret) and the first
`pulumi up` sends the values from your program. If the program has no
`http_headers`, that update clears the headers on the check.
