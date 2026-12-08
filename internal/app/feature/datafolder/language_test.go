package datafolder

import (
	"testing"

	"reflib/internal/api"
	"reflib/internal/platform/platformtest"
)

func TestTheLanguageIsWindowsUntilChosenAndKeptForTheNextStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	plat := platformtest.NewFake()
	plat.Display = "cs-CZ"
	svc := NewLanguageService(dir, plat)
	if got := svc.Language(); got != (api.Language{Chosen: api.LanguageSystem, Windows: "cs-CZ"}) {
		t.Fatalf("before a choice: %+v", got)
	}
	if err := svc.SetLanguage(api.LanguageEnglish); err != nil {
		t.Fatal(err)
	}
	// The start-up window reads the same file through a service of its own.
	if got := NewLanguageService(dir, plat).Language().Chosen; got != api.LanguageEnglish {
		t.Fatalf("after English was chosen: %q", got)
	}
}

func TestALanguageTheSettingsDoNotOfferIsRefused(t *testing.T) {
	t.Parallel()
	svc := NewLanguageService(t.TempDir(), platformtest.NewFake())
	if err := svc.SetLanguage("de"); reason(err) != api.ReasonLanguage {
		t.Fatalf("German: %v", err)
	}
	if got := svc.Language().Chosen; got != api.LanguageSystem {
		t.Fatalf("after a refusal: %q", got)
	}
}
