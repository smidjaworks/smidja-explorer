package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"reflib/internal/instance"
	"reflib/internal/shape"
)

// Plain output: one full path a line, first, so it can be piped to
// another smidja command; with --long and --tags more columns after it,
// split by tabs.

// files prints files, one a line.
func (c *call) files(files []shape.File) {
	for _, f := range files {
		c.line(c.fileLine(f))
	}
}

// fileLine is a file's line: its path, and the columns the flags ask for.
func (c *call) fileLine(f shape.File) string {
	cols := []string{f.FullPath}
	if c.has("--long") {
		cols = append(cols, f.Kind, strconv.FormatInt(f.Size, 10), localTime(f.Modified))
	}
	if c.has("--tags") {
		cols = append(cols, joinNames(f.Tags))
	}
	return strings.Join(cols, "\t")
}

// localTime is an RFC 3339 time in this machine's time, to the minute.
func localTime(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.Local().Format("2006-01-02 15:04")
}

// joinNames joins names with a comma and a space.
func joinNames(names []string) string { return strings.Join(names, ", ") }

// line prints one line.
func (c *call) line(s string) { _, _ = fmt.Fprintln(c.out, s) }

// field prints a name and a value, when there is a value.
func (c *call) field(name, value string) {
	if value != "" {
		c.line(name + ": " + value)
	}
}

func showListing(c *call, l shape.Listing) {
	for _, d := range l.Folders {
		c.line(strings.TrimRight(d.FullPath, `\/`) + string(os.PathSeparator))
	}
	c.files(l.Files)
}

func showDetail(c *call, d shape.FileDetail) {
	f := d.File
	c.field("path", f.FullPath)
	c.field("kind", f.Kind)
	c.field("size", strconv.FormatInt(f.Size, 10))
	if f.Width > 0 {
		c.field("pixels", fmt.Sprintf("%d x %d", f.Width, f.Height))
	}
	c.field("added", localTime(f.Added))
	c.field("modified", localTime(f.Modified))
	c.field("tags", joinNames(tagsBy(d.Tags)))
	c.field("suggested", joinNames(suggested(d.Suggestions)))
	showDescription(c, d.Description)
	c.field("palette", joinNames(swatches(d.Palette)))
	showSources(c, d.Sources)
	c.field("note", d.Note)
	showSequence(c, d.Sequence)
}

func showSequence(c *call, s *shape.Sequence) {
	if s == nil {
		return
	}
	step := fmt.Sprintf("%s, step %d of %d", s.Name, s.Step, s.Of)
	if s.Role != "" {
		step += " (" + s.Role + ")"
	}
	c.field("sequence", step)
}

// tagsBy are a file's tags, each with how it came on.
func tagsBy(tags []shape.FileTag) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = fmt.Sprintf("%s (%s, %s)", t.Name, t.Kind, t.By)
	}
	return out
}

// suggested are a file's suggestions with their confidence.
func suggested(tags []shape.Suggested) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = fmt.Sprintf("%s (%s, %.0f%%)", t.Name, t.Kind, t.Confidence*100)
	}
	return out
}

// swatches are a palette's colours with their shares.
func swatches(palette []shape.Swatch) []string {
	out := make([]string, len(palette))
	for i, s := range palette {
		out[i] = fmt.Sprintf("%s %.0f%%", s.Hex, s.Share*100)
	}
	return out
}

func showDescription(c *call, d *shape.Description) {
	if d == nil {
		return
	}
	c.field("description", d.Text)
	for _, f := range d.Fields {
		c.line("  " + f.Name + ": " + f.Value)
	}
	c.field("described by", d.Model)
}

func showSources(c *call, s *shape.Sources) {
	if s == nil {
		return
	}
	c.field("origin", s.Origin)
	for _, p := range s.Posts {
		c.field("post", strings.Join(nonEmpty(p.Site, p.Artist, p.URL), " "))
	}
	c.field("batch", s.Batch)
}

// nonEmpty are the values that are not empty.
func nonEmpty(values ...string) []string {
	out := []string{}
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func showTags(c *call, page shape.Tags) {
	for _, t := range page.Tags {
		c.line(fmt.Sprintf("%d\t%s\t%s", t.Uses, t.Kind, t.Name))
	}
}

func showTagFiles(c *call, tf shape.TagFiles) {
	c.files(tf.Files)
}

func showSimilar(c *call, s shape.Similar) {
	for _, f := range s.Files {
		c.line(c.fileLine(f.File) + "\t" + strconv.FormatFloat(f.Likeness, 'f', 3, 64))
	}
}

// wrote says what a write did.
func (c *call) wrote(cmd string, w shape.Write) {
	verb := "added to"
	if cmd == instance.CmdTagRm {
		verb = "taken off"
	}
	c.line(fmt.Sprintf("%s: %s %d files, %d changed", joinNames(w.Tags), verb, w.Files, w.Changed))
}

// answered says what answering a suggestion did.
func (c *call) answered(w shape.Write, rejected bool) {
	verb := "accepted on"
	if rejected {
		verb = "rejected on"
	}
	c.line(fmt.Sprintf("%s: %s %d files, %d changed", joinNames(w.Tags), verb, w.Files, w.Changed))
}

// describeAnswer is what smidja describe is answered: how many files went
// first in the line. Its shape is MCP's own (request_description).
type describeAnswer struct {
	Queued int `json:"queued"`
}

func showDescribe(c *call, d describeAnswer) {
	c.line(fmt.Sprintf("%d files put first in the description line", d.Queued))
}

func showCollections(c *call, cs shape.Collections) {
	for _, col := range cs.Collections {
		c.line(fmt.Sprintf("%d\t%s", col.Files, col.Name))
	}
}

func showCollected(c *call, w shape.CollectionWrite) {
	c.line(fmt.Sprintf("%s: %d files put in, %d of them new", w.Collection, w.Files, w.Changed))
}

func showStatus(c *call, s shape.Status) {
	lib := s.Library
	c.line(fmt.Sprintf("%s %s, shape %d: %d files in %d library folders", lib.App, lib.Version, lib.Shape, lib.Files, len(lib.Folders)))
	for _, f := range lib.Folders {
		c.line(fmt.Sprintf("  %s\t%d", f.Name, f.Files))
	}
	c.line(fmt.Sprintf("read: vectors %.0f%%, descriptions %.0f%%, palettes %.0f%%",
		lib.Ready.Vectors*100, lib.Ready.Descriptions*100, lib.Ready.Palettes*100))
	c.line("light work: " + strings.Join(nonEmpty(s.Light, s.Reason), " "))
	c.line("models: " + strings.Join(nonEmpty(s.Heavy, s.HeavyReason), " "))
	c.field("until", localTime(s.Until))
	c.field("paused", joinNames(s.PausedKinds))
	for _, j := range s.Jobs {
		c.line(jobLine(j))
	}
}

// jobLine is one line of the Queue.
func jobLine(j shape.Job) string {
	model := j.Model
	if model == "" {
		model = j.Role
	}
	name := strings.Join(nonEmpty(j.Kind, model), " ")
	count := strconv.Itoa(j.Done)
	if j.Total > 0 {
		count += "/" + strconv.Itoa(j.Total)
	}
	return strings.Join([]string{name, strings.Join(nonEmpty(j.State, j.Reason), " "), count}, "\t")
}
