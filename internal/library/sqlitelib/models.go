package sqlitelib

import (
	"encoding/json"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// One struct per table. A model is the row as stored; the contracts types
// are what the rest of the app sees. Each model has a function that turns it
// into its contracts type, and where rows are written, one for the way back.

// ---- shared conversions ----

// nanos stores a time as Unix nanoseconds; the zero time is 0.
func nanos(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixNano()
}

func fromNanos(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n)
}

// toJSON stores a list or a struct in a TEXT column.
func toJSON[T any](v T) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null" // the contracts types hold nothing that cannot be marshalled
	}
	return string(b)
}

// fromJSON reads what toJSON stored. Text that does not parse gives the zero
// value: one damaged cell must not make the row unreadable.
func fromJSON[T any](s string) T {
	var v T
	_ = json.Unmarshal([]byte(s), &v)
	return v
}

// ---- folders and files ----

type dirRow struct {
	bun.BaseModel `bun:"table:dirs,alias:d"`

	ID         int64  `bun:"id,pk,autoincrement"`
	ParentID   int64  `bun:"parent_id,nullzero"`
	Name       string `bun:"name"`
	Path       string `bun:"path"`
	PathKey    string `bun:"path_key"`
	OwnLibrary bool   `bun:"own_library"`
	Excluded   string `bun:"excluded"`
	Hidden     bool   `bun:"hidden"`
	Denied     bool   `bun:"denied"`
	Missing    bool   `bun:"missing"`
	ModifiedAt int64  `bun:"modified_at"` // on disk, as last listed; 0 until then
	ListedAt   int64  `bun:"listed_at"`
	VisitedAt  int64  `bun:"visited_at"`
	SortOrder  string `bun:"sort_order"` // JSON of []contracts.SortBy; empty = the default
	Shows      string `bun:"shows"`      // the kind filter picked in the folder; empty = every kind
	Nsfw       bool   `bun:"nsfw"`
}

// dir converts the row; has is what it or a folder above gives it.
func (r dirRow) dir(has inherited) c.Dir {
	by := has.Nsfw
	if r.Nsfw {
		by = r.ID
	}
	return c.Dir{
		ID:         c.DirID(r.ID),
		Parent:     c.DirID(r.ParentID),
		Name:       r.Name,
		Path:       r.Path,
		Library:    r.OwnLibrary || (has.Library && r.Excluded == ""),
		Excluded:   r.Excluded,
		Hidden:     r.Hidden,
		Denied:     r.Denied,
		Missing:    r.Missing,
		Nsfw:       r.Nsfw,
		NsfwBy:     c.DirID(by),
		ModifiedAt: fromNanos(r.ModifiedAt),
		ListedAt:   fromNanos(r.ListedAt),
		VisitedAt:  fromNanos(r.VisitedAt),
		Order:      orderFrom(r.SortOrder),
		Shows:      c.CleanShows(r.Shows),
	}
}

// orderFrom reads a stored order; text that does not read is no order.
func orderFrom(text string) []c.SortBy {
	var order []c.SortBy
	if text == "" || json.Unmarshal([]byte(text), &order) != nil {
		return nil
	}
	if clean := c.CleanOrder(order); len(clean) > 0 {
		return clean
	}
	return nil
}

type fileRow struct {
	bun.BaseModel `bun:"table:files,alias:f"`

	ID         int64  `bun:"id,pk,autoincrement"`
	DirID      int64  `bun:"dir_id"`
	Name       string `bun:"name"`
	NameKey    string `bun:"name_key"`
	Ext        string `bun:"ext"` // contracts.FileExt of the name, so the file type sorts without reading names
	Kind       string `bun:"kind"`
	Size       int64  `bun:"size"`
	CreatedAt  int64  `bun:"created_at"`
	ModifiedAt int64  `bun:"modified_at"`
	Width      int    `bun:"width"`
	Height     int    `bun:"height"`
	DurationMs int64  `bun:"duration_ms"`
	MD5        string `bun:"md5"`
	PHash      int64  `bun:"phash"` // the 64 bits of the hash, kept as a signed number
	Format     string `bun:"format"`
	// The stand-in the worker read in place of the file (ADR 0056).
	StandInSource string `bun:"standin_source"`
	StandInWidth  int    `bun:"standin_width"`
	StandInHeight int    `bun:"standin_height"`
	Probed        bool   `bun:"probed"`
	Missing       bool   `bun:"missing"`
	Note          string `bun:"note"`
	Turn          int    `bun:"turn"`
	DeletedAt     int64  `bun:"deleted_at"`
	SeenAt        int64  `bun:"seen_at"`
	MissingAt     int64  `bun:"missing_at"` // when it was marked missing; 0 on disk or not known (ADR 0043)
	Hidden        bool   `bun:"hidden"`
	Fresh         bool   `bun:"fresh"` // new to the scan, not yet matched against the missing files (ADR 0043)
}

