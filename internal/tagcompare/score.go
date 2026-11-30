package tagcompare

import (
	c "reflib/internal/contracts"
)

// Answer is a tag the owner confirmed or rejected on a file, with its kind.
type Answer struct {
	Tag       c.TagID
	Type      c.TagType
	Confirmed bool // false: rejected
}

// File is one sampled file: the owner's answers on it and the tags each of
// the two taggers would have suggested.
type File struct {
	ID        c.FileID
	Answers   []Answer
	Suggested [2][]c.TagID
}

// Tagger is what a tagger knows: the library's tags its labels name, and
// the kinds it gives at all. A tagger without labels knows every tag and
// gives every kind (nil maps).
type Tagger struct {
	Knows map[c.TagID]bool
	Gives map[c.TagType]bool
}

// knows says whether the tagger can name a tag.
func (t Tagger) knows(tag c.TagID) bool { return t.Knows == nil || t.Knows[tag] }

// gives says whether the tagger names tags of a kind.
func (t Tagger) gives(k c.TagType) bool { return t.Gives == nil || t.Gives[k] }

// Score is one tagger's score in one kind: right, the suggestions the owner
// confirmed; wrong, those the owner rejected. Found is right out of the
// kind's confirmed tags. Given is false for a kind it names nothing of.
type Score struct {
	Right int
	Wrong int
	Given bool
}

// Row is one kind of the report, or every kind compared ("" for all): the
// answers on the sampled files, the confirmed tags neither tagger knows,
// and each tagger's score.
type Row struct {
	Kind      c.TagType
	Confirmed int
	Rejected  int
	Unknown   int
	Scores    [2]Score
}

// Group names the sampled files where the taggers differ (rule 6): those
// where one tagger found a confirmed tag of a kind the other did not
// (GroupFound), or gave a rejected one the other did not (GroupWrong).
type Group struct {
	Kind   c.TagType
	What   string
	Tagger int
	Count  int
	Files  []c.FileID // the first GroupFiles of them, by ID
}

// What a group holds.
const (
	GroupFound = "found"
	GroupWrong = "wrong"
	// GroupFiles is the most files a group keeps.
	GroupFiles = 1000
)

// Report is the score per kind, the kinds' total, and the groups.
type Report struct {
	Rows   []Row
	All    Row
	Groups []Group
}

// Tally scores the files for the kinds given.
func Tally(files []File, kinds []c.TagType, taggers [2]Tagger) Report {
	rows := make(map[c.TagType]*Row, len(kinds))
	groups := map[groupKey][]c.FileID{}
	for _, k := range kinds {
		rows[k] = &Row{Kind: k, Scores: [2]Score{{Given: taggers[0].gives(k)}, {Given: taggers[1].gives(k)}}}
	}
	for _, f := range files {
		tallyFile(f, rows, groups, taggers)
	}
	return report(kinds, rows, groups)
}

// groupKey is a group by its kind, what it holds and its tagger.
type groupKey struct {
	kind   c.TagType
	what   string
	tagger int
}

// tallyFile adds one file's answers to the rows, and the file to the
// groups it belongs in.
func tallyFile(f File, rows map[c.TagType]*Row, groups map[groupKey][]c.FileID, taggers [2]Tagger) {
	gave := [2]map[c.TagID]bool{set(f.Suggested[0]), set(f.Suggested[1])}
	in := map[groupKey]bool{}
	for _, a := range f.Answers {
		row := rows[a.Type]
		if row == nil {
			continue
		}
		count(row, a, gave, taggers)
		for t := range 2 {
			if gave[t][a.Tag] && !gave[1-t][a.Tag] {
				in[groupKey{a.Type, whatOf(a), t}] = true
			}
		}
	}
	for k := range in {
		groups[k] = append(groups[k], f.ID)
	}
}

// count adds one answer to its row.
func count(row *Row, a Answer, gave [2]map[c.TagID]bool, taggers [2]Tagger) {
	if !a.Confirmed {
		row.Rejected++
	} else {
		row.Confirmed++
		if !taggers[0].knows(a.Tag) && !taggers[1].knows(a.Tag) {
			row.Unknown++
		}
	}
	for t := range 2 {
		switch {
		case !gave[t][a.Tag]:
		case a.Confirmed:
			row.Scores[t].Right++
		default:
			row.Scores[t].Wrong++
		}
	}
}

func whatOf(a Answer) string {
	if a.Confirmed {
		return GroupFound
	}
	return GroupWrong
}

// report puts the rows in the order of the kinds, sums them, and lists the
// groups in the same order, found before wrong, the first tagger first.
func report(kinds []c.TagType, rows map[c.TagType]*Row, groups map[groupKey][]c.FileID) Report {
	out := Report{Rows: make([]Row, 0, len(kinds)), Groups: []Group{}}
	out.All.Scores = [2]Score{{Given: true}, {Given: true}}
	for _, k := range kinds {
		r := *rows[k]
		out.Rows = append(out.Rows, r)
		out.All.Confirmed += r.Confirmed
		out.All.Rejected += r.Rejected
		out.All.Unknown += r.Unknown
		for t := range 2 {
			out.All.Scores[t].Right += r.Scores[t].Right
			out.All.Scores[t].Wrong += r.Scores[t].Wrong
		}
		for _, what := range []string{GroupFound, GroupWrong} {
			for t := range 2 {
				if files := groups[groupKey{k, what, t}]; len(files) > 0 {
					out.Groups = append(out.Groups, Group{
						Kind: k, What: what, Tagger: t, Count: len(files), Files: files[:min(len(files), GroupFiles)],
					})
				}
			}
		}
	}
	return out
}

func set(tags []c.TagID) map[c.TagID]bool {
	out := make(map[c.TagID]bool, len(tags))
	for _, t := range tags {
		out[t] = true
	}
	return out
}
