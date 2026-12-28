package provider

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Oxtle tidies some input (trims spaces, adds the slash to a bare address). The state keeps
// what you wrote when the server's answer means the same, so plans stay quiet.
func text(prior types.String, server *string, same func(a, b string) bool) types.String {
	if server == nil {
		return types.StringNull()
	}
	if !prior.IsNull() && !prior.IsUnknown() && same(prior.ValueString(), *server) {
		return prior
	}
	return types.StringValue(*server)
}

func sameTrimmed(a, b string) bool { return strings.TrimSpace(a) == strings.TrimSpace(b) }

func sameFold(a, b string) bool { return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) }

func sameAddress(a, b string) bool {
	normal := func(v string) string {
		u, err := url.Parse(strings.TrimSpace(v))
		if err != nil {
			return v
		}
		u.Host = strings.ToLower(u.Host)
		u.Scheme = strings.ToLower(u.Scheme)
		if u.Path == "" {
			u.Path = "/"
		}
		return u.String()
	}
	return normal(a) == normal(b)
}

func sameInstant(a, b string) bool {
	x, errA := time.Parse(time.RFC3339Nano, a)
	y, errB := time.Parse(time.RFC3339Nano, b)
	return errA == nil && errB == nil && x.Equal(y)
}

func known(v interface {
	IsNull() bool
	IsUnknown() bool
}) bool {
	return !v.IsNull() && !v.IsUnknown()
}

// An absent value is sent as JSON null.
func optional(v types.String) any {
	if !known(v) {
		return nil
	}
	return v.ValueString()
}

func number(v *int64) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*v)
}

func sameJSON(a, b any) bool {
	x, errA := json.Marshal(a)
	y, errB := json.Marshal(b)
	return errA == nil && errB == nil && bytes.Equal(x, y)
}
