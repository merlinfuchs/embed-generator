package images

import "testing"

func TestDetectImageType(t *testing.T) {
	tests := []struct {
		name      string
		body      []byte
		wantType  string
		wantExt   string
		wantAllow bool
	}{
		{"png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), "image/png", ".png", true},
		{"jpeg", []byte("\xff\xd8\xff\xe0\x00\x10JFIF"), "image/jpeg", ".jpg", true},
		{"gif", []byte("GIF89a\x01\x00\x01\x00"), "image/gif", ".gif", true},
		{"webp", []byte("RIFF\x24\x00\x00\x00WEBPVP8 "), "image/webp", ".webp", true},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "", "", false},
		{"html", []byte("<!DOCTYPE html><html><script>alert(1)</script></html>"), "", "", false},
		{"bmp", []byte("BM\x00\x00\x00\x00\x00\x00\x00\x00"), "", "", false},
		{"empty", []byte{}, "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contentType, ext, ok := detectImageType(tt.body)
			if ok != tt.wantAllow {
				t.Fatalf("ok = %v, want %v (detected %q)", ok, tt.wantAllow, contentType)
			}
			if ok && (contentType != tt.wantType || ext != tt.wantExt) {
				t.Fatalf("got (%q, %q), want (%q, %q)", contentType, ext, tt.wantType, tt.wantExt)
			}
		})
	}
}
