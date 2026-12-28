terraform {
  required_providers {
    oxtle = {
      source = "SASNemesis3/oxtle"
    }
  }
}

# The key comes from OXTLE_API_KEY.
provider "oxtle" {}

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

resource "oxtle_status_page" "public" {
  slug       = "example"
  title      = "Example status"
  published  = true
  components = [{ monitor_id = oxtle_monitor.site.id, label = "Website" }]
}

resource "oxtle_maintenance_window" "upgrade" {
  title      = "Database upgrade"
  monitor_id = oxtle_monitor.site.id
  starts_at  = "2027-03-01T22:00:00Z"
  ends_at    = "2027-03-01T23:00:00Z"
}

data "oxtle_people" "all" {}

resource "oxtle_on_call_schedule" "ops" {
  name      = "Operations"
  timezone  = "America/Chicago"
  starts_on = "2027-01-04"
  members   = [data.oxtle_people.all.ids["you@example.com"]]
}
