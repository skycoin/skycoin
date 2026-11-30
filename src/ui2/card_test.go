package ui2

import "testing"

func TestCardURL(t *testing.T) {
	got := CardURL("https://explorer.skycoin.com", "/app/blocks/1", "../../", "static/og-skycoin.png?v=1")
	if want := "https://explorer.skycoin.com/static/og-skycoin.png?v=1"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if CardURL("", "/", "./", "x.png") != "" {
		t.Fatal("empty origin must give no card")
	}
}
