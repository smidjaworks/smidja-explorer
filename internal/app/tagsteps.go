package app

import (
	"context"
	"log"

	c "reflib/internal/contracts"
)

// The steps whose label names tags, which only the tags and the review
// make (ADR 0069 §2: the centre's, not the base's).

// tagArg names a tag in a step's label.
type tagArg struct {
	key string
	tag c.TagID
}

// tagStep is a step's info whose label names tags: each as it is called
// now, with its kind beside it (key "tagKind"), so the history reads the
// same after a rename.
func (k *Core) tagStep(ctx context.Context, action string, files int, tags ...tagArg) c.StepInfo {
	info := stepOf(action, files)
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		log.Printf("undo: the tags of a step's label: %v", err)
	}
	for _, a := range tags {
		if t, ok := vocab[a.tag]; ok {
			info.Args[a.key] = t.Name
			info.Args[a.key+"Kind"] = string(t.Type)
		}
	}
	return info
}
