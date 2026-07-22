package docker

import "testing"

func TestParsePercentAndMem(t *testing.T) {
	if got := parsePercent("12.5%"); got != 12.5 {
		t.Fatalf("parsePercent = %v", got)
	}
	used, limit := parseMemUsage("12.3MiB / 2GiB")
	if used < 12 || used > 13 {
		t.Fatalf("used Mb = %v", used)
	}
	if limit < 2047 || limit > 2049 {
		t.Fatalf("limit Mb = %v", limit)
	}
}

func TestFormatUptime(t *testing.T) {
	if FormatUptime(45) != "45s" {
		t.Fatal(FormatUptime(45))
	}
	if FormatUptime(125) != "2m" {
		t.Fatal(FormatUptime(125))
	}
}
