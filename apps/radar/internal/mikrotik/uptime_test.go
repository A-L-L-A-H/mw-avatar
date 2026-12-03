package mikrotik

import "testing"

func TestParseUptime(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"", 0},
		{"5s", 5},
		{"4m5s", 245},
		{"3h4m5s", 3*3600 + 245},
		{"1w2d3h4m5s", 7*24*3600 + 2*24*3600 + 3*3600 + 4*60 + 5},
		{"2d", 2 * 24 * 3600},
		{"1w2d03:04:05", 9*24*3600 + 3*3600 + 4*60 + 5},
		{"03:04:05", 3*3600 + 4*60 + 5},
		{"12:34", 12*60 + 34},
		{"garbage", 0},
	}
	for _, tc := range cases {
		if got := ParseUptime(tc.in); got != tc.want {
			t.Errorf("ParseUptime(%q) = %d; want %d", tc.in, got, tc.want)
		}
	}
}

// RouterOS reports multi-unit uptimes routinely; returning zero for them previously made every
// session look freshly started, which defeated reboot detection in the counter tracker.
func TestParseUptimeMultiUnitIsNotZero(t *testing.T) {
	if got := ParseUptime("1w2d3h4m5s"); got == 0 {
		t.Fatalf("multi-unit uptime parsed as zero")
	}
}
