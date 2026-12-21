package logins

import (
	"strings"
	"testing"
	"time"

	"github.com/sil-org/idp-cli/internal/loginlog"
)

func TestCommas(t *testing.T) {
	for in, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -45000: "-45,000"} {
		if got := commas(in); got != want {
			t.Errorf("commas(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteEntries_CSV(t *testing.T) {
	var b strings.Builder
	entries := []loginlog.Entry{{Time: "2026-10-01 09:00:00", EmployeeNumber: "100", CN: "Doe, Jane", SP: "sp", IDP: "idp", IP: "192.0.2.10"}}
	if err := writeEntries(&b, formatCSV, entries); err != nil {
		t.Fatal(err)
	}
	want := "Time (UTC),User,CN,SP,Hub,IdP,IP\n2026-10-01 09:00:00,100,\"Doe, Jane\",sp,(direct),idp,192.0.2.10\n"
	if b.String() != want {
		t.Errorf("got %q\nwant %q", b.String(), want)
	}
}

func TestWriteGroups_JSON(t *testing.T) {
	var b strings.Builder
	groups := []loginlog.Group{{Key: "hub", Logins: 2, Users: 1}}
	if err := writeGroups(&b, formatJSON, loginlog.ByHub, groups, 1, loginlog.Totals{Logins: 2, Users: 1}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"by": "hub"`, `"logins": 2`, `"key": "hub"`} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("JSON missing %s:\n%s", want, b.String())
		}
	}
}

func TestFilterFlags_RejectsInvertedRange(t *testing.T) {
	ff := filterFlags{since: "2026-10-02", until: "2026-10-01"}
	if _, err := ff.filter(time.Now()); err == nil {
		t.Errorf("expected an error when --until is before --since")
	}
}

func TestWriteGroups_TableFooterCountsAllGroups(t *testing.T) {
	var b strings.Builder
	groups := []loginlog.Group{{Key: "a", Logins: 5, Users: 1}}
	if err := writeGroups(&b, formatTable, loginlog.ByUser, groups, 395, loginlog.Totals{Logins: 9, Users: 395}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "in 395 groups") {
		t.Errorf("footer should count all groups, not just the shown ones:\n%s", b.String())
	}
}

func TestEffectiveLimit(t *testing.T) {
	tests := []struct {
		f        format
		limit    int
		limitSet bool
		want     int
	}{
		{formatTable, 0, false, defaultTableLimit},
		{formatCSV, 0, false, 0}, // a redirected export gets every match by default
		{formatJSON, 0, false, 0},
		{formatTable, 0, true, 0}, // an explicit --limit always wins
		{formatTable, 10, true, 10},
		{formatCSV, 10, true, 10},
	}
	for _, tt := range tests {
		if got := effectiveLimit(tt.f, tt.limit, tt.limitSet); got != tt.want {
			t.Errorf("effectiveLimit(%s, %d, set=%v) = %d, want %d", tt.f, tt.limit, tt.limitSet, got, tt.want)
		}
	}
}

func TestParseIPArg(t *testing.T) {
	for in, want := range map[string]string{
		"":                  "",
		"unknown":           "unknown",
		" 192.0.2.10 ":      "192.0.2.10",
		"2001:DB8:0:0::1":   "2001:db8::1",
		"::ffff:192.0.2.10": "::ffff:192.0.2.10",
	} {
		if got, err := parseIPArg(in); err != nil || got != want {
			t.Errorf("parseIPArg(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"10.0.0.0/8", "192.0.2", "fe80::1%eth0", "localhost"} {
		if got, err := parseIPArg(in); err == nil {
			t.Errorf("parseIPArg(%q) = %q, want an error", in, got)
		}
	}
	if _, err := parseIPArg("10.0.0.0/8"); err == nil || !strings.Contains(err.Error(), "ranges") {
		t.Errorf("a CIDR should explain that ranges aren't supported, got %v", err)
	}
}
