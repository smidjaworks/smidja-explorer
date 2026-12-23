package datafolder

import (
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
)

// languages are the choices of Settings › Language (board 119); the first
// is the default.
var languages = []string{api.LanguageSystem, api.LanguageEnglish, api.LanguageCzech}

// LanguageService is api.LanguageAPI, registered with the main window and
// with the start-up window. The choice is a file in the default data
// folder, which both can read.
type LanguageService struct {
	dir  string // the default data folder
	plat c.SystemInfo
	mu   sync.Mutex // one write at a time
}

var _ api.LanguageAPI = (*LanguageService)(nil)

// NewLanguageService keeps the choice in defaultDir and reads Windows's
// display language from plat.
func NewLanguageService(defaultDir string, plat c.SystemInfo) *LanguageService {
	return &LanguageService{dir: defaultDir, plat: plat}
}

// Language is the stored choice, the default for none or one no longer
// offered, and Windows's display language.
func (s *LanguageService) Language() api.Language {
	s.mu.Lock()
	chosen := readLanguage(s.dir)
	s.mu.Unlock()
	if !slices.Contains(languages, chosen) {
		chosen = languages[0]
	}
	return api.Language{Chosen: chosen, Windows: s.plat.DisplayLanguage()}
}

// ShownLanguage is the language l has the window show (api.LanguageEnglish
// or api.LanguageCzech), as the window resolves it
// (frontend/src/i18n/language.ts): the choice, or for Windows's its display
// language when the app has it, else English.
func ShownLanguage(l api.Language) string {
	shown := l.Chosen
	if shown == api.LanguageSystem {
		shown, _, _ = strings.Cut(strings.ReplaceAll(strings.ToLower(l.Windows), "_", "-"), "-")
	}
	if shown == api.LanguageCzech {
		return api.LanguageCzech
	}
	return api.LanguageEnglish
}

// SetLanguage stores a choice the settings offer.
func (s *LanguageService) SetLanguage(chosen string) error {
	if !slices.Contains(languages, chosen) {
		return apierr.New(api.APIInvalid, api.ReasonLanguage, "Not a language the app offers", map[string]string{"language": chosen})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := saveLanguage(s.dir, chosen); err != nil {
		return apierr.WithDetail(api.APIFileSystem, api.ReasonLanguageNotSaved, "Could not store the language", err)
	}
	return nil
}
