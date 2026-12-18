package contracts

import "testing"

func TestPartName(t *testing.T) {
	t.Parallel()
	for _, tc := range [][4]string{
		{"film.mp4", "trip.mp4", "film.srt", "trip.srt"},
		{"film.mp4", "trip.mp4", "Film.en.srt", "trip.en.srt"},
		{"film.mp4", "film (2).mp4", "film.mp4.xmp", "film (2).mp4.xmp"},
		{"film.mp4", "trip.mkv", "film.mp4.xmp", "trip.mkv.xmp"},
		{"sea.jpg", "wave.jpg", "sea.jpg.json", "wave.jpg.json"},
		{"film.mp4", "trip.mp4", "filming.srt", "filming.srt"},
		{"poster.png", "final.png", "notes.txt", "notes.txt"},
		{"film", "trip", "film.srt", "trip.srt"},
		{".mp4", "trip.mp4", "a.srt", "a.srt"},
	} {
		if got := PartName(tc[0], tc[1], tc[2]); got != tc[3] {
			t.Errorf("PartName(%q, %q, %q) = %q, want %q", tc[0], tc[1], tc[2], got, tc[3])
		}
	}
}
