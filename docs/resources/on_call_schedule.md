# oxtle_on_call_schedule

An on-call rotation. Temporary covers are managed in Oxtle.

```terraform
data "oxtle_people" "all" {}

resource "oxtle_on_call_schedule" "ops" {
  name      = "Operations"
  timezone  = "America/Chicago"
  starts_on = "2027-01-04"
  members   = [data.oxtle_people.all.ids["you@example.com"]]
}
```

| Attribute | Description |
| --- | --- |
| `id` | Set by Oxtle. |
| `name` | Required. |
| `company_id` | Only this company's incidents when set. |
| `enabled` | Default `true`. |
| `timezone` | Required. |
| `starts_on` | Required. First shift, `YYYY-MM-DD`. |
| `shift_days` | 1 or 7. Default 7. |
| `handoff_minute` | Minute of the day shifts change. Default 540. |
| `members` | Required. User ids in rotation order. |
| `wait_minutes` | Minutes before the next person is called. Default 5. |
| `rounds` | Times around the rotation. Default 2. |

Import by id.
