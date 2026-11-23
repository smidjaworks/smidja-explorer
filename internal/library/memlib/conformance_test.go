package memlib

import (
	"testing"

	"reflib/internal/library/libtest"
)

func TestConformance(t *testing.T) {
	libtest.Run(t, func(*testing.T) libtest.Store { return New() })
}
