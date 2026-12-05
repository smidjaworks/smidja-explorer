package app

import (
	"context"
	"log"

	"reflib/internal/api"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// Steps of undo (ADR 0046 §3): every action of the owner's that changes the
// library or the disk is one step. A service makes the step with its
// action code and the names its label needs, and hands its ID to each
// store call of the action; the store writes the rows before and after in
// the change's transaction.

// changeEvent is an event that only says something changed, numbered so
// the UI keeps the newest (ADR 0019).
type changeEvent struct {
	Name string
	Emit Emit
	revs sequence
}

// Send says it changed.
func (e *changeEvent) Send() {
	e.revs.Send(e.Emit, e.Name, func(rev api.Rev) (any, bool) { return rev, true })
}

// stepOf is a step's info: its action, how many files it touches, and the
// names and values of its label, in pairs.
func stepOf(action string, files int, pairs ...string) c.StepInfo {
	args := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		args[pairs[i]] = pairs[i+1]
	}
	return c.StepInfo{Action: action, Args: args, Files: files}
}

// tagArg names a tag in a step's label.
type tagArg struct {
	key string
	tag c.TagID
}

// tagStep is a step's info whose label names tags: each as it is called
// now, with its kind beside it (key "tagKind"), so the history reads the
// same after a rename.
func (k *Core) tagStep(ctx context.Context, action string, files int, tags ...tagArg) c.StepInfo {
	info := stepOf(action, files)
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		log.Printf("undo: the tags of a step's label: %v", err)
	}
	for _, a := range tags {
		if t, ok := vocab[a.tag]; ok {
			info.Args[a.key] = t.Name
			info.Args[a.key+"Kind"] = string(t.Type)
		}
	}
	return info
}

// asStep makes a step and runs do with it. A step that do wrote nothing
// with is not listed, and the next step drops it.
func asStep[T any](ctx context.Context, k *Core, info c.StepInfo, do func(step c.StepID) (T, error)) (T, error) {
	step, err := k.Lib.NewStep(ctx, byWhom(ctx, info))
	if err != nil {
		var none T
		return none, storeError(err, errNotBuilt())
	}
	v, err := do(step)
	k.undo.Send()
	return v, err
}

// The arguments of a step an assistant made (ADR 0028, board 106): by
// names MCP, client the program, and the history words it "{client}
// added …".
const (
	StepBy       = "by"
	StepByMCP    = "mcp"
	StepByClient = "client"
)

// byWhom is a step's info naming the assistant ctx carries, if any.
func byWhom(ctx context.Context, info c.StepInfo) c.StepInfo {
	client := mcp.ClientOf(ctx)
	if client == "" {
		return info
	}
	if info.Args == nil {
		info.Args = map[string]string{}
	}
	info.Args[StepBy], info.Args[StepByClient] = StepByMCP, client
	return info
}

// inStep is asStep for an action that returns only an error.
func (k *Core) inStep(ctx context.Context, info c.StepInfo, do func(step c.StepID) error) error {
	_, err := asStep(ctx, k, info, func(step c.StepID) (struct{}, error) { return struct{}{}, do(step) })
	return err
}

// fileStep records a file operation the app made on disk as one step: the
// paths it changed. The operation is done, so a failure here only loses the
// step, and is logged.
func (k *Core) fileStep(ctx context.Context, info c.StepInfo, changes []c.PathChange) c.StepID {
	if len(changes) == 0 {
		return 0
	}
	ctx = context.WithoutCancel(ctx)
	step, err := k.Lib.NewStep(ctx, info)
	if err == nil {
		err = k.Lib.AddPaths(ctx, step, changes)
	}
	if err != nil {
		log.Printf("undo: the step of %s was not kept: %v", info.Action, err)
		step = 0
	} else {
		k.markStep(ctx, step)
	}
	k.undo.Send()
	return step
}

// notUndoable lists an action of the owner's that cannot be undone, with
// why, so the history shows it (ADR 0046 §3). It is done, so a failure
// here only loses the line, and is logged.
func (k *Core) notUndoable(ctx context.Context, info c.StepInfo, reason string) {
	if info.Files == 0 {
		return
	}
	info.NotUndoable = reason
	if _, err := k.Lib.NewStep(context.WithoutCancel(ctx), info); err != nil {
		log.Printf("undo: the line of %s was not kept: %v", info.Action, err)
	}
	k.undo.Send()
}