func (r fileRow) file() c.File {
	return c.File{
		ID:  c.FileID(r.ID),
		Dir: c.DirID(r.DirID),
		ScanEntry: c.ScanEntry{
			Name:       r.Name,
			Kind:       c.MediaKind(r.Kind),
			Size:       r.Size,
			CreatedAt:  fromNanos(r.CreatedAt),
			ModifiedAt: fromNanos(r.ModifiedAt),
			Hidden:     r.Hidden,
		},
		ProbeInfo: c.ProbeInfo{
			Width:      r.Width,
			Height:     r.Height,
			DurationMs: r.DurationMs,
			MD5:        r.MD5,
			PHash:      uint64(r.PHash),
			Format:     r.Format,
			StandIn:    c.StandIn{Source: r.StandInSource, Width: r.StandInWidth, Height: r.StandInHeight},
		},
		Probed:    r.Probed,
		Missing:   r.Missing,
		Note:      r.Note,
		Turn:      r.Turn,
		DeletedAt: fromNanos(r.DeletedAt),
		SeenAt:    fromNanos(r.SeenAt),
		MissingAt: fromNanos(r.MissingAt),
	}
}

func scanRow(dir int64, e c.ScanEntry) fileRow {
	return fileRow{
		DirID:      dir,
		Name:       e.Name,
		NameKey:    c.NameKey(e.Name),
		Ext:        c.FileExt(e.Name),
		Kind:       string(e.Kind),
		Size:       e.Size,
		CreatedAt:  nanos(e.CreatedAt),
		ModifiedAt: nanos(e.ModifiedAt),
		Hidden:     e.Hidden,
		Fresh:      true, // kept only by a row the listing inserts
	}
}

// identityChoiceRow is one candidate of a new file the tie rules could not
// settle (ADR 0043).
type identityChoiceRow struct {
	bun.BaseModel `bun:"table:identity_choices,alias:ic"`

	FileID      int64 `bun:"file_id,pk"`
	CandidateID int64 `bun:"candidate_id,pk"`
}

// ---- origins, sources, batches ----

type originRow struct {
	bun.BaseModel `bun:"table:origins,alias:o"`

	FileID      int64  `bun:"file_id,pk"`
	Zone        int    `bun:"zone"`
	HostURL     string `bun:"host_url"`
	ReferrerURL string `bun:"referrer_url"`
	Kept        bool   `bun:"kept"` // given to the file, not read from it: a read that finds none leaves it
}

type sourceRow struct {
	bun.BaseModel `bun:"table:sources,alias:s"`

	ID           int64  `bun:"id,pk,autoincrement"`
	Site         string `bun:"site"`
	SiteKey      string `bun:"site_key"`
	PostURL      string `bun:"post_url"`
	MediaURL     string `bun:"media_url"`
	Author       string `bun:"author"`
	AuthorHandle string `bun:"author_handle"`
	Caption      string `bun:"caption"`
	Hashtags     string `bun:"hashtags"`
	SiteTags     string `bun:"site_tags"`
	PostedAt     int64  `bun:"posted_at"`
	FetchedAt    int64  `bun:"fetched_at"`
}

func (r sourceRow) source() c.Source {
	return c.Source{
		ID:           c.SourceID(r.ID),
		Site:         r.Site,
		PostURL:      r.PostURL,
		MediaURL:     r.MediaURL,
		Author:       r.Author,
		AuthorHandle: r.AuthorHandle,
		Caption:      r.Caption,
		Hashtags:     fromJSON[[]string](r.Hashtags),
		SiteTags:     fromJSON[[]c.RawTag](r.SiteTags),
		PostedAt:     fromNanos(r.PostedAt),
		FetchedAt:    fromNanos(r.FetchedAt),
	}
}

