package app

import (
	"context"

	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// Vectors of what is no longer there. Nothing spans library.db and the
// files of the vectors, so what the library drops leaves its vectors
// behind: a picture whose content changed is listed by the store with the
// evidence it lost (StaleVectors), and its vectors go here, on the
// scheduler's own goroutine, where no batch writes a new one meanwhile; a
// picture left without a description loses the text model's (ADR 0047 §17,
// 0059 §4).

// staleChunk is how many files' vectors one step deletes.
const staleChunk = 1000

// dropStaleVectors deletes the vectors and faces of the files whose content
// changed since they were made, in both stores.
func (d *Describe) dropStaleVectors(ctx context.Context) error {
	if d.vectors == nil && d.texts == nil {
		return nil // nowhere to delete them now: they stay listed
	}
	for ctx.Err() == nil {
		files, err := d.lib.StaleVectors(ctx, staleChunk)
		if err != nil || len(files) == 0 {
			return err
		}
		for _, store := range []c.VectorStore{d.vectors, d.texts} {
			if store == nil {
				continue
			}
			if err := store.DeleteFileVectors(ctx, files); err != nil {
				return err
			}
		}
		if err := d.lib.VectorsDropped(ctx, files); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// forgetTexts ends the text model's jobs of files without a description
// any more (the owner's words taken away, with no other): what was made of
// the words goes first, and what follows the descriptions is told.
func (d *Describe) forgetTexts(ctx context.Context, role models.Role, jobs []c.Job) {
	if len(jobs) == 0 {
		return
	}
	files := conv.Map(jobs, func(j c.Job) c.FileID { return j.File })
	had, err := d.forgetDescribed(ctx, role.Info().ID, files)
	for _, j := range jobs {
		if err != nil {
			d.failed(ctx, j, err)
			continue
		}
		d.finish(ctx, j)
	}
	if err == nil && len(had) > 0 && !role.Pending {
		d.textsRead.Call(had)
	}
}

// forgetDescribed deletes the files' vectors of the descriptions, the text
// model's markers of them and the tags matched to the words, and returns
// the files that had any. The vectors go first: a marker without its
// vector is what the repair puts right.
func (d *Describe) forgetDescribed(ctx context.Context, model string, files []c.FileID) ([]c.FileID, error) {
	stored, err := d.texts.HasVectors(ctx, model, files)
	if err != nil {
		return nil, err
	}
	marked, err := d.lib.FilesWithEvidence(ctx, c.ProducerEmbedder, model, files)
	if err != nil {
		return nil, err
	}
	matched, err := d.lib.EvidenceOf(ctx, c.ProducerCaptionMatch, files)
	if err != nil {
		return nil, err
	}
	holds := conv.Set(marked)
	var had []c.FileID
	var drop []c.EvidenceDrop
	for _, f := range files {
		if !stored[f] && !holds[f] && len(matched[f]) == 0 {
			continue
		}
		had = append(had, f)
		if holds[f] {
			drop = append(drop, c.EvidenceDrop{File: f, Producer: c.ProducerEmbedder, Model: model})
		}
		for _, e := range matched[f] {
			drop = append(drop, c.EvidenceDrop{File: f, Producer: e.Producer, Model: e.Model})
		}
	}
	if len(had) == 0 {
		return nil, nil
	}
	if err := d.texts.DeleteFileVectors(ctx, had); err != nil {
		return nil, err
	}
	return had, d.lib.RewriteEvidence(ctx, nil, drop)
}
