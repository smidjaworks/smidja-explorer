package models

import "testing"

// The licences the manager writes are held by its own test.
func TestTheEmbeddedImagesAreTheOnesNamed(t *testing.T) {
	t.Parallel()
	sums, err := knownImageSums()
	if err != nil || len(sums) != 5 {
		t.Fatal(len(sums), err)
	}
	for name, s := range sums {
		if s[0] != s[1] {
			t.Errorf("%s: %s, expected.json says %s", name, s[1], s[0])
		}
	}
	if name, want, got, err := knownFaceSum(); err != nil || want != got {
		t.Errorf("%s: %s, its expected.json says %s (%v)", name, got, want, err)
	}
}
