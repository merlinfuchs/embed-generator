package send_message

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestDownloadMessageAttachments(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			time.Sleep(200 * time.Millisecond)
			w.Write([]byte("late"))
		case "/gone":
			http.Error(w, "<html>expired</html>", http.StatusNotFound)
		default:
			// The last file answers first, so a result in arrival order would come out reversed.
			if r.URL.Path == "/a" {
				time.Sleep(50 * time.Millisecond)
			}
			w.Write([]byte(strings.TrimPrefix(r.URL.Path, "/")))
		}
	}))
	defer srv.Close()

	png := "image/png"
	text := "text/plain; charset=utf-8"
	attachments := []discord.Attachment{
		{ID: 1, Filename: "a.png", URL: srv.URL + "/a", Size: 1, ContentType: &png},
		{ID: 2, Filename: "gone.png", URL: srv.URL + "/gone", Size: 1, ContentType: &png},
		{ID: 3, Filename: "big.mp4", URL: srv.URL + "/big", Size: maxRestoredFileBytes + 1},
		{ID: 4, Filename: "slow.txt", URL: srv.URL + "/slow", Size: 4},
		{ID: 5, Filename: "b.txt", URL: srv.URL + "/b", Size: 1, ContentType: &text},
		{ID: 6, Filename: "c.bin", URL: srv.URL + "/c", Size: 1},
	}

	client := &http.Client{Timeout: 100 * time.Millisecond}
	files, kept := downloadMessageAttachments(context.Background(), client, attachments)

	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	if got, want := strings.Join(names, ","), "a.png,b.txt,c.bin"; got != want {
		t.Errorf("files = %s, want %s", got, want)
	}
	if got, want := files[0].DataURL, "data:image/png;base64,YQ=="; got != want {
		t.Errorf("a.png = %s, want %s", got, want)
	}
	if got, want := files[1].DataURL, "data:text/plain;charset=utf-8;base64,Yg=="; got != want {
		t.Errorf("b.txt = %s, want %s", got, want)
	}
	// Discord doesn't know the type of every file, which used to drop it from the restore.
	if got, want := files[2].DataURL, "data:application/octet-stream;base64,Yw=="; got != want {
		t.Errorf("c.bin = %s, want %s", got, want)
	}

	var keptIDs []common.ID
	for _, k := range kept {
		keptIDs = append(keptIDs, k.ID)
	}
	if got, want := keptIDs, []common.ID{2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("kept = %v, want %v", got, want)
	}
	if kept[1].Name != "big.mp4" || kept[1].Size != maxRestoredFileBytes+1 {
		t.Errorf("kept[1] = %+v", kept[1])
	}
}

func TestDownloadMessageAttachmentsTotal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("x"))
	}))
	defer srv.Close()

	// Each fits, but the third goes one byte over the total, so it stays on Discord.
	size := maxRestoredTotalBytes / 3
	attachments := []discord.Attachment{
		{ID: 1, Filename: "1", URL: srv.URL, Size: size},
		{ID: 2, Filename: "2", URL: srv.URL, Size: size},
		{ID: 3, Filename: "3", URL: srv.URL, Size: maxRestoredTotalBytes - 2*size + 1},
		{ID: 4, Filename: "4", URL: srv.URL, Size: 0},
	}

	files, kept := downloadMessageAttachments(context.Background(), http.DefaultClient, attachments)
	if len(files) != 3 || len(kept) != 1 || kept[0].ID != 3 {
		t.Fatalf("files = %d, kept = %+v, want 3 files and file 3 kept", len(files), kept)
	}
}

