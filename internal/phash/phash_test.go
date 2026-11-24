package phash

import (
	"math/bits"
	"testing"
)

func image(at func(x, y int) byte) (g [Side * Side]byte) {
	for y := range Side {
		for x := range Side {
			g[y*Side+x] = at(x, y)
		}
	}
	return g
}

func noise() (g [Side * Side]byte) {
	v := uint32(7)
	for i := range g {
		v = (v*1103515245 + 12345) % (1 << 31)
		g[i] = byte(v >> 16)
	}
	return g
}

// The expected values come from a separate implementation that follows the
// definition word for word (a direct double sum, no separation).
func TestHashMatchesTheDefinition(t *testing.T) {
	cases := map[string]struct {
		grey [Side * Side]byte
		want uint64
	}{
		"noise":    {noise(), 0x2b6d5c160554b736},
		"gradient": {image(func(x, y int) byte { return byte((x*8 + y*2) % 256) }), 0x152daa2aaa2eaa3e},
		"circle": {image(func(x, y int) byte {
			if (x-12)*(x-12)+(y-18)*(y-18) < 80 {
				return 255
			}
			return 30
		}), 0x493636c1d0cfc536},
	}
	for name, tc := range cases {
		if got := Hash(tc.grey); got != tc.want {
			t.Errorf("%s: %016x, want %016x", name, got, tc.want)
		}
	}
}

func TestAPlainImageHashesToZero(t *testing.T) {
	if got := Hash(image(func(int, int) byte { return 128 })); got != 0 {
		t.Errorf("plain grey: %016x", got)
	}
}

func TestABrighterCopyIsNear(t *testing.T) {
	g := image(func(x, y int) byte { return byte((x*8 + y*2) % 256) })
	b := image(func(x, y int) byte { return byte(min(255, (x*8+y*2)%256+20)) })
	if d := bits.OnesCount64(Hash(g) ^ Hash(b)); d > 4 {
		t.Errorf("a brighter copy differs in %d bits", d)
	}
}
