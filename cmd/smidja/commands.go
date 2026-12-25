package main

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/instance"
	"reflib/internal/search"
	"reflib/internal/shape"
)

// The flags several commands share.
var (
	flagJSON = flagSpec{names: []string{"--json"}}
	flagTags = flagSpec{names: []string{"--tags", "-t"}}
	flagLong = flagSpec{names: []string{"--long", "-l"}}
	flagSort = flagSpec{names: []string{"--sort", "-s"}, valued: true}
	flagLim  = flagSpec{names: []string{"-n", "--limit"}, valued: true}
)

// commands are smidja's commands but mcp, in the order smidja help lists them:
// each one capabilities.json gives smidja, by its name there (a test holds
// them to the file).
var commands = []command{
	{
		name: "ls", usage: "smidja ls [folder] [-r] [--tags] [--long] [--sort added|modified|name|size|kind|ext] [--json]",
		flags: []flagSpec{{names: []string{"-r", "--recursive"}}, flagTags, flagLong, flagSort, flagJSON},
		max:   1, run: runList,
	},
	{
		name: "find", usage: "smidja find <search line> [--folder <folder>] [--collection <name>] [--sort added|modified|name|size|match] [-n <count>] [--offset <count>] [--tags] [--long] [--json]",
		flags: []flagSpec{
			{names: []string{"--folder", "-f"}, valued: true},
			{names: []string{"--collection", "-c"}, valued: true},
			flagSort, flagLim,
			{names: []string{"--offset"}, valued: true},
			flagTags, flagLong, flagJSON,
		},
		min: 1, max: -1, loose: true, run: runFind,
	},
	{name: "info", usage: "smidja info <file> [--json]", flags: []flagSpec{flagJSON}, min: 1, max: 1, run: runInfo},
	{
		name: "tags", usage: "smidja tags [name] [--kind <kind>] [--tags] [--long] [--json]",
		flags: []flagSpec{{names: []string{"--kind", "-k"}, valued: true}, flagTags, flagLong, flagJSON}, max: 1, run: runTags,
	},
	{
		name: "similar", usage: "smidja similar <file> [--by look|palette|layout] [-n 50] [--tags] [--json]",
		flags: []flagSpec{{names: []string{"--by"}, valued: true}, flagLim, flagTags, flagLong, flagJSON},
		min:   1, max: 1, run: runSimilar,
	},
	{name: "tag add", usage: "smidja tag add <tag>[,<tag>...] <file>... (- reads the files from standard input) [--json]", flags: []flagSpec{flagJSON}, min: 2, max: -1, run: runTagAdd},
	{name: "tag rm", usage: "smidja tag rm <tag> <file>... (- reads the files from standard input) [--json]", flags: []flagSpec{flagJSON}, min: 2, max: -1, run: runTagRm},
	{name: "status", usage: "smidja status [--json]", flags: []flagSpec{flagJSON}, run: runStatus},
	{
		name: "answer", usage: "smidja answer <tag> <file>... [--reject] (- reads the files from standard input) [--json]",
		flags: []flagSpec{{names: []string{"--reject"}}, flagJSON}, min: 2, max: -1, run: runAnswer,
	},
	{name: "describe", usage: "smidja describe <file>... (- reads the files from standard input) [--json]", flags: []flagSpec{flagJSON}, min: 1, max: -1, run: runDescribe},
	{name: "collections", usage: "smidja collections [name] [--tags] [--long] [--json]", flags: []flagSpec{flagTags, flagLong, flagJSON}, max: 1, run: runCollections},
	{name: "collection add", usage: "smidja collection add <collection> <file>... (- reads the files from standard input) [--json]", flags: []flagSpec{flagJSON}, min: 2, max: -1, run: runCollectionAdd},
	{
		name: "restore", usage: restoreUsage,
		flags: []flagSpec{{names: []string{"--list"}}, {names: []string{"--cancel"}}, flagJSON},
		max:   1, run: runRestore,
	},
	{name: "extensions list", usage: "smidja extensions list [--json]", flags: []flagSpec{flagJSON}, run: runExtensions},
	{name: "extensions on", usage: "smidja extensions on [<id>] [--json]", flags: []flagSpec{flagJSON}, max: 1, run: runExtensionsOn},
	{name: "extensions off", usage: "smidja extensions off [<id>] [--json]", flags: []flagSpec{flagJSON}, max: 1, run: runExtensionsOff},
	{
		name: "extension check", usage: checkUsage,
		flags: []flagSpec{{names: []string{"--address"}, valued: true}, {names: []string{"--key"}, valued: true}, flagJSON},
		min:   1, max: 1, run: runExtensionCheck,
	},
	{
		name: "extension pack", usage: packUsage,
		flags: []flagSpec{{names: []string{"--key"}, valued: true}, {names: []string{"--out"}, valued: true}},
		min:   1, max: 1, run: runExtensionPack,
	},
	{name: "extension keygen", usage: keygenUsage, min: 1, max: 1, run: runExtensionKeygen},
}

