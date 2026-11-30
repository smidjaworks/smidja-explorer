package app

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"reflib/internal/merge"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The census of the taggers' names (ADR 0047 §3): how many library files
// each name's key is on at a confidence of 0.5 or more, from the counted
// taggers' evidence, streamed a page of files at a time. The store holds
// the 20-file gate with it: a new general name that only taggers give is
// written to review once its key is on contracts.CensusMin files. A key
// that reaches the gate has its files marked for the merge, found in a
// second stream.
//
// The name census (ADR 0049 §11) counts in the same run, per key, the
// library files on which a source states a kind: namespaced sidecar tags,
// artists and people the sources claim, creators, the taggers'
// namespaces. It fills name_kinds, which the merge guesses a bare name's
// kind from and puts aliases under suspicion with.

const (
	// censusEvery is how many files the taggers write evidence for before
	// the census runs again.
	censusEvery = 5_000
	// censusPage is how many files one read of the stream takes.
	censusPage = 500
	// censusAt is the confidence from which a file counts for a key.
	censusAt = 0.5
	// settingCensus holds the version of the counted taggers the census was
	// last made with; another runs it again.
	settingCensus = "census.models"
	// settingWaiting holds how many general names the last census found
	// under the gate: review's "waiting" count.
	settingWaiting = "census.waiting"
	// namesVersion is the version of the name census, kept with the
	// counted taggers': another counts again.
	namesVersion = "names:1"
)

// statingProducers are the producers whose evidence can state a name's
// kind, in the order the name census reads them.
var statingProducers = []string{
	c.ProducerSidecar, c.ProducerFilename, c.ProducerOrigin, c.ProducerSourcePost, c.ProducerMetadata, c.ProducerTagger,
}

// Census runs the census in the background. The zero value is not usable;
// call NewCensus.
type Census struct {
	lib   c.Library
	roles func() *models.Registry
	// Held says whether background work is held; nil holds never. Set it before Start.
	Held func() bool
	// Counted is told after each census: the count of names waiting may
	// have changed. nil tells no one. Set it before Start.
	Counted func()
	// NamesCounted is told after each name census: the aliases under
	// suspicion may have changed. nil tells no one. Set it before Start.
	NamesCounted func()
	// Line is the census' line of the Queue. nil reports to no one.
	Line *JobLine

	wake chan struct{}
	life group

	mu    sync.Mutex
	since int  // files tagged since the last census
	due   bool // run at the next wake
}

func NewCensus(lib c.Library, roles func() *models.Registry) *Census {
	return &Census{lib: lib, roles: roles, wake: make(chan struct{}, 1)}
}

// Start runs the census when the taggers changed since the last one, then
// each time it is due.
func (s *Census) Start() { s.life.Go(s.loop) }

// Stop ends it between two pages and waits for it.
func (s *Census) Stop() { s.life.Stop() }

// Tagged counts files a tagger wrote evidence for; every censusEvery the
// census runs again.
func (s *Census) Tagged(n int) {
	s.mu.Lock()
	s.since += n
	due := s.since >= censusEvery
	if due {
		s.since, s.due = 0, true
	}
	since := s.since
	s.mu.Unlock()
	s.tagged(since)
	if due {
		s.kick()
	}
}

// Drained says the taggers' jobs ran out: the files tagged since the last
// census are counted now, however few, so a small library, or the last
// files of a large one, does not wait for censusEvery more before its new
// names reach review.
func (s *Census) Drained() {
	s.mu.Lock()
	due := s.since > 0
	if due {
		s.since, s.due = 0, true
	}
	s.mu.Unlock()
	if due {
		s.kick()
	}
}

// RolesChanged has the census look whether the counted taggers changed.
func (s *Census) RolesChanged(*models.Registry) { s.kick() }