func newSourceRow(s c.Source) sourceRow {
	return sourceRow{
		ID:           int64(s.ID),
		Site:         s.Site,
		SiteKey:      c.NameKey(s.Site),
		PostURL:      s.PostURL,
		MediaURL:     s.MediaURL,
		Author:       s.Author,
		AuthorHandle: s.AuthorHandle,
		Caption:      s.Caption,
		Hashtags:     toJSON(s.Hashtags),
		SiteTags:     toJSON(s.SiteTags),
		PostedAt:     nanos(s.PostedAt),
		FetchedAt:    nanos(s.FetchedAt),
	}
}

type fileSourceRow struct {
	bun.BaseModel `bun:"table:file_sources"`

	FileID   int64 `bun:"file_id"`
	SourceID int64 `bun:"source_id"`
	Kept     bool  `bun:"kept"` // given to the file, not linked by a read: a read leaves it
}

type batchRow struct {
	bun.BaseModel `bun:"table:batches"`

	ID        int64  `bun:"id,pk,autoincrement"`
	Site      string `bun:"site"`
	DirID     int64  `bun:"dir_id"`
	Label     string `bun:"label"`
	StartedAt int64  `bun:"started_at"`
	EndedAt   int64  `bun:"ended_at"`
	FileCount int    `bun:"file_count"`
}

func (r batchRow) batch() c.Batch {
	return c.Batch{
		ID:        c.BatchID(r.ID),
		Site:      r.Site,
		Dir:       c.DirID(r.DirID),
		Label:     r.Label,
		StartedAt: fromNanos(r.StartedAt),
		EndedAt:   fromNanos(r.EndedAt),
		FileCount: r.FileCount,
	}
}

type batchFileRow struct {
	bun.BaseModel `bun:"table:batch_files"`

	FileID  int64 `bun:"file_id,pk"`
	BatchID int64 `bun:"batch_id"`
}

// ---- evidence and the sent log ----

type evidenceRow struct {
	bun.BaseModel `bun:"table:evidence"`

	ID         int64  `bun:"id,pk,autoincrement"`
	FileID     int64  `bun:"file_id"`
	ViewKind   string `bun:"view_kind"`
	ViewIndex  int    `bun:"view_index"`
	ViewTimeMs int64  `bun:"view_time_ms"`
	Producer   string `bun:"producer"`
	Model      string `bun:"model"`
	Kind       string `bun:"kind"`
	SourceID   int64  `bun:"source_id"`
	Payload    string `bun:"payload"`
	CreatedAt  int64  `bun:"created_at"`
}

func (r evidenceRow) evidence() c.Evidence {
	return c.Evidence{
		ID:        c.EvidenceID(r.ID),
		File:      c.FileID(r.FileID),
		View:      c.ViewRef{Kind: c.ViewKind(r.ViewKind), Index: r.ViewIndex, TimeMs: r.ViewTimeMs},
		Producer:  r.Producer,
		Model:     r.Model,
		Kind:      c.EvidenceKind(r.Kind),
		Source:    c.SourceID(r.SourceID),
		Payload:   json.RawMessage(r.Payload),
		CreatedAt: fromNanos(r.CreatedAt),
	}
}

func newEvidenceRow(e c.Evidence) evidenceRow {
	return evidenceRow{
		FileID:     int64(e.File),
		ViewKind:   string(e.View.Kind),
		ViewIndex:  e.View.Index,
		ViewTimeMs: e.View.TimeMs,
		Producer:   e.Producer,
		Model:      e.Model,
		Kind:       string(e.Kind),
		SourceID:   int64(e.Source),
		Payload:    string(e.Payload),
		CreatedAt:  nanos(e.CreatedAt),
	}
}

type sentRow struct {
	bun.BaseModel `bun:"table:sent_log"`

	ID       int64  `bun:"id,pk,autoincrement"`
	FileID   int64  `bun:"file_id"`
	Producer string `bun:"producer"`
	Host     string `bun:"host"`
	What     string `bun:"what"`
	At       int64  `bun:"at"`
}

func (r sentRow) record() c.SentRecord {
	return c.SentRecord{File: c.FileID(r.FileID), Producer: r.Producer, Host: r.Host, What: r.What, At: fromNanos(r.At)}
}

// ---- tags ----

type tagRow struct {
	bun.BaseModel `bun:"table:tags,alias:t"`

	ID          int64  `bun:"id,pk,autoincrement"`
	Type        string `bun:"type"`
	Name        string `bun:"name"`
	NameKey     string `bun:"name_key"`
	Description string `bun:"description"`
	Media       string `bun:"media"`
	ByFace      bool   `bun:"by_face"`
	Builtin     string `bun:"builtin"`
	// parent_id is left unused and empty (ADR 0049 §11): character_series
	// holds a character's series.
}

