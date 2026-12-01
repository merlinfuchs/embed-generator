package images

import "net/http"

// allowedImageTypes maps the MIME types we accept for uploads to the file
// extension used for the stored object.
var allowedImageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// detectImageType sniffs the content type from the file's bytes and returns it
// together with its file extension. ok is false if the data is not one of the
// allowed image types (e.g. SVG, which can carry scripts).
func detectImageType(body []byte) (contentType string, extension string, ok bool) {
	// DetectContentType only looks at the first 512 bytes.
	contentType = http.DetectContentType(body)
	extension, ok = allowedImageTypes[contentType]
	return contentType, extension, ok
}
