package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"github.com/minio/minio-go/v7"
)

// classify marks errors that mean the object storage is down or overloaded with
// store.ErrUnavailable, so callers can tell them from errors that retrying won't fix.
func classify(err error) error {
	if unavailable(err) {
		return fmt.Errorf("%w: %w", store.ErrUnavailable, err)
	}
	return err
}

// unavailable is a 5xx from the object storage, a timeout, or a connection it refused or dropped.
// A canceled request, a DNS name that doesn't resolve or a bad certificate is a problem on our
// side that retrying won't fix.
func unavailable(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	if minio.ToErrorResponse(err).StatusCode >= 500 {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

const imagesBucketName = "embedg-files"

func (s *Client) UploadFile(ctx context.Context, image model.File) error {
	reader := bytes.NewReader(image.Body)
	_, err := s.client.PutObject(ctx, imagesBucketName, image.FileName, reader, int64(len(image.Body)), minio.PutObjectOptions{
		ContentType:          image.ContentType,
		ServerSideEncryption: s.encryption,
	})
	if err != nil {
		return err
	}

	return err
}

func (s *Client) UploadFileIfNotExists(ctx context.Context, image model.File) error {
	reader := bytes.NewReader(image.Body)

	exists, err := s.client.StatObject(ctx, imagesBucketName, image.FileName, minio.StatObjectOptions{
		ServerSideEncryption: s.encryption,
	})
	if err != nil && err.Error() != "The specified key does not exist." {
		return err
	}

	if exists.Size > 0 {
		return nil
	}

	_, err = s.client.PutObject(ctx, imagesBucketName, image.FileName, reader, int64(len(image.Body)), minio.PutObjectOptions{
		ContentType:          image.ContentType,
		ServerSideEncryption: s.encryption,
	})
	return err
}

func (s *Client) DownloadFile(ctx context.Context, fileName string) (*model.File, error) {
	object, err := s.client.GetObject(ctx, imagesBucketName, fileName, minio.GetObjectOptions{
		ServerSideEncryption: s.encryption,
	})
	if err != nil {
		if strings.Contains(err.Error(), "key does not exist") {
			return nil, nil
		}

		return nil, classify(err)
	}
	// GetObject starts a goroutine that serves reads and only returns when the object is
	// closed. It doesn't watch the context, so without this every download leaks one.
	defer object.Close()

	data, err := io.ReadAll(object)
	if err != nil {
		if strings.Contains(err.Error(), "key does not exist") {
			return nil, nil
		}

		return nil, classify(err)
	}

	info, err := object.Stat()
	if err != nil {
		return nil, classify(err)
	}

	return &model.File{
		FileName:    fileName,
		ContentType: info.ContentType,
		Body:        data,
	}, err
}
