package base

import (
	"testing"

	"reflib/internal/formats"
)

// Every format approved for a search with a picture from outside the
// library is one the worker reads as it is: no stand-in, no extension.
func TestSearchedFormatsAreReadByTheWorker(t *testing.T) {
	reg := formats.App()
	for _, ext := range Searched {
		name := "x." + ext
		_, adapted := reg.Adapter(name)
		if !reg.Draws(name) || adapted || reg.Owner(name) != "" || reg.Framed(name) {
			t.Errorf("%s is approved but the worker does not read it as it is", ext)
		}
	}
	if ImagePattern != "*.jpg;*.jpeg;*.jpe;*.jfif;*.png;*.gif;*.webp;*.avif;*.tif;*.tiff" {
		t.Errorf("the dialog's filter: %s", ImagePattern)
	}
}