// restoreUsage is smidja restore's line in smidja help.
const restoreUsage = "smidja restore [--list | <time> | <copy> | --cancel] [--json]"

// commandOf is the command the arguments name, and the arguments after
// its name.
func commandOf(args []string) (command, []string, bool) {
	for _, cmd := range commands {
		words := strings.Fields(cmd.name)
		if len(args) >= len(words) && strings.Join(args[:len(words)], " ") == cmd.name {
			return cmd, args[len(words):], true
		}
	}
	return command{}, nil, false
}

// fileArg is a file as the app takes it: a word of digits alone is a ref,
// the file's number as smidja --json names it (an extension's tool knows its
// files by ref); anything else a path, full. A file here named with
// digits alone is written ./42; the word 42 alone is then refused, as it
// could mean either.
func fileArg(word string) (string, error) {
	if word == "" || strings.Trim(word, "0123456789") != "" {
		return full(word), nil
	}
	if _, err := os.Lstat(word); err == nil {
		return "", &ambiguousError{word: word}
	}
	return word, nil
}

// ambiguousError is a word of digits alone that names a file here too.
type ambiguousError struct{ word string }

func (e *ambiguousError) Error() string {
	return e.word + " is both a ref and a file here: write ./" + e.word + " for the file, or give the ref from another folder"
}

// full is a path as the app takes it: full, from the current folder.
func full(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

func runList(c *call) int {
	folder := "."
	if len(c.words) == 1 {
		folder = c.words[0]
	}
	req := instance.Request{Command: instance.CmdList, Path: full(folder), Below: c.has("-r"), Sort: c.value("--sort")}
	return do(c, req, showListing)
}

func runFind(c *call) int {
	limit, err := c.number("-n", 0)
	if err == nil {
		_, err = c.number("--offset", 1)
	}
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitUsage
	}
	offset, _ := strconv.Atoi(c.value("--offset"))
	req := instance.Request{
		Command: instance.CmdFind, Query: searchLine(c.words), Sort: c.value("--sort"),
		Collection: c.value("--collection"), Limit: limit, Offset: offset,
	}
	if c.has("--folder") {
		req.Path = full(c.value("--folder"))
	}
	return do(c, req, func(c *call, h shape.Hits) { c.files(h.Files) })
}

// searchLine is the words of find as one search line, each word a phrase or
// a name with a space again (search.Quoted).
func searchLine(words []string) string {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = search.Quoted(w)
	}
	return strings.Join(quoted, " ")
}

// unknown says which terms of the search line made it find nothing: what
// the library lacks, and values that cannot be read, which are wrong use.
func (c *call) unknown(u shape.Unknown) {
	say := func(what string, names []string, code int) {
		if len(names) > 0 {
			c.say("smidja: %s %s\n", what, joinNames(names))
			c.code = code
		}
	}
	say("the library has no tag", u.UnknownTags, exitNotFound)
	say("the library has no batch", u.UnknownBatches, exitNotFound)
	say("no such kind of file:", u.UnknownKinds, exitUsage)
	say("not a colour (write #rrggbb):", u.UnknownColours, exitUsage)
	say("not a size:", u.UnknownSizes, exitUsage)
	say("no file comes from the site", u.UnknownSites, exitNotFound)
	say("the library has no sequence", u.UnknownSequences, exitNotFound)
	say("no minus can stand before a site, a batch, a kind or a sentence:", u.NoMinus, exitUsage)
}

