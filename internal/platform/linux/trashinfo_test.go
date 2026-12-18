package linux

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// A Path keeps its slashes and unreserved bytes; everything else is
// percent-encoded, and reads back as it was.
func TestTrashInfoRoundTrip(t *testing.T) {
	when := time.Date(2026, 12, 18, 9, 5, 7, 0, time.Local)
	in := trashInfo{Path: "/home/a/pics/a b%c?d#é\n.jpg", Deleted: when}
	text := string(in.text())
	want := "[Trash Info]\nPath=/home/a/pics/a%20b%25c%3Fd%23%C3%A9%0A.jpg\nDeletionDate=2026-12-18T09:05:07\n"
	if text != want {
		t.Fatalf("text = %q, want %q", text, want)
	}
	out, err := parseInfo([]byte(text), time.Local)
	if err != nil || out.Path != in.Path || !out.Deleted.Equal(when) {
		t.Fatalf("read back %+v, %v", out, err)
	}
}

// Keys outside the [Trash Info] group, CRLF endings and a date with more
// after the seconds are read as other writers make them; a file without a
// Path or date is no .trashinfo.
func TestParseInfoAsOthersWriteIt(t *testing.T) {
	text := "[Other]\r\nPath=/wrong\r\n[Trash Info]\r\nPath=rel/x.jpg\r\nDeletionDate=2026-12-18T09:05:07.123\r\n"
	out, err := parseInfo([]byte(text), time.UTC)
	if err != nil || out.Path != "rel/x.jpg" || out.Deleted.Second() != 7 {
		t.Fatalf("parse = %+v, %v", out, err)
	}
	for _, bad := range []string{
		"", "[Trash Info]\nPath=/x\n", "[Trash Info]\nDeletionDate=2026-12-18T09:05:07\n",
		"[Trash Info]\nPath=%zz\nDeletionDate=2026-12-18T09:05:07\n", "[Trash Info]\nPath=/x\nDeletionDate=yesterday\n",
	} {
		if _, err := parseInfo([]byte(bad), time.UTC); err == nil {
			t.Errorf("%q was read as a .trashinfo", bad)
		}
	}
}

// The first name is the file's own, then a tag goes before the ending, and
// every name leaves room for ".trashinfo" within 255 bytes.
func TestTrashName(t *testing.T) {
	cases := map[[2]string]string{
		{"a.jpg", ""}:     "a.jpg",
		{"a.jpg", "2"}:    "a.2.jpg",
		{".bashrc", ""}:   ".bashrc",
		{".bashrc", "3"}:  ".bashrc.3",
		{"noext", "2"}:    "noext.2",
		{"a.tar.gz", "2"}: "a.tar.2.gz",
	}
	for in, want := range cases {
		if got := trashName(in[0], in[1]); got != want {
			t.Errorf("trashName(%q, %q) = %q, want %q", in[0], in[1], got, want)
		}
	}
	long := strings.Repeat("é", 127) + ".jpg" // 258 bytes
	for _, tag := range []string{"", "12", "deadbeef"} {
		got := trashName(long, tag)
		if len(got)+len(infoExt) > 255 || !utf8.ValidString(got) || !strings.HasSuffix(got, tag+".jpg") {
			t.Errorf("trashName(long, %q) = %d bytes %q", tag, len(got), got)
		}
	}
}
