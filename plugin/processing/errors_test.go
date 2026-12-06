package server_test

import (
	"errors"
	"fmt"
	"testing"

	ginosdkdefinition "github.com/gino-works/gino-sdk/definition"
	ginosdkpluginprocessing "github.com/gino-works/gino-sdk/plugin/processing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestStatusFor pins the codes gino acts on: UNAVAILABLE is retried (redelivered), INVALID_ARGUMENT
// and INTERNAL are failed. A sink that is down must never read as a bad document.
func TestStatusFor(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want codes.Code
	}{
		"sink unavailable": {
			err:  ginosdkdefinition.ErrSinkUnavailable,
			want: codes.Unavailable,
		},
		"sink unavailable, wrapped": {
			err: fmt.Errorf(
				"loading probe/v1: %w",
				fmt.Errorf("%w: dial tcp: connection refused", ginosdkdefinition.ErrSinkUnavailable),
			),
			want: codes.Unavailable,
		},
		"unknown model": {
			err:  fmt.Errorf("x: %w", ginosdkdefinition.ErrUnknownModel),
			want: codes.InvalidArgument,
		},
		"anything else": {
			err:  errors.New("bad document"),
			want: codes.Internal,
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := status.Code(ginosdkpluginprocessing.StatusFor(tc.err))
			if got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
