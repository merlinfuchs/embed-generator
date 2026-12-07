package s3

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"github.com/minio/minio-go/v7"
)

func TestRetryUnavailable(t *testing.T) {
	errUnavailable := minio.ErrorResponse{StatusCode: 503, Message: "Service is unable to handle request."}
	errDenied := minio.ErrorResponse{StatusCode: 403, Code: "AccessDenied"}
	delays := []time.Duration{time.Millisecond, time.Millisecond}

	tests := []struct {
		name      string
		errs      []error
		wantCalls int
		wantErr   error
	}{
		{"succeeds", []error{nil}, 1, nil},
		{"succeeds after 503s", []error{errUnavailable, errUnavailable, nil}, 3, nil},
		{"gives up after delays", []error{errUnavailable, errUnavailable, errUnavailable, nil}, 3, store.ErrUnavailable},
		{"no retry on other errors", []error{errDenied, nil}, 1, errDenied},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := retryUnavailable(context.Background(), delays, func() error {
				calls++
				return tt.errs[calls-1]
			})
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}
			if tt.wantErr == nil && err != nil {
				t.Errorf("err = %v, want nil", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRetryUnavailableStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0
	err := retryUnavailable(ctx, []time.Duration{time.Hour}, func() error {
		calls++
		return minio.ErrorResponse{StatusCode: 503}
	})
	if calls != 1 || err == nil {
		t.Errorf("calls = %d, err = %v, want 1 call and an error", calls, err)
	}
}
