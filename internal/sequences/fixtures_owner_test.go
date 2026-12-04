package sequences

import (
	"fmt"
	"math/bits"
	"time"

	c "reflib/internal/contracts"
)

// The fixtures of the owner's names (rules version 3): "sequences tend to
// have either same name maybe with (1), or numbers which increase". Most
// have no image vectors, as when no image model is installed.

// hash is a random perceptual hash, about half its bits set.
func (m *fixMaker) hash() uint64 { return m.r.Uint64() | 1 }

// flip is the hash with n of its bits turned.
func (m *fixMaker) flip(h uint64, n int) uint64 {
	var mask uint64
	for bits.OnesCount64(mask) < n {
		mask |= uint64(1) << m.r.IntN(64)
	}
	return h ^ mask
}

// palette is a random palette of four colours.
func (m *fixMaker) palette() c.Palette {
	p := c.Palette{Version: 1}
	for _, share := range []int{400, 300, 200, 100} {
		p.Swatches = append(p.Swatches, c.Swatch{Lab: c.Lab{L: 200 + m.r.IntN(700), A: m.r.IntN(400) - 200, B: m.r.IntN(400) - 200}, Share: share})
	}
	return p
}

// shade is the palette with each colour moved by up to d on each axis.
func (m *fixMaker) shade(p c.Palette, d int) c.Palette {
	out := c.Palette{Version: p.Version}
	for _, s := range p.Swatches {
		s.L += m.r.IntN(2*d+1) - d
		s.A += m.r.IntN(2*d+1) - d
		s.B += m.r.IntN(2*d+1) - d
		out.Swatches = append(out.Swatches, s)
	}
	return out
}

// plain is a picture of the fixtures with no vector, a size in bytes and
// a hash.
func (m *fixMaker) plain(name string, at time.Time, w, h int, hash uint64) Picture {
	p := m.pic(name, at, 0, w, h, nil)
	p.Bytes, p.PHash = int64(300_000+m.r.IntN(3_000_000)), hash
	return p
}

// ownersFolder is a folder of the fixtures with its truth.
type ownersFolder struct {
	fixFolder
	m *fixMaker
}

// add adds the pictures as one true sequence (truth) or as none.
func (f *ownersFolder) add(truth bool, pics ...Picture) {
	var ids []c.FileID
	for _, p := range pics {
		f.pics = append(f.pics, p)
		ids = append(ids, p.ID)
	}
	if truth {
		f.truth = append(f.truth, ids)
	}
}

// namedSteps are pictures named name(i) for i in from..to, one canvas,
// saved minutes apart; each its own picture, its hash a step from the one
// before.
func (f *ownersFolder) namedSteps(name func(i int) string, from, to int, w, h int, at time.Time) []Picture {
	var out []Picture
	hash := f.m.hash()
	for i := from; i <= to; i++ {
		hash = f.m.flip(hash, 10)
		out = append(out, f.m.plain(name(i), at.Add(time.Duration(i)*17*time.Minute), w, h, hash))
	}
	return out
}

// theOwnersSteps: the steps of drawings as the owner's library names them,
// in one folder with no image vectors.
func theOwnersSteps(m *fixMaker) fixFolder {
	f := &ownersFolder{fixFolder: fixFolder{name: "the owner's names: (n) and numbers"}, m: m}
	at := fixT0.Add(48 * time.Hour)
	f.add(true, f.namedSteps(func(i int) string {
		if i == 0 {
			return "drawing.png"
		}
		return fmt.Sprintf("drawing (%d).png", i)
	}, 0, 2, 1500, 2000, at)...)
	f.add(true, f.namedSteps(func(i int) string { return fmt.Sprintf("knight %02d.png", i) }, 1, 5, 2480, 3508, at.Add(time.Hour))...)
	f.add(true, f.namedSteps(func(i int) string { return fmt.Sprintf("fox_%d.png", i) }, 1, 4, 3000, 2000, at.Add(9*time.Hour))...)
	f.add(true, f.namedSteps(func(i int) string { return fmt.Sprintf("study_%d.png", i) }, 3, 5, 2000, 2000, at.Add(30*time.Hour))...)
	return f.fixFolder
}

