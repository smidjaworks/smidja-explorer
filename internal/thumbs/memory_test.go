package thumbs

import (
	"context"
	"testing"

	"reflib/internal/contracts"
)

func TestMemory(t *testing.T) {
	ctx := context.Background()
	s := NewMemory()
	if err := s.Put(ctx, 1, contracts.ThumbNormal, "v1", []byte("n")); err != nil {
		t.Fatal(err)
	}
	_ = s.Put(ctx, 1, contracts.ThumbLarge, "v1", []byte("l"))

	if b, ok, _ := s.Get(ctx, 1, contracts.ThumbLarge, "v1"); !ok || string(b) != "l" {
		t.Errorf("large: %q %v", b, ok)
	}
	if _, ok, _ := s.Get(ctx, 1, contracts.ThumbNormal, "v2"); ok {
		t.Errorf("a thumbnail of another version was returned")
	}
	_ = s.Delete(ctx, []contracts.FileID{1})
	if _, ok, _ := s.Get(ctx, 1, contracts.ThumbNormal, "v1"); ok {
		t.Errorf("a deleted thumbnail was returned")
	}
}
