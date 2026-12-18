package app

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/capabilities"
	"reflib/internal/conv"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// CommandLine answers smidja's commands (ADR 0028) over the app's local
// channel: the owner at a terminal. It answers only the commands
// capabilities.json gives smidja, whatever MCP's access is. It reads and
// writes what the window does, through the reads and writes the
// assistants use, in the owner's scope: no never-send rule, no sent
// list, full paths. No command touches a file of the owner's; each write
// is one step of undo.
type CommandLine struct{ a *Assistant }

// NewCommandLine is the command line over the core.
func NewCommandLine(k *Core) *CommandLine { return &CommandLine{a: &Assistant{k: k, owner: true}} }

// Serve reads one request and writes its reply, one line each.
func (cl *CommandLine) Serve(ctx context.Context, r *bufio.Reader, w io.Writer) {
	reply := shape.Reply{Shape: shape.Version}
	var req instance.Request
	if err := json.NewDecoder(io.LimitReader(r, instance.RequestMax)).Decode(&req); err != nil {
		reply.Error = mcp.Fail(mcp.CodeInvalid, "the request could not be read")
	} else if data, err := cl.Run(ctx, req); err != nil {
		reply.Error = mcp.ErrorOf(err)
		if reply.Error.Code == mcp.CodeInternal {
			logger.Error("smidja command failed", "command", req.Command, "err", err)
		}
	} else {
		reply.Data = data
	}
	if err := instance.WriteLine(w, reply); err != nil {
		logger.Error("smidja command: the reply", "command", req.Command, "err", err)
	}
}

// Run answers one command capabilities.json gives smidja; any other is
// refused. A command naming an extension's call makes that extension's
// writes (commandextensions.go).
func (cl *CommandLine) Run(ctx context.Context, req instance.Request) (any, error) {
	if !capabilities.Allows(capabilities.CLI, req.Command) {
		return nil, &mcp.Error{Code: mcp.CodeInvalid, Message: "no such command", Name: req.Command}
	}
	ctx, err := cl.inCall(extensions.FromCLI(ctx), req)
	if err != nil {
		return nil, err
	}
	return cl.answer(ctx, req)
}

// answer answers one command smidja may use.
func (cl *CommandLine) answer(ctx context.Context, req instance.Request) (any, error) {
	a := cl.a
	switch req.Command {
	case instance.CmdList:
		return cl.list(ctx, req)
	case instance.CmdFind:
		return a.Search(ctx, mcp.SearchArgs{
			Query: req.Query, Folder: req.Path, Sort: req.Sort, Collection: req.Collection, Offset: req.Offset, Limit: req.Limit,
		})
	case instance.CmdInfo:
		return a.File(ctx, mcp.FileArgs{File: req.Path})
	case instance.CmdTags:
		if req.Tag != "" {
			return cl.tagFiles(ctx, req.Tag)
		}
		return a.Tags(ctx, mcp.ListTagsArgs{Kind: req.Kind})
	case instance.CmdSimilar:
		return a.Similar(ctx, mcp.SimilarArgs{File: req.Path, By: req.By, Limit: req.Limit})
	case instance.CmdTagAdd:
		return a.AddTags(ctx, mcp.TagWriteArgs{Files: req.Files, Tags: tagsOf(req)})
	case instance.CmdTagRm:
		return a.RemoveTags(ctx, mcp.TagWriteArgs{Files: req.Files, Tags: tagsOf(req)})
	case instance.CmdStatus:
		return a.Status(ctx)
	case instance.CmdAnswer, instance.CmdDescribe, instance.CmdCollections, instance.CmdCollectionAdd:
		return cl.more(ctx, req)
	case instance.CmdRestore:
		return cl.restore(req)
	case instance.CmdExtensions, instance.CmdExtensionsOn, instance.CmdExtensionsOff:
		return cl.extensionsOf(ctx, req)
	}
	return nil, &mcp.Error{Code: mcp.CodeInvalid, Message: "no such command", Name: req.Command}
}

