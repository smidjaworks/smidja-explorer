package models

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"

	c "reflib/internal/contracts"
)

// The known answers (ADR 0047 §1, 0065 §2): the fixed images and phrases,
// the picture with a face, and what the reference implementations gave
// for them, embedded. The model manager's checks run on them; the files
// they write into a model's check folder are named here, with their
// SHA-256, so the models folder's layout lists them (ownFiles) without
// the checks.

//go:embed testdata/known-answer/*.png testdata/known-answer/expected.json
var knownFS embed.FS

const knownDir = "testdata/known-answer"

// knownAnswers is expected.json: the phrases and, per image, each
// reference model's answer under its key.
type knownAnswers struct {
	Phrases []knownPhrase `json:"phrases"`
	Images  []knownRecord `json:"images"`
}

// knownRecord is one image in expected.json: its file, its SHA-256, and
// each reference model's answer under its key.
type knownRecord struct {
	File, SHA256 string
	Answers      map[string]json.RawMessage
}

func (r *knownRecord) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &r.Answers); err != nil {
		return err
	}
	if err := json.Unmarshal(r.Answers["file"], &r.File); err != nil {
		return fmt.Errorf("a known image without its file: %w", err)
	}
	if sum, ok := r.Answers["sha256"]; ok {
		return json.Unmarshal(sum, &r.SHA256)
	}
	return nil
}

type knownPhrase struct {
	Text      string    `json:"text"`
	IDs       []int32   `json:"ids"`
	Embedding []float32 `json:"embedding_l2"`
}

func readKnown() (knownAnswers, error) {
	data, err := knownFS.ReadFile(knownDir + "/expected.json")
	if err != nil {
		return knownAnswers{}, err
	}
	var k knownAnswers
	return k, json.Unmarshal(data, &k)
}

// knownImageSums are the SHA-256 of the known images, as expected.json
// names them: a test holds the files to them.
func knownImageSums() (map[string][2]string, error) {
	known, err := readKnown()
	if err != nil {
		return nil, err
	}
	out := map[string][2]string{}
	for _, img := range known.Images {
		data, err := knownFS.ReadFile(knownDir + "/" + img.File)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", img.File, err)
		}
		sum := sha256.Sum256(data)
		out[img.File] = [2]string{img.SHA256, hex.EncodeToString(sum[:])}
	}
	return out, nil
}

//go:embed testdata/known-answer/faces/portrait.jpg testdata/known-answer/faces/expected.json
var knownFacesFS embed.FS

const knownFacesDir = knownDir + "/faces"

// knownFaces is faces/expected.json: the picture with a face, the known
// image without one, the face a recogniser is given, and each reference
// model's answer under its key.
type knownFaces struct {
	Picture struct {
		File   string `json:"file"`
		SHA256 string `json:"sha256"`
		Width  int    `json:"width"` // after orientation, in pixels
		Height int    `json:"height"`
	} `json:"picture"`
	Empty       string                     `json:"empty"`
	Face        knownFace                  `json:"face"`
	Detectors   map[string][]knownFace     `json:"detectors"`
	Recognisers map[string]json.RawMessage `json:"recognisers"` // each an embedding_l2
}

// knownFace is a face as the known answers keep it: contracts.Face in
// fractions of the picture.
type knownFace struct {
	X      float64      `json:"x"`
	Y      float64      `json:"y"`
	W      float64      `json:"w"`
	H      float64      `json:"h"`
	Score  float64      `json:"score"`
	Points [][2]float64 `json:"points"`
}

func (k knownFace) face() c.Face {
	f := c.Face{X: k.X, Y: k.Y, W: k.W, H: k.H, Score: k.Score}
	for i := range min(len(k.Points), c.FacePoints) {
		f.Points[i] = c.FacePoint{X: k.Points[i][0], Y: k.Points[i][1]}
	}
	return f
}

func readKnownFaces() (knownFaces, error) {
	data, err := knownFacesFS.ReadFile(knownFacesDir + "/expected.json")
	if err != nil {
		return knownFaces{}, err
	}
	var k knownFaces
	return k, json.Unmarshal(data, &k)
}

// knownFaceSum is the picture with a face: its name, the SHA-256 the
// known answers give it and the one it has. A test holds them equal.
func knownFaceSum() (name, want, got string, err error) {
	known, err := readKnownFaces()
	if err != nil {
		return "", "", "", err
	}
	data, err := knownFacesFS.ReadFile(knownFacesDir + "/" + known.Picture.File)
	if err != nil {
		return "", "", "", err
	}
	sum := sha256.Sum256(data)
	return known.Picture.File, known.Picture.SHA256, hex.EncodeToString(sum[:]), nil
}
