package gateway

import "testing"

func TestExtractURL(t *testing.T) {
	line := `|  https://happy-lion-abc.trycloudflare.com                                                       |`
	got := ExtractURL(line)
	want := "https://happy-lion-abc.trycloudflare.com"
	if got != want {
		t.Fatalf("ExtractURL = %q, want %q", got, want)
	}
	if ExtractURL("no url here") != "" {
		t.Fatal("expected empty for non-matching line")
	}
}
