package app

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"reflib/internal/app/feature/extensions"
	"reflib/internal/conv"
	"reflib/internal/extensions/canvas"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// The reads of a canvas's bridge (ADR 0072, stage 6; the explorer profile
// §8): search, similar and tags.list, the operations the assistants and
// smidja have, answered through the assistants' scope (the never-send
// rules, nothing hidden, nothing the window does not show marked NSFW)
// kept to the extension's library folders. The answers are the
// assistants' shapes: a file by its ref and its path from its library
// folder down, never a full path.

// bridgeReadMost is the most files or tags one read answers with.
const bridgeReadMost = mcp.PageMax

// extensionBridgeRead answers one read of the bridge for an extension of
// scope, and names the files it answered with.
func (k *Core) extensionBridgeRead(ctx context.Context, scope []c.DirID, op string, args json.RawMessage) (any, []int64, error) {
	a := &Assistant{k: k, extension: true, within: scope}
	if len(args) == 0 {
		args = json.RawMessage(`{}`)
	}
	value, files, err := a.bridgeRead(ctx, op, args)
	return value, files, bridgeError(err)
}

// bridgeRead is one read by its operation.
func (a *Assistant) bridgeRead(ctx context.Context, op string, args json.RawMessage) (any, []int64, error) {
	switch op {
	case canvas.OpSearch:
		var in mcp.SearchArgs
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, nil, mcp.Fail(mcp.CodeInvalid, "search takes query, sort, offset and limit")
		}
		in.Folder, in.Limit = "", min(max(in.Limit, 0), bridgeReadMost)
		ans, err := a.Search(ctx, in)
		return ans, conv.Map(ans.Files, func(f mcp.FileRef) int64 { return f.Ref }), err
	case canvas.OpSimilar:
		var in struct {
			Ref   int64  `json:"ref"`
			By    string `json:"by"`
			Limit int    `json:"limit"`
		}
		if err := json.Unmarshal(args, &in); err != nil || in.Ref < 1 {
			return nil, nil, mcp.Fail(mcp.CodeInvalid, "similar takes ref, by and limit")
		}
		ans, err := a.Similar(ctx, mcp.SimilarArgs{File: strconv.FormatInt(in.Ref, 10), By: in.By, Limit: min(max(in.Limit, 0), bridgeReadMost)})
		return ans, conv.Map(ans.Files, func(f mcp.SimilarFile) int64 { return f.File.Ref }), err
	case canvas.OpTags:
		var in mcp.ListTagsArgs
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, nil, mcp.Fail(mcp.CodeInvalid, "tags.list takes kind, prefix, query, offset and limit")
		}
		in.Limit = min(max(in.Limit, 0), bridgeReadMost)
		ans, err := a.Tags(ctx, in)
		return ans, nil, err
	}
	return nil, nil, mcp.Fail(mcp.CodeInvalid, "no such read")
}

// bridgeError is a read's error by the bridge's codes: not found and
// invalid as they are, any other failed, with the line the assistants
// would be given.
func bridgeError(err error) error {
	var e *mcp.Error
	if err == nil || !errors.As(err, &e) {
		return err
	}
	code := canvas.CodeFailed
	switch e.Code {
	case mcp.CodeNotFound:
		code = canvas.CodeNotFound
	case mcp.CodeInvalid, mcp.CodeUnknownTag:
		code = canvas.CodeInvalid
	}
	return &extensions.BridgeFailure{Code: code, Message: e.Message}
}
