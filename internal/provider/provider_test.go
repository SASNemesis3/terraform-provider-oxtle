package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A stand-in for the v1 API that stores what it is sent and tidies it the way Oxtle does.
type fake struct {
	t     *testing.T
	mu    sync.Mutex
	next  int
	items map[string]map[string]map[string]any
}

func (f *fake) id() string {
	f.next++
	return "00000000-0000-4000-8000-" + strings.Repeat("0", 12-len(strconv.Itoa(f.next))) + strconv.Itoa(f.next)
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(status int, v any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	if r.Header.Get("Authorization") != "Bearer test-key" {
		answer(401, map[string]any{"error": "bad key"})
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	kind := parts[0]
	if f.items[kind] == nil {
		f.items[kind] = map[string]map[string]any{}
	}
	single := map[string]string{"monitors": "monitor", "status-pages": "statusPage", "maintenance": "maintenanceWindow"}[kind]
	body := map[string]any{}
	if r.Method == http.MethodPost {
		if r.Header.Get("Idempotency-Key") == "" {
			answer(400, map[string]any{"error": "no idempotency key"})
			return
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		f.t.Logf("REQUEST %s %s", r.URL.Path, raw)
	}
	var item map[string]any
	if len(parts) > 1 {
		if item = f.items[kind][parts[1]]; item == nil {
			answer(404, map[string]any{"error": "not found"})
			return
		}
	}
	schedules := func() []any {
		list := []any{}
		for _, s := range f.items["on-call"] {
			list = append(list, s)
		}
		return list
	}
	switch {
	case kind == "on-call" && r.Method == http.MethodGet:
		answer(200, map[string]any{"schedules": schedules(), "people": []any{map[string]any{"id": "00000000-0000-4000-8000-0000000000aa", "email": "ann@example.invalid"}}})
	case kind == "private-locations":
		answer(200, map[string]any{"privateLocations": []any{map[string]any{"id": "00000000-0000-4000-8000-0000000000bb", "name": "office"}}})
	case r.Method == http.MethodGet:
		answer(200, map[string]any{single: item})
	case len(parts) == 3 && parts[2] == "pause", len(parts) == 3 && parts[2] == "resume":
		item["paused"] = parts[2] == "pause"
		answer(200, map[string]any{single: item})
	case len(parts) == 3 && (parts[2] == "archive" || parts[2] == "delete"):
		delete(f.items[kind], parts[1])
		answer(200, map[string]any{"ok": true})
	case len(parts) == 3 && parts[2] == "unpublish":
		item["published"] = false
		answer(200, map[string]any{"ok": true})
	case len(parts) == 3 && parts[2] == "cancel":
		item["status"] = "canceled"
		answer(200, map[string]any{single: item})
	default:
		if item == nil {
			item = map[string]any{"id": f.id(), "paused": false, "status": "scheduled", "revision": float64(0)}
			f.items[kind][item["id"].(string)] = item
		}
		for k, v := range body {
			item[k] = v
		}
		if rev, ok := item["revision"].(float64); ok {
			item["revision"] = rev + 1
		}
		if kind == "monitors" {
			tidyMonitor(item, body)
		}
		if kind == "on-call" {
			answer(200, map[string]any{"scheduleId": item["id"], "schedules": schedules()})
			return
		}
		answer(200, map[string]any{single: item})
	}
}

func tidyMonitor(item, body map[string]any) {
	set := func(k string, v any) {
		if _, ok := body[k]; !ok {
			item[k] = v
		}
	}
	switch item["kind"] {
	case "http":
		if u, ok := item["url"].(string); ok && strings.Count(u, "/") == 2 {
			item["url"] = u + "/"
		}
		set("intervalSeconds", 60)
		set("timeoutSeconds", 5)
	case "heartbeat":
		set("intervalSeconds", 60)
		set("graceSeconds", 60)
		item["timeoutSeconds"] = 5
	}
}

func TestResources(t *testing.T) {
	server := httptest.NewServer(&fake{t: t, items: map[string]map[string]map[string]any{}})
	defer server.Close()
	provider := `provider "oxtle" {
  api_key = "test-key"
  url     = "` + server.URL + `"
}
`
	config := func(title, paused string) string {
		return provider + `
data "oxtle_people" "all" {}
data "oxtle_private_locations" "all" {}

resource "oxtle_monitor" "site" {
  name         = "Site"
  url          = "https://example.com"
  content_text = "Welcome"
  content_mode = "contains"
  paused       = ` + paused + `
}

resource "oxtle_monitor" "job" {
  name     = "Nightly job"
  kind     = "heartbeat"
  schedule = "0 3 * * *"
  timezone = "America/Chicago"
}

resource "oxtle_monitor" "inside" {
  name                = "Intranet"
  url                 = "http://intranet/"
  private_location_id = data.oxtle_private_locations.all.ids["office"]
  request_method      = "POST"
  request_headers     = { "X-Probe" = "1" }
  request_body        = "ping"
}

resource "oxtle_status_page" "main" {
  slug       = "example"
  title      = "` + title + `"
  published  = true
  components = [{ monitor_id = oxtle_monitor.site.id, label = "Website" }]
}

resource "oxtle_maintenance_window" "upgrade" {
  title      = "` + title + `"
  monitor_id = oxtle_monitor.site.id
  starts_at  = "2027-03-01T22:00:00Z"
  ends_at    = "2027-03-01T23:00:00Z"
}

resource "oxtle_on_call_schedule" "ops" {
  name      = "` + title + `"
  timezone  = "UTC"
  starts_on = "2027-01-04"
  members   = [data.oxtle_people.all.ids["ann@example.invalid"]]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"oxtle": providerserver.NewProtocol6WithError(New("test")()),
		},
		Steps: []resource.TestStep{
			// Each step also checks that a second plan finds nothing to change.
			{Config: config("Status", "false"), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("oxtle_monitor.site", "url", "https://example.com"),
				resource.TestCheckResourceAttr("oxtle_monitor.site", "interval_seconds", "60"),
				resource.TestCheckResourceAttr("oxtle_monitor.job", "grace_seconds", "60"),
				resource.TestCheckResourceAttr("oxtle_on_call_schedule.ops", "shift_days", "7"),
			)},
			{Config: config("Status", "true"), Check: resource.TestCheckResourceAttr("oxtle_monitor.site", "paused", "true")},
			{Config: config("Renamed", "false"), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("oxtle_status_page.main", "title", "Renamed"),
				resource.TestCheckResourceAttr("oxtle_maintenance_window.upgrade", "revision", "2"),
			)},
			{ResourceName: "oxtle_status_page.main", ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestClientRefusesPlainHTTP(t *testing.T) {
	if _, err := newClient("http://example.com", "k", "test"); err == nil {
		t.Fatal("sent a key over plain HTTP")
	}
}
