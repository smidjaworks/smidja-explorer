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

// The language shown is resolved as the window resolves it.
func TestTheLanguageShown(t *testing.T) {
	t.Parallel()
	for l, want := range map[api.Language]string{
		{Chosen: api.LanguageSystem, Windows: "cs-CZ"}:  api.LanguageCzech,
		{Chosen: api.LanguageSystem, Windows: "CS"}:     api.LanguageCzech,
		{Chosen: api.LanguageSystem, Windows: "csb-PL"}: api.LanguageEnglish,
		{Chosen: api.LanguageSystem, Windows: "de-DE"}:  api.LanguageEnglish,
		{Chosen: api.LanguageSystem}:                    api.LanguageEnglish,
		{Chosen: api.LanguageCzech, Windows: "en-US"}:   api.LanguageCzech,
		{Chosen: api.LanguageEnglish, Windows: "cs-CZ"}: api.LanguageEnglish,
	} {
		if got := ShownLanguage(l); got != want {
			t.Errorf("%+v is shown in %q, want %q", l, got, want)
		}
	}
}
