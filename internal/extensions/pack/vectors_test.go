package pack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// vectorsDir holds the shared package vectors, copied by cmd/extsync.
var vectorsDir = filepath.Join("..", "testdata", "packages")

// verdicts is verdicts.json: what every reader must answer for each package.
type verdicts struct {
	Keys map[string]struct {
		Public      string `json:"public"`
		Fingerprint string `json:"fingerprint"`
	} `json:"keys"`
	Reasons  map[string]string `json:"reasons"`
	Packages []struct {
		File         string `json:"file"`
		Accepted     bool   `json:"accepted"`
		Reason       Reason `json:"reason"`
		Key          string `json:"key"`
		IconFallback bool   `json:"iconFallback"`
	} `json:"packages"`
}

func readVerdicts(t *testing.T) verdicts {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(vectorsDir, "verdicts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v verdicts
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Packages) == 0 {
		t.Fatal("verdicts.json lists no package")
	}
	return v
}

func readVector(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(vectorsDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestEveryVectorGivesItsVerdict reads each shared package and compares the
// verdict with verdicts.json: accepted, the reason, the signer's key. A
// package refused only for its icon's picture (iconFallback) is accepted
// here, its fallback shown.
func TestEveryVectorGivesItsVerdict(t *testing.T) {
	for _, want := range readVerdicts(t).Packages {
		t.Run(want.File, func(t *testing.T) {
			got := Read(readVector(t, want.File), DefaultLimits)
			if want.IconFallback {
				if !got.Accepted || !got.IconFallback || want.Reason != ReasonIcon {
					t.Fatalf("accepted %v, fallback %v (%v); want accepted with the fallback", got.Accepted, got.IconFallback, got.Err)
				}
				return
			}
			if got.Accepted != want.Accepted || got.Reason != want.Reason {
				t.Fatalf("accepted %v, reason %q (%v); want %v, %q", got.Accepted, got.Reason, got.Err, want.Accepted, want.Reason)
			}
			if got.Key != want.Key {
				t.Errorf("key %q, want %q", got.Key, want.Key)
			}
			if got.Accepted && (got.IconFallback || got.Manifest.Refused()) {
				t.Errorf("accepted with fallback %v, findings %v", got.IconFallback, got.Manifest.Findings)
			}
		})
	}
}

// TestEveryVectorIsListed holds verdicts.json to the folder: each package
// listed once, none left out.
func TestEveryVectorIsListed(t *testing.T) {
	names, err := filepath.Glob(filepath.Join(vectorsDir, "*.smidja-extension"))
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, p := range readVerdicts(t).Packages {
		listed = append(listed, p.File)
	}
	for _, n := range names {
		if !slices.Contains(listed, filepath.Base(n)) {
			t.Errorf("%s is not in verdicts.json", filepath.Base(n))
		}
	}
	if len(names) != len(listed) {
		t.Errorf("%d packages, %d verdicts", len(names), len(listed))
	}
}

// TestTheReasonsAreTheVectors holds this package's codes to those
// verdicts.json names.
func TestTheReasonsAreTheVectors(t *testing.T) {
	ours := []Reason{
		ReasonZip, ReasonLimits, ReasonPath, ReasonCaseTwin, ReasonLink, ReasonListFormat,
		ReasonUnlisted, ReasonMissingFile, ReasonHashMismatch, ReasonSignature, ReasonManifest,
		ReasonManifestsDiffer, ReasonIcon,
	}
	theirs := readVerdicts(t).Reasons
	for _, r := range ours {
		if _, ok := theirs[string(r)]; !ok {
			t.Errorf("%q is not a reason of verdicts.json", r)
		}
	}
	if len(theirs) != len(ours) {
		t.Errorf("verdicts.json has %d reasons, the package %d", len(theirs), len(ours))
	}
}

// TestTheKeysFingerprintsAreTheVectors computes each test key's
// fingerprint as verdicts.json gives it.
func TestTheKeysFingerprintsAreTheVectors(t *testing.T) {
	for name, k := range readVerdicts(t).Keys {
		pub, err := ParsePublic(k.Public)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := Fingerprint(pub); got != k.Fingerprint {
			t.Errorf("%s: %s, want %s", name, got, k.Fingerprint)
		}
	}
}

func TestGroupedShowsTheFingerprintInFours(t *testing.T) {
	if got := Grouped("ed25519:4qazwlcvzrkb2fbrtkgnswixw4"); got != "ed25519: 4qaz wlcv zrkb 2fbr tkgn swix w4" {
		t.Errorf("grouped %q", got)
	}
	if got := Grouped("rsa:abc"); got != "rsa:abc" {
		t.Errorf("another kind grouped %q", got)
	}
}
