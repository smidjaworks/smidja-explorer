package shell

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/contracts"
)

// A picture from a browser let go where no place takes it is answered by no
// drop of the page. The next drag, of files from Explorer, forgets it, so
// their drop does not save it in their place.
func TestAPictureNoPlaceTookIsForgottenByTheNextDrag(t *testing.T) {
	t.Parallel()
	sh := &shell{}
	var told []api.FileDrag
	tell := func(s api.FileDrag) { told = append(told, s) }
	sh.webDropped(tell, contracts.WebPicture{Name: "cat.png", Data: []byte("png")}, contracts.DragPoint{})
	if sh.webDrop.Load() == nil || len(told) != 1 {
		t.Fatalf("the picture let go is not kept for the page's answer; told %+v", told)
	}
	sh.filesEntered(tell, []string{"/refs/a.png"}, contracts.DragPoint{})
	if sh.webDrop.Load() != nil {
		t.Error("the picture is still kept once files are dragged in")
	}
	if len(told) != 2 || told[1].Phase != api.DragEnter || told[1].Web {
		t.Errorf("the page was told %+v", told)
	}
}

// A drop is the browser's picture only under the name the page was given.
func TestADropIsTheBrowsersPictureByItsName(t *testing.T) {
	t.Parallel()
	named := &app.WebPicture{Name: "cat.png"}
	for _, tc := range []struct {
		web   *app.WebPicture
		files []string
		want  bool
	}{
		{named, []string{"cat.png"}, true},
		{&app.WebPicture{}, []string{"picture"}, true}, // the browser gave no name
		{named, []string{"/refs/cat.png"}, false},
		{named, []string{"cat.png", "/refs/a.png"}, false},
		{nil, []string{"cat.png"}, false},
	} {
		if got := isWebDrop(tc.web, tc.files); got != tc.want {
			t.Errorf("%+v dropped as %q: %v, want %v", tc.web, tc.files, got, tc.want)
		}
	}
}

func TestADropOnATagIsReadFromItsAttributes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		attrs  map[string]string
		tag    int64
		medium bool
		ok     bool
	}{
		{map[string]string{"data-drop-tag": "12"}, 12, false, true},
		{map[string]string{"data-drop-tag": "7", "data-drop-medium": "1"}, 7, true, true},
		{map[string]string{"data-drop-dir": "3"}, 0, false, false},
		{map[string]string{"data-drop-tag": ""}, 0, false, false},
		{map[string]string{"data-drop-tag": "0"}, 0, false, false},
	}
	for _, c := range cases {
		tag, medium, ok := droppedOnTag(c.attrs)
		if tag != c.tag || medium != c.medium || ok != c.ok {
			t.Errorf("%v: %d %v %v, want %d %v %v", c.attrs, tag, medium, ok, c.tag, c.medium, c.ok)
		}
	}
}
