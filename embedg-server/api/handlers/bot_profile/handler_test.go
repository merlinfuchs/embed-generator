package bot_profile

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"gopkg.in/guregu/null.v4"
)

var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")

func dataURL(mime string, data []byte) null.String {
	return null.StringFrom("data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data))
}

func TestParseImage(t *testing.T) {
	keep, err := parseImage(null.String{})
	if err != nil || keep.OK {
		t.Error("null doesn't keep the image")
	}

	remove, err := parseImage(null.StringFrom(""))
	if err != nil || !remove.OK || remove.Value != nil {
		t.Error("an empty string doesn't remove the image")
	}

	// The type comes from the data, not from what the browser claimed.
	set, err := parseImage(dataURL("image/jpeg", pngHeader))
	if err != nil || !set.OK || set.Value == nil || set.Value.Type != discord.IconTypePNG {
		t.Errorf("a PNG wasn't read as one: %v", err)
	}

	for name, value := range map[string]null.String{
		"not a data URL": null.StringFrom("https://example.com/a.png"),
		"not base64":     null.StringFrom("data:image/png,abc"),
		"bad base64":     null.StringFrom("data:image/png;base64,***"),
		"not an image":   dataURL("image/png", []byte("hello there, this is text")),
		"too big":        dataURL("image/png", append(pngHeader, make([]byte, maxImageSize)...)),
	} {
		if _, err := parseImage(value); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestUpdateRequestLimits(t *testing.T) {
	ok := wire.BotProfileUpdateRequestWire{Nick: strings.Repeat("ä", 32), Bio: strings.Repeat("b", 190)}
	if err := ok.Validate(); err != nil {
		t.Errorf("a name and bio at the limit were refused: %v", err)
	}

	if err := (wire.BotProfileUpdateRequestWire{Nick: strings.Repeat("a", 33)}).Validate(); err == nil {
		t.Error("a name over 32 characters was accepted")
	}
	if err := (wire.BotProfileUpdateRequestWire{Bio: strings.Repeat("b", 191)}).Validate(); err == nil {
		t.Error("a bio over 190 characters was accepted")
	}
}
