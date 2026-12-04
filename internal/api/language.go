package api

// The language of the app's own words (ADR 0030, board 119).

// The choices of Settings › Language. LanguageSystem, the default, follows
// Windows's display language: Czech gives Czech, any other English.
const (
	LanguageSystem  = "system"
	LanguageEnglish = "en"
	LanguageCzech   = "cs"
)

// Language is the owner's choice and the language Windows shows its own
// words in; the UI picks its catalogue from them.
type Language struct {
	Chosen string `json:"chosen"` // a Language constant
	// Windows is Windows's display language as a BCP 47 tag ("cs-CZ");
	// empty when it cannot be read.
	Windows string `json:"windows"`
}

// LanguageAPI is what the main window and the start-up window call: the
// start-up window reads the choice too, and shows it from its next start.
type LanguageAPI interface {
	// Language is the stored choice, LanguageSystem until the owner makes
	// one, and Windows's display language.
	Language() Language
	// SetLanguage stores a choice; anything but a Language constant is
	// refused with ReasonLanguage.
	SetLanguage(chosen string) error
}