// list is a library folder as the browser shows it with no filter: its
// subfolders in the library, unless listed below, and its files in the
// folder's order. A folder outside the library is refused (ADR 0028).
func (cl *CommandLine) list(ctx context.Context, req instance.Request) (shape.Listing, error) {
	s, err := cl.a.scope(ctx)
	if err != nil {
		return shape.Listing{}, err
	}
	d, err := s.folderNamed(ctx, req.Path)
	if err != nil {
		return shape.Listing{}, err
	}
	order, err := cl.orderOf(ctx, d, req.Sort)
	if err != nil {
		return shape.Listing{}, err
	}
	q, _, _, err := cl.a.k.TagFilterQuery(ctx, api.Filter{Dirs: []int64{int64(d.ID)}, Recursive: req.Below, Order: order})
	if err != nil {
		return shape.Listing{}, err
	}
	res, err := cl.a.k.Listed(ctx, q)
	if err != nil {
		return shape.Listing{}, err
	}
	out := shape.Listing{Folder: s.folder(d), Below: req.Below, Folders: []shape.Folder{}}
	if !req.Below {
		if out.Folders, err = cl.subfolders(ctx, s, d); err != nil {
			return shape.Listing{}, err
		}
	}
	out.Files, err = s.refs(ctx, conv.Typed[c.FileID](res.IDs))
	return out, err
}

// subfolders are the folders in the library the browser shows in a
// folder, in its order.
func (cl *CommandLine) subfolders(ctx context.Context, s *assistantScope, d c.Dir) ([]shape.Folder, error) {
	kids, err := cl.a.k.ShownChildren(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	kids = slices.DeleteFunc(kids, func(k c.Dir) bool { return !k.Library || k.Missing })
	return conv.Map(kids, s.folder), nil
}

// folder is a folder as a listing names it.
func (s *assistantScope) folder(d c.Dir) shape.Folder {
	return shape.Folder{Path: s.shown(d.Path), Name: d.Name, FullPath: d.Path}
}

// orderOf is the order a listing asks for: a key by name, else the
// folder's own order, else the default one.
func (cl *CommandLine) orderOf(ctx context.Context, d c.Dir, key string) ([]api.SortBy, error) {
	if key != "" {
		return listOrder(key)
	}
	if len(d.Order) > 0 {
		return browse.OrderOut(d.Order), nil
	}
	return readOffered(ctx, cl.a.k.Lib, keyDefaultOrder, isOrder, browse.OrderOut(c.DefaultOrder))
}

// listOrder is the order of a key smidja names: names and kinds A to Z,
// dates and sizes the newest and largest first, as the browser's
// columns sort on a first click.
func listOrder(key string) ([]api.SortBy, error) {
	if key == "added" {
		key = string(c.SortCreated)
	}
	k := c.SortKey(key)
	switch k {
	case c.SortName, c.SortKind, c.SortExt:
		return []api.SortBy{{Key: key, Ascending: true}}, nil
	case c.SortCreated, c.SortModified, c.SortSize:
		return []api.SortBy{{Key: key}}, nil
	}
	return nil, &mcp.Error{Code: mcp.CodeInvalid, Message: "sort by added, modified, name, size, kind or ext", Name: key}
}

// tagFiles is a tag and the files carrying it, by name.
func (cl *CommandLine) tagFiles(ctx context.Context, name string) (shape.TagFiles, error) {
	detail, err := cl.a.Tag(ctx, mcp.TagArgs{Name: name})
	if err != nil {
		return shape.TagFiles{}, err
	}
	s, err := cl.a.scope(ctx)
	if err != nil {
		return shape.TagFiles{}, err
	}
	v, err := cl.a.vocabIn(ctx, s, s.base)
	if err != nil {
		return shape.TagFiles{}, err
	}
	id, err := v.named(name)
	if err != nil {
		return shape.TagFiles{}, err
	}
	q := s.limited(c.Query{AllTags: []c.TagID{id}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	ids, err := cl.a.k.Lib.QueryIDs(ctx, q)
	if err != nil {
		return shape.TagFiles{}, err
	}
	files, err := s.refs(ctx, ids)
	return shape.TagFiles{Tag: detail, Files: files}, err
}

// more answers the commands that came after the first set: answering
// suggestions, asking for descriptions, and the collections.
func (cl *CommandLine) more(ctx context.Context, req instance.Request) (any, error) {
	a := cl.a
	switch req.Command {
	case instance.CmdAnswer:
		return a.AnswerSuggestions(ctx, mcp.AnswerArgs{Files: req.Files, Tag: req.Tag, Accept: !req.Reject})
	case instance.CmdDescribe:
		return a.RequestDescription(ctx, mcp.DescribeArgs{Files: req.Files})
	case instance.CmdCollectionAdd:
		return a.AddToCollection(ctx, mcp.CollectionArgs{Collection: req.Collection, Files: req.Files})
	}
	if req.Collection == "" {
		return a.Collections(ctx)
	}
	return a.Search(ctx, mcp.SearchArgs{Collection: req.Collection})
}

// tagsOf are the tags a write names: Tags, or Tag alone from an earlier
// smidja.
func tagsOf(req instance.Request) []string {
	if len(req.Tags) > 0 {
		return req.Tags
	}
	return []string{req.Tag}
}
