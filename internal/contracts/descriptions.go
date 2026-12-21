package contracts

import (
	"context"
	"encoding/json"
	"time"
)

// The descriptions' list (ADR 0059 §6, board 96): every library picture
// by what the description model made of it, a page at a time, and the
// owner's own words in place of the model's (EvidenceOwnCaption).

// EvidenceOwnCaption is the owner's description of a picture (board 96):
// a Caption of ProducerManual, written in place of the model's. It is
// shown and searched in place of every model's description; the models'
// stay, as earlier, under it.
const EvidenceOwnCaption EvidenceKind = "owner_caption"

// OwnCaptionModel is the Model of an EvidenceOwnCaption row: it keeps the
// row apart from the owner's other evidence, so DeleteEvidence takes it
// alone.
const OwnCaptionModel = "own"

// OwnCaptionOf is the owner's words an EvidenceOwnCaption row holds; the
// zero value for any other row, or one whose payload does not read.
func OwnCaptionOf(e Evidence) OwnCaption {
	if e.Producer != ProducerManual || e.Kind != EvidenceOwnCaption {
		return OwnCaption{}
	}
	cp, _ := ReadCaption(e.Payload)
	if cp.Text == "" {
		return OwnCaption{}
	}
	return OwnCaption{Text: cp.Text, At: e.CreatedAt}
}

// OwnCaptionEvidence is the row that keeps the owner's words of a file;
// with no time, the store gives it its own.
func OwnCaptionEvidence(file FileID, own OwnCaption) Evidence {
	payload, _ := json.Marshal(Caption{Text: own.Text}) // a struct of plain fields always marshals
	return Evidence{
		File: file, Producer: ProducerManual, Model: OwnCaptionModel, Kind: EvidenceOwnCaption,
		Payload: payload, CreatedAt: own.At,
	}
}

// DescribedState is where a library picture stands in the descriptions'
// list.
type DescribedState string

const (
	// DescribedNow: described by the description model in use, or in the
	// owner's own words.
	DescribedNow DescribedState = "described"
	// DescribedEarlier: described only by an earlier model.
	DescribedEarlier DescribedState = "earlier"
	// DescribedFailed: the description model in use could not describe
	// it (its job failed for good).
	DescribedFailed DescribedState = "failed"
	// DescribedNone: an image the worker decodes with no description and
	// no failed job.
	DescribedNone DescribedState = "none"
)

// ByOwner, as DescriptionScan.By, keeps the files the owner described in
// their own words.
const ByOwner = "\x00owner"

// DescriptionScan asks for a page of the descriptions' list: the library
// pictures (in a library folder, on disk, not deleted) in one state.
type DescriptionScan struct {
	State DescribedState
	// Model is the description model in use: whose descriptions are
	// DescribedNow and whose failed jobs DescribedFailed; "" for none.
	Model string
	// Exts are the extensions the worker decodes, as FileExt gives them:
	// DescribedNone lists only images of these.
	Exts []string
	// By keeps the files with a description by this model, or ByOwner;
	// "" keeps all.
	By string
	// Since keeps the files described at or after it (the description
	// shown: the owner's, else the model in use's, else the newest);
	// zero keeps all. It does not apply to DescribedNone or DescribedFailed.
	Since time.Time
	// Dir keeps the files in this folder and every folder below it; 0
	// keeps the whole library.
	Dir DirID
	// Words keep the files whose descriptions (the search index's caption
	// column) have every word not negated and none of the negated ones.
	Words []SearchWord
	// Only keeps, when not nil, only these files: those a search by
	// meaning found.
	Only []FileID
	// Nsfw takes the files that count as NSFW or leaves them out (ADR 0079).
	Nsfw NsfwChoice
	// Order is the list's order, then the highest ID first.
	Order DescribedOrder
	// Offset is where the page starts and Limit how many files it lists at
	// most: none for 0, all of them for a negative one. Total is counted
	// either way.
	Offset, Limit int
}

// DescribedOrder is the order of the descriptions' list.
type DescribedOrder string

const (
	// OrderNewest: the newest description first; for DescribedFailed and
	// DescribedNone, the newest file. The default.
	OrderNewest DescribedOrder = ""
	// OrderBest: how well the words match (bm25 over the caption column),
	// best first; newest first without words.
	OrderBest DescribedOrder = "best"
	// OrderName: by the file's name, A to Z, without regard to case.
	OrderName DescribedOrder = "name"
)

// DescriptionPage is one page of the list and how many files the scan
// matches in all.
type DescriptionPage struct {
	Files []FileID
	Total int
}

// DescriptionCounts are the library pictures in each state, for the
// tab's heading and its Show menu, and the files each model described.
type DescriptionCounts struct {
	Images    int // the library's images the worker decodes
	Described int
	Earlier   int
	Failed    int
	None      int
	Edited    int            // described in the owner's own words
	Models    map[string]int // the files each captioner described, by model ID
}

// DescriptionStore serves the descriptions' tab (board 96).
type DescriptionStore interface {
	// Descriptions lists a page of the library pictures in a state.
	Descriptions(ctx context.Context, s DescriptionScan) (DescriptionPage, error)
	// CountDescriptions counts the library pictures in each state, with
	// model the description model in use and exts the extensions the
	// worker decodes, of the files nsfw takes.
	CountDescriptions(ctx context.Context, model string, exts []string, nsfw NsfwChoice) (DescriptionCounts, error)
	// CancelJobs deletes the pending jobs of a kind, producer and model on
	// these files, never one running or failed, and says how many it
	// deleted: what an ask that is cancelled had left (board 97).
	CancelJobs(ctx context.Context, kind JobKind, producer, model string, files []FileID) (int, error)
	// CancelJobsBelow deletes the pending jobs of a kind and producer, of
	// any model, whose priority is below below, never one running or
	// failed, and says how many it deleted: the description model's jobs
	// of the whole library while its switch is off (board 97).
	CancelJobsBelow(ctx context.Context, kind JobKind, producer string, below Priority) (int, error)
}