func (r tagRow) tag() c.Tag {
	return c.Tag{
		ID: c.TagID(r.ID), Type: c.TagType(r.Type), Name: r.Name, Description: r.Description,
		Media: c.TagMedia(r.Media).Or(), ByFace: r.ByFace, Builtin: r.Builtin,
	}
}

// newTagRow is the row of a tag as PutTag writes it: by_face and builtin
// are never written from it.
func newTagRow(t c.Tag) tagRow {
	return tagRow{
		ID: int64(t.ID), Type: string(t.Type), Name: t.Name, NameKey: tagkey.Fold(t.Name),
		Description: t.Description, Media: string(t.Media.Or()),
	}
}

type aliasRow struct {
	bun.BaseModel `bun:"table:aliases"`

	Text      string `bun:"text,pk"`
	TagID     int64  `bun:"tag_id"`
	Origin    string `bun:"origin"`
	Site      string `bun:"site"`
	CheckedAt int64  `bun:"checked_at"`
}

func (r aliasRow) alias() c.Alias {
	return c.Alias{
		Text: r.Text, Tag: c.TagID(r.TagID), Origin: c.AliasOrigin(r.Origin), Site: r.Site,
		CheckedAt: fromNanos(r.CheckedAt),
	}
}

func newAliasRow(a c.Alias) aliasRow {
	return aliasRow{Text: a.Text, TagID: int64(a.Tag), Origin: string(a.Origin), Site: a.Site}
}

// seriesRow is one series of a character.
type seriesRow struct {
	bun.BaseModel `bun:"table:character_series,alias:cs"`

	CharacterID int64 `bun:"character_id,pk"`
	SeriesID    int64 `bun:"series_id,pk"`
}

// nameKindRow is one count of the name census' stated kinds.
type nameKindRow struct {
	bun.BaseModel `bun:"table:name_kinds,alias:nk"`

	Key   string `bun:"key,pk"`
	Kind  string `bun:"kind,pk"`
	Files int    `bun:"files"`
}

type assignmentRow struct {
	bun.BaseModel `bun:"table:file_tags,alias:a"`

	FileID     int64   `bun:"file_id,pk"`
	TagID      int64   `bun:"tag_id,pk"`
	State      string  `bun:"state"`
	Confidence float32 `bun:"confidence"`
	Producers  string  `bun:"producers"`
	UpdatedAt  int64   `bun:"updated_at"`
}

func (r assignmentRow) assignment() c.TagAssignment {
	return c.TagAssignment{
		File:       c.FileID(r.FileID),
		Tag:        c.TagID(r.TagID),
		State:      c.TagState(r.State),
		Confidence: r.Confidence,
		Producers:  fromJSON[[]string](r.Producers),
		UpdatedAt:  fromNanos(r.UpdatedAt),
	}
}

func newAssignmentRow(a c.TagAssignment) assignmentRow {
	return assignmentRow{
		FileID:     int64(a.File),
		TagID:      int64(a.Tag),
		State:      string(a.State),
		Confidence: a.Confidence,
		Producers:  toJSON(a.Producers),
		UpdatedAt:  nanos(a.UpdatedAt),
	}
}

type reviewRow struct {
	bun.BaseModel `bun:"table:review_items"`

	ID         int64   `bun:"id,pk,autoincrement"`
	FileID     int64   `bun:"file_id"`
	Kind       string  `bun:"kind"`
	Type       string  `bun:"type"`
	Candidates string  `bun:"candidates"`
	Raw        string  `bun:"raw"`
	Proposed   string  `bun:"proposed"`
	Key        string  `bun:"key"`
	Score      float32 `bun:"score"`
	KindSource string  `bun:"kind_source"`
}

func (r reviewRow) item() c.ReviewItem {
	return c.ReviewItem{
		ID:         c.ReviewID(r.ID),
		File:       c.FileID(r.FileID),
		Kind:       c.ReviewKind(r.Kind),
		Type:       c.TagType(r.Type),
		Candidates: fromJSON[[]c.TagAssignment](r.Candidates),
		Raw:        fromJSON[[]c.RawTag](r.Raw),
		Proposed:   fromJSON[*c.Tag](r.Proposed),
		Key:        r.Key,
		Score:      r.Score,
		KindSource: c.KindSource(r.KindSource),
	}
}

