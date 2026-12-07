package models

import (
	"context"
	"embed"
	"os"
	"path/filepath"
	"strconv"

	c "reflib/internal/contracts"
	"reflib/internal/faces"
)

// The known-answer check of the face models (ADR 0065 §2, 0047 §1): a
// photograph in the public domain with one face, and a known image with
// none. A detector passes when it finds the reference's faces where the
// reference has them, and none in the other picture; a recogniser when
// the vector of the reference face is the reference's. The recogniser is
// given the face from the known answers, not from a detector, so its
// check needs no other model.

// sameBox is the shared area, of the joined, from which a face found is
// the reference's.
const sameBox = 0.5

// faceCheck is what a face model's check runs on: the known answers and
// the two pictures, written into the model's check folder.
type faceCheck struct {
	known           knownFaces
	portrait, empty knownImage
}

// writeFaceCheck writes the picture with a face and the one without into
// out.
func writeFaceCheck(out string) (faceCheck, error) {
	known, err := readKnownFaces()
	if err != nil {
		return faceCheck{}, err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return faceCheck{}, err
	}
	fc := faceCheck{known: known}
	for _, f := range []struct {
		fs   embed.FS
		dir  string
		name string
		into *knownImage
	}{{knownFacesFS, knownFacesDir, known.Picture.File, &fc.portrait}, {knownFS, knownDir, known.Empty, &fc.empty}} {
		data, err := f.fs.ReadFile(f.dir + "/" + f.name)
		if err != nil {
			return faceCheck{}, err
		}
		path := filepath.Join(out, f.name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return faceCheck{}, err
		}
		*f.into = knownImage{name: f.name, path: path}
	}
	return fc, nil
}

// checkFaceModel runs a face detector's or recogniser's check.
func checkFaceModel(ctx context.Context, rt Runtime, e CatalogueEntry, runner Entry, checkDir string) (string, error) {
	fc, err := writeFaceCheck(checkDir)
	if err != nil {
		return "", err
	}
	defer func() { _ = rt.UnloadModel(context.WithoutCancel(ctx), e.ID) }()
	if e.Producer() == c.ProducerFaceDetector {
		return checkDetector(ctx, NewWorkerFaceDetector(runner, rt), e.Check, fc)
	}
	return checkRecogniser(ctx, NewWorkerFaceRecogniser(runner, rt), e, fc)
}

// checkDetector compares the faces found in the two pictures with the
// reference's: as many, each over its own, and none where there is none.
func checkDetector(ctx context.Context, d c.FaceDetector, spec CheckSpec, fc faceCheck) (string, error) {
	images := []knownImage{fc.portrait, fc.empty}
	res, err := d.Detect(ctx, imageInputs(images))
	if err != nil {
		return "", err
	}
	for i, r := range res {
		if failed(r.Err) {
			return detailError + images[i].name, nil
		}
	}
	if spec.Kind == CheckSanity {
		return DetailUnreferenced, nil
	}
	want, ok := fc.known.Detectors[spec.Ref]
	if !ok || spec.Kind != CheckFaces {
		return detailReference + fc.portrait.name, nil
	}
	if n := len(res[1].Faces); n != 0 {
		return detailFaces + strconv.Itoa(n) + ":" + fc.empty.name, nil
	}
	return facesDiffer(res[0].Faces, want, fc.portrait.name), nil
}

// facesDiffer is "" when the faces found are the reference's: as many,
// and each reference face under one found.
func facesDiffer(got []c.Face, want []knownFace, name string) string {
	if len(got) != len(want) {
		return detailFaces + strconv.Itoa(len(got)) + ":" + name
	}
	for i, w := range want {
		best := 0.0
		for _, g := range got {
			best = max(best, faces.Overlap(g, w.face()))
		}
		if best < sameBox {
			return detailFace + strconv.Itoa(i) + ":" + name
		}
	}
	return ""
}

// checkRecogniser compares the vector of the reference face with the
// reference's.
func checkRecogniser(ctx context.Context, r c.FaceRecogniser, e CatalogueEntry, fc faceCheck) (string, error) {
	pic := fc.known.Picture
	res, err := r.Embed(ctx, []c.FaceInput{{
		ImagePath: fc.portrait.path, Ref: c.ViewRef{Kind: c.ViewImage}, Width: pic.Width, Height: pic.Height, Face: fc.known.Face.face(),
	}})
	if err != nil {
		return "", err
	}
	img := fc.portrait
	if e.Check.Kind != CheckSanity {
		answer, ok := fc.known.Recognisers[e.Check.Ref]
		if !ok || e.Check.Kind != CheckFaceEmbedding {
			return detailReference + img.name, nil
		}
		img.answer = answer
	}
	if detail := vectorDiffers(res[0], img, e); detail != "" {
		return detail, nil
	}
	if e.Check.Kind == CheckSanity {
		return DetailUnreferenced, nil
	}
	return "", nil
}
