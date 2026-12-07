package app

import (
	"net/http"

	"reflib/internal/app/feature/outside"
	"reflib/internal/models"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The search with an outside image and by a sentence as the assembly puts
// them together (ADR 0069 step 20): what they are handed of the
// classifier, the thumbnails, the roles and the browse.

// UseOutside makes the holder of the outside images; emit sends the drop's
// event. It reads the embedder in the classifier's role, the thumbnails'
// maker and the names the system allows at the time of each call.
func (k *Core) UseOutside(emit Emit) {
	o := outside.NewOutside(k.Base, emit)
	o.Embedder = k.outsideEmbedder
	o.Maker = func() outside.MakeThumbnail {
		if k.Thumbs == nil || k.Thumbs.Maker == nil {
			return nil
		}
		return k.Thumbs.Maker.Thumbnail
	}
	o.NameError = k.nameError
	k.Outside = o
}

// outsideEmbedder is the model in the image embedder's role, whichever it
// is, as the classifier has it.
func (k *Core) outsideEmbedder() (c.Embedder, bool) {
	cl := k.Classifier
	if cl == nil || cl.Model == nil {
		return nil, false
	}
	m, ok := cl.Model()
	return m.Embedder, ok && m.Embedder != nil
}

// useSentences makes the search by a sentence, which reads the roles and
// the descriptions' vectors held at the time of each call.
func (k *Core) useSentences() {
	k.Sentences = outside.NewSentences(k.Base)
	k.Sentences.Registry = func() *models.Registry {
		if k.Models == nil {
			return nil
		}
		return k.Models.Registry()
	}
	k.Sentences.TextHeld = func() *vectors.Loader { return k.TextHeld }
	k.Sentences.Listed = k.listed
}

// serveOutside answers /outside/<id>/<n>: a small picture of an outside
// image held, from memory.
func (k *Core) serveOutside(w http.ResponseWriter, r *http.Request) {
	if k.Outside == nil {
		http.NotFound(w, r)
		return
	}
	k.Outside.ServePicture(w, r)
}
