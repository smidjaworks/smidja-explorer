package guidetab

import (
	"net/http"
	"path"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/applog"
)

var logger = applog.For("guide")

// GuideService is api.GuideAPI over the guide built into the app.
type GuideService struct {
	g *Guide
}

var _ api.GuideAPI = (*GuideService)(nil)

// NewGuideService serves g's calls.
func NewGuideService(g *Guide) *GuideService { return &GuideService{g: g} }

// Contents is the guide's chapters and articles; none when the guide does not read, which its test prevents.
func (s *GuideService) Contents(lang string) api.GuideContents {
	c, err := s.g.Contents(lang)
	if err != nil {
		logger.Error("read the user guide", "lang", lang, "err", err)
	}
	return c
}

// Article is an article by its ID, the words of query marked.
func (s *GuideService) Article(lang, id, query string) (api.GuideArticle, error) {
	a, ok, err := s.g.Article(lang, id, query)
	switch {
	case err != nil:
		logger.Error("read the user guide", "lang", lang, "err", err)
		return a, apierr.New(api.APIInternal, "", "the user guide does not read", nil)
	case !ok:
		return a, apierr.New(api.APINotFound, "", "no such article: "+id, nil)
	}
	return a, nil
}

// Search finds the articles that hold every word of query, the best first.
func (s *GuideService) Search(lang, query string) []api.GuideHit {
	hits, err := s.g.Search(lang, query)
	if err != nil {
		logger.Error("search the user guide", "lang", lang, "err", err)
		return []api.GuideHit{}
	}
	return hits
}

// ServePicture answers /guidepicture/<lang>/<file>: an article's picture, from the guide built in.
func (g *Guide) ServePicture(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, api.RouteGuidePicture)
	if name != path.Clean(name) || strings.HasPrefix(name, ".") || path.Ext(name) != ".png" {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, g.fsys, "img/"+name)
}
