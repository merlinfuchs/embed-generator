package wire

import (
	"strings"
	"testing"

	"gopkg.in/guregu/null.v4"
)

func TestEmbedLinkURLMustBeWebURL(t *testing.T) {
	for _, u := range []string{"https://example.com", "http://example.com/path?q=1"} {
		if err := (EmbedLinkCreateRequestWire{Url: u}).Validate(); err != nil {
			t.Errorf("want %q to be valid, got %v", u, err)
		}
	}
	for _, u := range []string{"google.com", "d", "//example.com", "javascript:alert(1)", "https://", "[x](https://discord.gg/abc)"} {
		if err := (EmbedLinkCreateRequestWire{Url: u}).Validate(); err == nil {
			t.Errorf("want %q to be rejected", u)
		}
	}
}

func TestEmbedLinkFieldsAreCapped(t *testing.T) {
	full := EmbedLinkCreateRequestWire{
		Url:            "https://example.com/" + strings.Repeat("a", embedLinkMaxURL-20),
		ThemeColor:     null.StringFrom("#5865f2"),
		OgTitle:        null.StringFrom(strings.Repeat("t", embedLinkMaxText)),
		OgDescription:  null.StringFrom(strings.Repeat("d", embedLinkMaxDesc)),
		OeAuthorName:   null.StringFrom(strings.Repeat("ä", embedLinkMaxText)),
		TwCard:         null.StringFrom("summary_large_image"),
		OeProviderName: null.String{},
	}
	if err := full.Validate(); err != nil {
		t.Fatalf("want fields at their limit to be valid, got %v", err)
	}

	for name, req := range map[string]EmbedLinkCreateRequestWire{
		"url":         {Url: "https://example.com/" + strings.Repeat("a", embedLinkMaxURL)},
		"title":       {Url: "https://example.com", OgTitle: null.StringFrom(strings.Repeat("t", embedLinkMaxText+1))},
		"description": {Url: "https://example.com", OgDescription: null.StringFrom(strings.Repeat("d", embedLinkMaxDesc+1))},
		"image":       {Url: "https://example.com", OgImage: null.StringFrom("https://example.com/" + strings.Repeat("a", embedLinkMaxURL))},
		"theme color": {Url: "https://example.com", ThemeColor: null.StringFrom(strings.Repeat("f", embedLinkMaxShort+1))},
	} {
		if err := req.Validate(); err == nil {
			t.Errorf("want an oversized %s to be rejected", name)
		}
	}
}