func TestDownloadMessageAttachmentsNone(t *testing.T) {
	files, kept := downloadMessageAttachments(context.Background(), http.DefaultClient, nil)
	// Empty lists, not null, for the editor.
	raw, _ := json.Marshal(map[string]any{"files": files, "kept": kept})
	if got, want := string(raw), `{"files":[],"kept":[]}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEditAttachments(t *testing.T) {
	tests := []struct {
		name  string
		keep  []common.ID
		files int
		want  string
	}{
		// An empty list is sent, which removes the files the message has.
		{"none", nil, 0, `[]`},
		{"uploaded", nil, 2, `[{"id":0},{"id":1}]`},
		{"kept and uploaded", []common.ID{123}, 1, `[{"id":"123"},{"id":0}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := make([]*discord.File, tt.files)
			for i := range files {
				files[i] = discord.NewFile("f", "", strings.NewReader("x"))
			}

			update := discord.WebhookMessageUpdate{Attachments: editAttachments(tt.keep, files)}
			raw, err := json.Marshal(update)
			if err != nil {
				t.Fatal(err)
			}
			var body struct {
				Attachments json.RawMessage `json:"attachments"`
			}
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}
			if got := string(body.Attachments); got != tt.want {
				t.Errorf("attachments = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestCheckAttachmentCount(t *testing.T) {
	files := func(n int) []*wire.MessageAttachmentWire { return make([]*wire.MessageAttachmentWire, n) }
	keep := func(n int) []common.ID { return make([]common.ID, n) }

	tests := []struct {
		name    string
		files   int
		keep    int
		editing bool
		ok      bool
	}{
		{"at the limit", 10, 0, false, true},
		{"over the limit", 11, 0, false, false},
		{"kept files count on an edit", 4, 6, true, true},
		{"kept files over the limit on an edit", 5, 6, true, false},
		// A new message doesn't keep any files.
		{"kept files ignored on a new message", 5, 6, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkAttachmentCount(files(tt.files), keep(tt.keep), tt.editing)
			if (err == nil) != tt.ok {
				t.Errorf("err = %v, want ok %v", err, tt.ok)
			}
		})
	}
}

func TestLinkDownloadedAttachments(t *testing.T) {
	cdn := func(id string, name string) string {
		return "https://cdn.discordapp.com/attachments/100/" + id + "/" + name + "?ex=1&is=2&hm=3"
	}
	attachments := []discord.Attachment{
		{ID: 1, Filename: "a.png"},
		{ID: 2, Filename: "big.mp4"},
		{ID: 3, Filename: "same.png"},
		{ID: 4, Filename: "same.png"},
		{ID: 5, Filename: "c.png"},
	}
	kept := []*wire.MessageKeptAttachmentWire{{ID: 2, Name: "big.mp4"}}

	data := &actions.MessageWithActions{
		Embeds: []actions.Embed{{Embed: discord.Embed{
			Image:     &discord.EmbedResource{URL: cdn("1", "a.png")},
			Thumbnail: &discord.EmbedResource{URL: "https://media.discordapp.net/attachments/100/5/c.png"},
			Author:    &discord.EmbedAuthor{IconURL: cdn("2", "big.mp4")},
			Footer:    &discord.EmbedFooter{IconURL: cdn("3", "same.png")},
		}}},
		Components: []actions.ComponentWithActions{{
			Type: discord.ComponentTypeContainer,
			Components: []actions.ComponentWithActions{
				{
					Type:      discord.ComponentTypeSection,
					Accessory: &actions.ComponentWithActions{Media: &actions.UnfurledMediaItem{URL: cdn("5", "c.png")}},
				},
				{Items: []actions.ComponentMediaGalleryItem{{Media: actions.UnfurledMediaItem{URL: cdn("1", "a.png")}}}},
				{File: &actions.UnfurledMediaItem{URL: "https://example.com/attachments/100/1/a.png"}},
			},
		}},
	}

	linkDownloadedAttachments(data, attachments, kept)

	e := data.Embeds[0].Embed
	inner := data.Components[0].Components
	for _, tt := range []struct {
		name string
		got  string
		want string
	}{
		{"embed image", e.Image.URL, "attachment://a.png"},
		{"embed thumbnail from the media proxy", e.Thumbnail.URL, "attachment://c.png"},
		// Kept files stay on the message, so their URL keeps working.
		{"kept file", e.Author.IconURL, cdn("2", "big.mp4")},
		// Two files have this name, so attachment:// can't point at the right one.
		{"shared name", e.Footer.IconURL, cdn("3", "same.png")},
		{"section thumbnail", inner[0].Accessory.Media.URL, "attachment://c.png"},
		{"media gallery", inner[1].Items[0].Media.URL, "attachment://a.png"},
		{"other host", inner[2].File.URL, "https://example.com/attachments/100/1/a.png"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %s, want %s", tt.name, tt.got, tt.want)
		}
	}
}
