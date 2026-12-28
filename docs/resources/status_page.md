# oxtle_status_page

A status page. Destroying it unpublishes and deletes it.

```terraform
resource "oxtle_status_page" "public" {
  slug       = "example"
  title      = "Example status"
  published  = true
  components = [{ monitor_id = oxtle_monitor.site.id, label = "Website" }]
}
```

| Attribute | Description |
| --- | --- |
| `id` | Set by Oxtle. |
| `slug` | Required. The page's address: `/status/<slug>`. |
| `title` | Required. |
| `published` | Default `false`. |
| `components` | Required list of `monitor_id`, `label` (public name) and optional `group`. |

Import by id.
