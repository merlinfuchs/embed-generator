package store

import (
	"context"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// FileStore holds uploaded files. A file's name is a hash of its content, so a name always refers
// to the same content.
type FileStore interface {
	UploadFile(ctx context.Context, file model.File) error
	UploadFileIfNotExists(ctx context.Context, file model.File) error
	DownloadFile(ctx context.Context, fileName string) (*model.File, error)
}
