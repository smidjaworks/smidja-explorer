package contracts

import (
	"context"
	"time"
)

// Duplicates (ADR 0043) and the purge of deleted rows (ADR 0024).

// FileHash is what the duplicate search reads of a file: its size and MD5,
// which find exact copies, and its perceptual hash, which finds near ones.
type FileHash struct {
	ID    FileID
	Size  int64
	MD5   string // empty when the probe gave none
	PHash uint64 // 0 for a plain image; such a hash finds no near copy
}

// DuplicateAnswer is what the owner said of files offered as duplicates.
type DuplicateAnswer string

const (
	// AnswerKeepAll: the files are copies, and the owner keeps every one.
	AnswerKeepAll DuplicateAnswer = "keep_all"
	// AnswerNotSame: the two files only look alike; they are not the same
	// picture.
	AnswerNotSame DuplicateAnswer = "not_same"
)

// DuplicatePair is two files, the lower ID first. Answers are kept by pair,
// so a group that gains a file is offered again with it.
type DuplicatePair struct {
	A, B FileID
}

// PairOf is the pair of two files in its stored order.
func PairOf(a, b FileID) DuplicatePair {
	if b < a {
		a, b = b, a
	}
	return DuplicatePair{A: a, B: b}
}

// PairsOf is every pair of two different files among files, each pair
// once, in the order first met.
func PairsOf(files []FileID) []DuplicatePair {
	seen := map[DuplicatePair]bool{}
	var out []DuplicatePair
	for i, a := range files {
		for _, b := range files[i+1:] {
			if p := PairOf(a, b); a != b && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// DuplicateStore holds what the duplicate search reads and what the owner
// answered, folds a removed copy into the one kept, and purges deleted rows.
type DuplicateStore interface {
	// DuplicateHashes lists the files of the library folders (as a
	// recursive Query with InLibrary and ShowHidden) that are on disk, not
	// deleted, and have an MD5 (from the worker's probe or from Go) or a
	// perceptual hash, by ID.
	DuplicateHashes(ctx context.Context) ([]FileHash, error)
	// AnswerDuplicates records the answer for every pair of the files,
	// replacing an answer a pair had. ErrNoRow when a file is unknown;
	// fewer than two files record nothing.
	AnswerDuplicates(ctx context.Context, step StepID, files []FileID, answer DuplicateAnswer) error
	// AnswerCopy records the answer for the pair of one file with each of
	// the others, and only those (one copy of a group, board 51),
	// replacing an answer a pair had; the answer "" forgets it. ErrNoRow
	// when a file is unknown; the file itself among the others is passed
	// over.
	AnswerCopy(ctx context.Context, step StepID, file FileID, others []FileID, answer DuplicateAnswer) error
	// DuplicateAnswers lists every answered pair.
	DuplicateAnswers(ctx context.Context) (map[DuplicatePair]DuplicateAnswer, error)
	// MergeDuplicate folds what is stored for removed into kept, as
	// AttachFile does, the row kept winning a clash: tags (the stronger
	// state), the note (kept's first), sources, origin, batch,
	// collections, evidence, pins, review items and the sent log; also the
	// answers about it and other files (duplicates, look-alikes, not in one
	// sequence) and its step of a sequence, unless kept is a confirmed step
	// already. The sources and the origin are kept's for good: its next read
	// leaves them (SourceRead). The removed row stays, without any of these,
	// and loses its jobs and its read of sources; kept is to be read again,
	// and leaves an unlabelled batch of a folder other than its own. With a
	// step, the rows undo tracks (tags, note, batch, collections, answers,
	// the step of a sequence) are its rows. ErrNoRow when either is unknown
	// or they are the same.
	MergeDuplicate(ctx context.Context, step StepID, removed, kept FileID) error
	// PurgeDeleted removes the rows marked deleted before the cutoff, with
	// everything stored for them, as RemoveMissing does, and returns them.
	// The deletion in the app is what counts: a deleted row also marked
	// missing (its folder went) goes too; a row only missing never does
	// (ADR 0024). Nothing on disk is touched.
	PurgeDeleted(ctx context.Context, before time.Time) ([]FileID, error)
}
