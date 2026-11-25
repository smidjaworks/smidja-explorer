package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"path"
	"time"
)

// Kind is how a file is written.
type Kind int

const (
	KindJPEG   Kind = iota
	KindPNG         // posterised, as an illustration is, so it stays small
	KindBroken      // a JPEG header and noise: no decoder reads it
)

// File is one planned file: where it goes, what it is, and the seed of its
// pixels.
type File struct {
	Path          string // relative, with forward slashes
	Kind          Kind
	Width, Height int
	Modified      time.Time
	seed          [2]uint64
}

var topics = []string{
	"anatomy", "architecture", "animals", "costume", "environments", "faces", "hands",
	"landscapes", "lighting", "props", "vehicles", "textures", "poses", "plants",
}

var subNames = []string{"studies", "set", "photos", "refs", "sheet", "batch", "collection"}

// Plan lays out n files over the folders, the same way for the same n and
// seed. A few folders hold most of the files, as in a real library.
func Plan(n int, seed uint64) []File {
	r := rand.New(rand.NewPCG(seed, 0x5eed))
	dirs := folders(min(max(n/400, 8), 400), r)
	counts := shares(n, len(dirs), r)
	files := make([]File, 0, n)
	for d, dir := range dirs {
		for i := range counts[d] {
			files = append(files, planFile(dir, i, len(files), seed))
		}
	}
	return files
}

// folders names count folders: a topic, a subfolder, and for some a level
// more.
func folders(count int, r *rand.Rand) []string {
	out := make([]string, count)
	for i := range out {
		topic := topics[i%len(topics)]
		sub := fmt.Sprintf("%s %03d", subNames[r.IntN(len(subNames))], i/len(topics))
		out[i] = path.Join(topic, sub)
		if r.IntN(4) == 0 {
			out[i] = path.Join(out[i], fmt.Sprintf("part %d", r.IntN(9)+1))
		}
	}
	return out
}

// shares splits n files over count folders by a falling power law, in an
// order shuffled by r, so the big folders are not all first.
func shares(n, count int, r *rand.Rand) []int {
	weights := make([]float64, count)
	sum := 0.0
	for i := range weights {
		weights[i] = 1 / math.Pow(float64(i+1), 0.8)
		sum += weights[i]
	}
	r.Shuffle(count, func(i, j int) { weights[i], weights[j] = weights[j], weights[i] })
	counts := make([]int, count)
	given := 0
	for i, w := range weights {
		counts[i] = int(float64(n) * w / sum)
		given += counts[i]
	}
	for i := 0; given < n; i = (i + 1) % count {
		counts[i]++
		given++
	}
	return counts
}

// namePatterns are the kinds of names files have; %d is the file's number
// in its folder.
var namePatterns = []string{
	"img_%05d", "IMG_%04d", "ref %d", "Reference – %d (copy)", "スケッチ_%d", "photo-%d-final", "%d",
}

// planFile is the file at number i of dir, and number index of the library.
func planFile(dir string, i, index int, seed uint64) File {
	r := rand.New(rand.NewPCG(seed, uint64(index)+1))
	f := File{seed: [2]uint64{seed, uint64(index) + 1}}
	ext := ".jpg"
	switch u := r.IntN(1000); {
	case u == 0:
		f.Kind = KindBroken
	case u < 120:
		f.Kind, ext = KindPNG, ".png"
	case u < 160:
		ext = ".jpeg"
	}
	long := 256 + int(1344*math.Pow(r.Float64(), 2))
	if f.Kind == KindPNG {
		long = min(long, 900)
	}
	aspect := 0.5 + 1.5*r.Float64()
	f.Width, f.Height = long, max(int(float64(long)/aspect), 64)
	if r.IntN(2) == 0 {
		f.Width, f.Height = f.Height, f.Width
	}
	name := fmt.Sprintf(namePatterns[r.IntN(len(namePatterns))], i)
	f.Path = path.Join(dir, fmt.Sprintf("%s_%d%s", name, index, ext))
	base := time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)
	f.Modified = base.Add(time.Duration(r.Int64N(int64(10 * 365 * 24 * time.Hour)))).Truncate(time.Second)
	return f
}
