# oxtle_monitor

A monitor. Destroying it archives it in Oxtle.

```terraform
resource "oxtle_monitor" "site" {
  name = "Website"
  url  = "https://example.com"
}

resource "oxtle_monitor" "backup" {
  name     = "Nightly backup"
  kind     = "heartbeat"
  schedule = "0 3 * * *"
  timezone = "America/Chicago"
}
```

| Attribute | Description |
| --- | --- |
| `id` | Set by Oxtle. |
| `name` | Required. |
| `kind` | `http` (default), `heartbeat`, `tcp`, `dns`, `tls`, `imap`, `pop3`, `udp` or `domain`. Changing it replaces the monitor. |
| `url` | Address for an http monitor. |
| `hostname` | Host for tcp, dns, tls, imap, pop3, udp and domain monitors. |
| `port` | Port for tcp, imap, pop3 and udp. |
| `dns_expected` | Value the DNS answer must contain. |
| `tls_min_days` | Days of warning before a certificate or domain ends. |
| `interval_seconds` | Seconds between checks or expected heartbeats. |
| `timeout_seconds` | Seconds to wait for an answer. |
| `grace_seconds` | Heartbeat: how late it may be. |
| `schedule` | Heartbeat: cron schedule. Needs timezone. |
| `timezone` | Heartbeat: IANA time zone of the schedule. |
| `private_location_id` | Check from this private location. |
| `content_text` | Text to look for in the page. Needs content_mode. |
| `content_mode` | contains or absent. |
| `request_method` | HTTP method. GET when unset. |
| `request_body` | Body to send. |
| `dns_type` | DNS record type. |
| `expected_status` | HTTP status that counts as up. Any 2xx when unset. |
| `on_demand` | Heartbeat: down only while a failure is reported. |
| `request_headers` | Headers to send. Stored in state, so do not put secrets here. |
| `paused` | Stop or resume checking. |

Import by id.
