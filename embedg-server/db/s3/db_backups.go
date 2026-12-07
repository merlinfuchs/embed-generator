package s3

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/minio/minio-go/v7"
)

const dbBackupBucket = "embedg-db-backups"

// minio-go retries each request for about 10 seconds. Hetzner's object storage has had 503s
// that come and go for hours, so a failed backup upload is started over after these waits.
var dbBackupRetryDelays = []time.Duration{
	time.Minute,
	2 * time.Minute,
	4 * time.Minute,
	8 * time.Minute,
}

func (c *Client) StoreDBBackup(
	ctx context.Context,
	database string,
	key string,
	size int64,
	reader io.ReadSeeker,
) error {
	objectName := fmt.Sprintf("%s/%s.tar.gz", database, key)

	err := retryUnavailable(ctx, dbBackupRetryDelays, func() error {
		if _, err := reader.Seek(0, io.SeekStart); err != nil {
			return err
		}

		_, err := c.client.PutObject(ctx, dbBackupBucket, objectName, reader, size, minio.PutObjectOptions{
			ContentType:          "application/tar+gzip",
			ServerSideEncryption: c.encryption,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to store db backup: %w", err)
	}

	return nil
}

// retryUnavailable calls fn until it succeeds, fails with an error that retrying won't fix,
// or has failed once more than there are delays.
func retryUnavailable(ctx context.Context, delays []time.Duration, fn func() error) error {
	for attempt := 0; ; attempt++ {
		err := fn()
		if err == nil || !unavailable(err) || attempt >= len(delays) {
			return classify(err)
		}

		slog.Warn(
			"Object storage is unavailable, retrying",
			"attempt", attempt+1,
			"retry_in", delays[attempt],
			"error", err,
		)

		select {
		case <-ctx.Done():
			return err
		case <-time.After(delays[attempt]):
		}
	}
}