// theOwnersOtherKnight: knight_1 to knight_4 in a folder of their own.
func theOwnersOtherKnight(m *fixMaker) fixFolder {
	f := &ownersFolder{fixFolder: fixFolder{name: "knight_1 to knight_4"}, m: m}
	f.add(true, f.namedSteps(func(i int) string { return fmt.Sprintf("knight_%d.png", i) }, 1, 4, 1600, 1200, fixT0)...)
	return f.fixFolder
}

// clueSteps: steps whose names alone are not sure, the canvas exported
// at another size, that the layout or the palette makes sure of.
func clueSteps(m *fixMaker) fixFolder {
	f := &ownersFolder{fixFolder: fixFolder{name: "steps the layout or the palette make sure of"}, m: m}
	at := fixT0.Add(72 * time.Hour)
	hash, pal := m.hash(), m.palette()
	a := m.plain("owl 1.png", at, 2000, 2000, hash)
	b := m.plain("owl 2.png", at.Add(3*time.Hour), 1000, 1000, m.flip(hash, 9))
	f.add(true, a, b)
	a = m.plain("cat (1).png", at, 1600, 1200, 0)
	b = m.plain("cat (2).png", at.Add(5*time.Hour), 800, 600, 0)
	a.Palette, b.Palette = pal, m.shade(pal, 15)
	f.add(true, a, b)
	hash, pal = m.hash(), m.palette()
	a = m.plain("bear-1.png", at, 1200, 1600, hash)
	b = m.plain("bear-2.png", at.Add(2*time.Hour), 600, 800, m.flip(hash, 14))
	a.Palette, b.Palette = pal, m.shade(pal, 25)
	f.add(true, a, b)
	return f.fixFolder
}

// theOwnersNonSequences: names a program, a site or a camera gives,
// copies, other canvases and numbers far apart.
func theOwnersNonSequences(m *fixMaker) fixFolder {
	f := &ownersFolder{fixFolder: fixFolder{name: "the owner's names that are no sequence"}, m: m}
	at := fixT0.Add(96 * time.Hour)
	for i := 1; i <= 3; i++ {
		f.add(false, m.plain(fmt.Sprintf("image (%d).png", i), at.Add(time.Duration(i)*time.Minute), 1200, 1600, m.hash()))
		f.add(false, m.plain(fmt.Sprintf("download (%d).jpg", i+2), at.Add(time.Duration(i)*time.Hour), 1000, 1000, m.hash()))
		f.add(false, m.plain(fmt.Sprintf("Untitled-%d.png", i), at.Add(time.Duration(i)*time.Hour), 1000, 1000, m.hash()))
	}
	for i := range 5 {
		f.add(false, m.plain(fmt.Sprintf("IMG_%04d.JPG", 2041+i), at.Add(time.Duration(i)*time.Second), 4032, 3024, m.hash()))
	}
	same := m.plain("x.png", at, 1200, 1600, m.hash())
	twice := m.plain("x (1).png", at.Add(time.Hour), 1200, 1600, same.PHash)
	twice.MD5 = same.MD5
	f.add(false, same, twice)
	hash := m.hash()
	f.add(false, m.plain("sky.png", at, 1200, 1600, hash), m.plain("sky (1).png", at.Add(time.Hour), 1200, 1600, m.flip(hash, 2)))
	f.add(false, m.plain("name (1).png", at, 1200, 1600, m.hash()), m.plain("name (2).png", at.Add(time.Minute), 1920, 1080, m.hash()))
	f.add(false, m.plain("tree 3.png", at, 1200, 1600, m.hash()), m.plain("tree 200.png", at.Add(time.Minute), 1200, 1600, m.hash()))
	return f.fixFolder
}