func runInfo(c *call) int {
	file, err := fileArg(c.words[0])
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitUsage
	}
	return do(c, instance.Request{Command: instance.CmdInfo, Path: file}, showDetail)
}

func runTags(c *call) int {
	if len(c.words) == 0 {
		return do(c, instance.Request{Command: instance.CmdTags, Kind: c.value("--kind")}, showTags)
	}
	return do(c, instance.Request{Command: instance.CmdTags, Tag: c.words[0]}, showTagFiles)
}

func runSimilar(c *call) int {
	n, err := c.number("-n", 50)
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitUsage
	}
	file, err := fileArg(c.words[0])
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitUsage
	}
	req := instance.Request{Command: instance.CmdSimilar, Path: file, By: c.value("--by"), Limit: n}
	return do(c, req, showSimilar)
}

func runTagAdd(c *call) int { return c.tagWrite(instance.CmdTagAdd) }

func runTagRm(c *call) int { return c.tagWrite(instance.CmdTagRm) }

// tagWrite puts tags on files or takes them off: one step of undo. The
// first word names the tags, split by commas.
func (c *call) tagWrite(cmd string) int {
	var tags []string
	for _, t := range strings.Split(c.words[0], ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	if len(tags) == 0 {
		c.say("smidja: no tags named\n")
		return exitUsage
	}
	return c.write(instance.Request{Command: cmd, Tag: tags[0], Tags: tags}, func(c *call, w shape.Write) { c.wrote(cmd, w) })
}

// write sends a write naming the files after its first word, or every word
// when it has none of its own: one step of undo.
func write[T any](c *call, req instance.Request, from int, show func(c *call, data T)) int {
	files, err := c.filesNamed(c.words[from:])
	var ambiguous *ambiguousError
	switch {
	case errors.As(err, &ambiguous):
		c.say("smidja: %v\n", err)
		return exitUsage
	case err != nil:
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	if len(files) == 0 {
		c.say("smidja: no files named\n")
		return exitUsage
	}
	req.Files = files
	return do(c, req, show)
}

func (c *call) write(req instance.Request, show func(c *call, data shape.Write)) int {
	return write(c, req, 1, show)
}

func runAnswer(c *call) int {
	req := instance.Request{Command: instance.CmdAnswer, Tag: c.words[0], Reject: c.has("--reject")}
	return c.write(req, func(c *call, w shape.Write) { c.answered(w, req.Reject) })
}

func runDescribe(c *call) int {
	return write(c, instance.Request{Command: instance.CmdDescribe}, 0, showDescribe)
}

func runCollections(c *call) int {
	if len(c.words) == 0 {
		return do(c, instance.Request{Command: instance.CmdCollections}, showCollections)
	}
	return do(c, instance.Request{Command: instance.CmdCollections, Collection: c.words[0]}, func(c *call, h shape.Hits) { c.files(h.Files) })
}

func runCollectionAdd(c *call) int {
	return write(c, instance.Request{Command: instance.CmdCollectionAdd, Collection: c.words[0]}, 1, showCollected)
}

// filesNamed are the files of a write, full or by ref; "-" reads one a
// line from standard input, as smidja ls and smidja find print them, the
// folders smidja ls lists passed over.
func (c *call) filesNamed(words []string) ([]string, error) {
	var out []string
	for _, w := range words {
		if w != "-" {
			file, err := fileArg(w)
			if err != nil {
				return nil, err
			}
			out = append(out, file)
			continue
		}
		lines := bufio.NewScanner(c.in)
		lines.Buffer(make([]byte, 64<<10), 1<<20)
		for lines.Scan() {
			line := strings.TrimSpace(strings.SplitN(lines.Text(), "\t", 2)[0])
			if line != "" && !os.IsPathSeparator(line[len(line)-1]) {
				file, err := fileArg(line)
				if err != nil {
					return nil, err
				}
				out = append(out, file)
			}
		}
		if err := lines.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func runStatus(c *call) int { return do(c, instance.Request{Command: instance.CmdStatus}, showStatus) }
