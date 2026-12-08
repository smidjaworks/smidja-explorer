package shell

import "testing"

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
