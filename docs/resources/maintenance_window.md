# oxtle_maintenance_window

A one-off maintenance window. It can be changed until it starts. Destroying it cancels it if it has not ended.

```terraform
resource "oxtle_maintenance_window" "upgrade" {
  title      = "Database upgrade"
  monitor_id = oxtle_monitor.site.id
  starts_at  = "2027-03-01T22:00:00Z"
  ends_at    = "2027-03-01T23:00:00Z"
}
```

| Attribute | Description |
| --- | --- |
| `id` | Set by Oxtle. |
| `title` | Required. |
| `monitor_id` | All of the company's monitors when unset. |
| `company_id` | Your own company when unset. Changing it replaces the window. |
| `starts_at` | Required. RFC 3339. |
| `ends_at` | Required. RFC 3339, at most 7 days after the start. |
| `revision` | Set by Oxtle. |

Import by id.
