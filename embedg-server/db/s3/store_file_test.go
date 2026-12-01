package s3

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"github.com/minio/minio-go/v7"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		unavailable bool
	}{
		{"503", minio.ErrorResponse{StatusCode: 503, Message: "Service is unable to handle request."}, true},
		{"slow down", minio.ErrorResponse{StatusCode: 503, Code: "SlowDown"}, true},
		{"500", minio.ErrorResponse{StatusCode: 500}, true},
		{"network", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, true},
		{"timeout", fmt.Errorf("get: %w", context.DeadlineExceeded), true},
		{"access denied", minio.ErrorResponse{StatusCode: 403, Code: "AccessDenied"}, false},
		{"other", errors.New("decrypt failed"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(classify(tt.err), store.ErrUnavailable); got != tt.unavailable {
				t.Errorf("unavailable = %v, want %v", got, tt.unavailable)
			}
		})
	}
}
