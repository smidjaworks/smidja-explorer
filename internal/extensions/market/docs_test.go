package market

import (
	"crypto/ed25519"
	"strings"
	"testing"

	"reflib/internal/extensions/market/markettest/docsign"
)

// goldenIndex is the golden source's index, verified.
func goldenIndex(t *testing.T) (Index, Expect) {
	t.Helper()
	cat, e := golden(t)
	idx, err := VerifyIndex(mirror(t, "v1/products/explorer/kinds/extension/index.json"),
		mirror(t, "v1/products/explorer/kinds/extension/index.json.sig"), e, Kind, cat.Kinds[0].SHA256)
	if err != nil {
		t.Fatal(err)
	}
	return idx, e
}

// The marketplace's static source lists the README, the release notes of
// the version's changelog section and the checks: the build's, then the
// publisher's from the configuration (its decision 0015).
func TestTheMarketplacesDocumentsListReadmeNotesAndChecks(t *testing.T) {
	idx, _ := goldenIndex(t)
	v := idx.Items[0].Versions[0]
	if v.Notes != "- The first version, for the golden source." {
		t.Errorf("notes %q", v.Notes)
	}
	var checks []string
	for _, c := range v.Checks {
		checks = append(checks, string(c.By)+":"+c.ID)
	}
	if got := strings.Join(checks, " "); got != "source:manifest source:package source:signature publisher:conformance publisher:product-check" {
		t.Errorf("checks %s", got)
	}
	readme := mirror(t, v.ReadmeURL[1:])
	if err := CheckReadme(v, readme); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(readme), "# Vector check") {
		t.Errorf("readme %q", readme)
	}
	if CheckReadme(v, append(readme, '!')) == nil {
		t.Error("a README not the one listed passed")
	}
}

// An index whose README, notes or checks break the format is refused with
// the code form; a check id this app does not know is kept.
func TestMalformedDocsAreRefused(t *testing.T) {
	idx, e := goldenIndex(t)
	pub, priv, _ := ed25519.GenerateKey(nil)
	e.Key = pub
	verify := func(change func(v *Version)) error {
		x := idx
		x.Items = []Item{idx.Items[0]}
		x.Items[0].Versions = append([]Version(nil), idx.Items[0].Versions...)
		x.Items[0].Versions[0].Checks = append([]Check(nil), idx.Items[0].Versions[0].Checks...)
		change(&x.Items[0].Versions[0])
		s, err := docsign.Sign(x, priv)
		if err != nil {
			t.Fatal(err)
		}
		_, err = VerifyIndex(s.Body, s.Signature, e, Kind, "")
		return err
	}
	if err := verify(func(v *Version) { v.Checks = append(v.Checks, Check{ID: "fuzzing", By: BySource}) }); err != nil {
		t.Fatalf("an unknown check id: %v", err)
	}
	for name, change := range map[string]func(v *Version){
		"readme without a hash": func(v *Version) { v.ReadmeSHA256 = "" },
		"readme over the limit": func(v *Version) { v.ReadmeSize = MaxReadme + 1 },
		"notes over the limit":  func(v *Version) { v.Notes = strings.Repeat("a", MaxNotes+1) },
		"an unknown by":         func(v *Version) { v.Checks[0].By = "friend" },
		"a review on signed":    func(v *Version) { v.Checks[0] = Check{ID: CheckReview, By: BySource} },
	} {
		if err := verify(change); RefusalCode(err) != RefusedForm {
			t.Errorf("%s: %v", name, err)
		}
	}
}