func (s *Census) kick() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Census) loop(ctx context.Context) {
	for {
		if err := s.maybeRun(ctx); err != nil && ctx.Err() == nil {
			log.Printf("census: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		}
	}
}

// maybeRun runs the census when it is due or the counted taggers changed.
func (s *Census) maybeRun(ctx context.Context) error {
	rules := taggerRules(s.roles())
	version := rules.Version() + "|" + namesVersion
	raw, ok, err := s.lib.Setting(ctx, settingCensus)
	if err != nil {
		return err
	}
	var stored string
	same := ok && json.Unmarshal([]byte(raw), &stored) == nil && stored == version
	s.mu.Lock()
	due := s.due || !same
	s.due = false
	s.mu.Unlock()
	if !due {
		return nil
	}
	s.Line.Start(0)
	err = s.Run(ctx, rules)
	s.Line.End(err)
	if err != nil {
		return err
	}
	value, _ := json.Marshal(version)
	return s.lib.PutSetting(ctx, settingCensus, string(value))
}

// taggerRules are the merge's rules with the counted taggers only.
func taggerRules(reg *models.Registry) merge.Rules {
	r := merge.DefaultRules()
	for _, m := range MergeModels(reg) {
		if m.Producer == c.ProducerTagger {
			r.Models = append(r.Models, m)
		}
	}
	return r
}

// Run counts the keys, stores the count, and marks for the merge the
// files of the keys that reached the gate with it; then counts the stated
// kinds of the names.
func (s *Census) Run(ctx context.Context, rules merge.Rules) error {
	if err := s.runTaggers(ctx, rules); err != nil {
		return err
	}
	return s.runNames(ctx, rules)
}

// runTaggers is the census of the taggers' names.
func (s *Census) runTaggers(ctx context.Context, rules merge.Rules) error {
	counts, kinds := map[string]int{}, map[string]c.TagType{}
	err := s.walk(ctx, rules, func(_ c.FileID, names []censusName) {
		for _, n := range names {
			counts[n.key]++
			kinds[n.key] = n.kind
		}
	})
	if err != nil {
		return err
	}
	if err := s.putWaiting(ctx, counts, kinds); err != nil {
		return err
	}
	crossed, err := s.crossing(ctx, counts)
	if err != nil {
		return err
	}
	if err := s.lib.ReplaceCensus(ctx, counts); err != nil {
		return err
	}
	log.Printf("census: %d keys counted, %d reached %d files", len(counts), len(crossed), c.CensusMin)
	s.Line.Made(len(crossed))
	if len(crossed) == 0 {
		return nil
	}
	return s.markCrossed(ctx, rules, crossed)
}

// crossing are the keys at the gate now that were under it before.
func (s *Census) crossing(ctx context.Context, counts map[string]int) (map[string]bool, error) {
	var at []string
	for k, n := range counts {
		if n >= c.CensusMin {
			at = append(at, k)
		}
	}
	before, err := s.lib.CensusCounts(ctx, at)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, k := range at {
		if before[k] < c.CensusMin {
			out[k] = true
		}
	}
	return out, nil
}

// markCrossed marks the files of the crossing keys for the merge.
func (s *Census) markCrossed(ctx context.Context, rules merge.Rules, crossed map[string]bool) error {
	var files []c.FileID
	err := s.walk(ctx, rules, func(f c.FileID, names []censusName) {
		for _, n := range names {
			if crossed[n.key] {
				files = append(files, f)
				return
			}
		}
	})
	if err != nil {
		return err
	}
	return s.lib.MarkMergeDue(ctx, files, false)
}

// walk streams the taggers' evidence a page of files at a time and hands
// each file's keys at censusAt or more, held between two pages.
func (s *Census) walk(ctx context.Context, rules merge.Rules, each func(c.FileID, []censusName)) error {
	empty := merge.NewVocabulary(nil, nil, nil)
	after := c.FileID(0)
	for turn(ctx, s.Held) {
		rows, err := s.lib.EvidenceAfter(ctx, c.ProducerTagger, after, censusPage)
		if err != nil || len(rows) == 0 {
			return err
		}
		for start := 0; start < len(rows); {
			end := start
			for end < len(rows) && rows[end].File == rows[start].File {
				end++
			}
			each(rows[start].File, censusNames(rows[start:end], empty, rules))
			start = end
		}
		after = rows[len(rows)-1].File
	}
	return ctx.Err()
}

// censusName is a name's key and the kind its tagger proposes.
type censusName struct {
	key  string
	kind c.TagType
}

// censusNames are a file's names at censusAt or more, each once: every
// name is new to an empty vocabulary, so each is one candidate with the
// confidence of every tagger together.
func censusNames(rows []c.Evidence, empty *merge.Vocabulary, rules merge.Rules) []censusName {
	var out []censusName
	for _, cand := range merge.Candidates(rows, empty, rules) {
		if cand.Confidence >= censusAt {
			out = append(out, censusName{cand.Key, cand.Type})
		}
	}
	return out
}

// putWaiting stores how many general names no tag has are under the gate,
// and tells Counted.
func (s *Census) putWaiting(ctx context.Context, counts map[string]int, kinds map[string]c.TagType) error {
	v, err := readVocabulary(ctx, s.lib)
	if err != nil {
		return err
	}
	n := 0
	for key, files := range counts {
		if files < c.CensusMin && waitingKind(kinds[key]) && !known(v, key) {
			n++
		}
	}
	value, _ := json.Marshal(n)
	if err := s.lib.PutSetting(ctx, settingWaiting, string(value)); err != nil {
		return err
	}
	if s.Counted != nil {
		s.Counted()
	}
	return nil
}

// waitingKind says whether a name of the kind waits for the gate: a
// general name, or one whose kind is not known.
func waitingKind(kind c.TagType) bool { return kind == "" || kind == c.TagGeneral }

// known says whether a tag or an alias has the key, or it is ignored.
func known(v *merge.Vocabulary, key string) bool {
	_, ok := v.Lookup(key, "")
	return ok || v.Ignored(key)
}

// waitingNames is how many general names the last census found under the
// gate; 0 before any.
func waitingNames(ctx context.Context, lib c.SettingsStore) (int, error) {
	return readSettingOr(ctx, lib, settingWaiting, 0)
}