func newReviewRow(file c.FileID, item c.ReviewItem) reviewRow {
	return reviewRow{
		FileID:     int64(file),
		Kind:       string(item.Kind),
		Type:       string(item.Type),
		Candidates: toJSON(item.Candidates),
		Raw:        toJSON(item.Raw),
		Proposed:   toJSON(item.Proposed),
		Key:        item.Key,
		Score:      item.Score,
		KindSource: string(item.KindSource),
	}
}

// ---- jobs ----

type jobRow struct {
	bun.BaseModel `bun:"table:jobs,alias:j"`

	ID        int64  `bun:"id,pk,autoincrement"`
	FileID    int64  `bun:"file_id"`
	Kind      string `bun:"kind"`
	Producer  string `bun:"producer"`
	Model     string `bun:"model"`
	Arg       string `bun:"arg"`
	Priority  int    `bun:"priority"`
	Rank      int    `bun:"rank_in_file"`
	State     string `bun:"state"`
	Attempts  int    `bun:"attempts"`
	NotBefore int64  `bun:"not_before"`
	Suspect   bool   `bun:"suspect"`
	LastError string `bun:"last_error"`
	Aside     bool   `bun:"aside"`
	// FileCreated is when the job's file was created, copied from files so
	// that the take order has an index; Ensure sets it.
	FileCreated int64 `bun:"file_created"`
}

func (r jobRow) job() c.Job {
	return c.Job{
		ID:        c.JobID(r.ID),
		File:      c.FileID(r.FileID),
		Kind:      c.JobKind(r.Kind),
		Producer:  r.Producer,
		Model:     r.Model,
		Arg:       r.Arg,
		Priority:  c.Priority(r.Priority),
		Rank:      r.Rank,
		State:     c.JobState(r.State),
		Attempts:  r.Attempts,
		NotBefore: fromNanos(r.NotBefore),
		Suspect:   r.Suspect,
		LastError: r.LastError,
		Aside:     r.Aside,
	}
}

// newJobRow is a job as Ensure first stores it: pending and untried.
func newJobRow(j c.Job) jobRow {
	return jobRow{
		FileID:    int64(j.File),
		Kind:      string(j.Kind),
		Producer:  j.Producer,
		Model:     j.Model,
		Arg:       j.Arg,
		Priority:  int(j.Priority),
		Rank:      j.Rank,
		State:     string(c.JobPending),
		NotBefore: nanos(j.NotBefore),
	}
}

// ---- pins ----

type pinRow struct {
	bun.BaseModel `bun:"table:pins,alias:pn"`

	ID        int64  `bun:"id,pk,autoincrement"`
	Kind      string `bun:"kind"`
	DirID     int64  `bun:"dir_id,nullzero"`
	FileID    int64  `bun:"file_id,nullzero"`
	Path      string `bun:"path"`
	Label     string `bun:"label"`
	Icon      string `bun:"icon"`
	Tint      string `bun:"tint"`
	Position  int    `bun:"position"`
	CreatedAt int64  `bun:"created_at"`
}

func (r pinRow) pin() c.Pin {
	return c.Pin{
		ID:       c.PinID(r.ID),
		Kind:     c.PinKind(r.Kind),
		Dir:      c.DirID(r.DirID),
		File:     c.FileID(r.FileID),
		Path:     r.Path,
		Label:    r.Label,
		Icon:     r.Icon,
		Tint:     r.Tint,
		Position: r.Position,
		Created:  fromNanos(r.CreatedAt),
	}
}

// paletteRow is a file's palette and the version that made it (ADR 0057).
type paletteRow struct {
	bun.BaseModel `bun:"table:palettes,alias:pl"`

	FileID  int64 `bun:"file_id,pk"`
	Version int   `bun:"version"`
}

// paletteColourRow is one colour of a palette; Rank 0 has the largest
// share.
type paletteColourRow struct {
	bun.BaseModel `bun:"table:palette_colours,alias:pc"`

	FileID int64 `bun:"file_id,pk"`
	Rank   int   `bun:"rank,pk"`
	L      int   `bun:"l"`
	A      int   `bun:"a"`
	B      int   `bun:"b"`
	Share  int   `bun:"share"`
	Cell   int   `bun:"cell"`
}
