package base

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Steps of undo (ADR 0046 §3): every action of the owner's that changes the
// library or the disk is one step. A service makes the step with its
// action code and the names its label needs, and hands its ID to each
// store call of the action; the store writes the rows before and after in
// the change's transaction.

// ArgFiles is the arg of a step of library rows whose label names a file,
// or something called after files: their IDs, parted by commas, so the
// history can leave the name out while they are hidden (ADR 0079). The UI
// does not read it.
const ArgFiles = "fileIds"

// FilesArg is the pair of args that names the files of a step.
func FilesArg(files ...c.FileID) []string {
	return []string{ArgFiles, strings.Join(conv.Map(files, func(f c.FileID) string { return strconv.FormatInt(int64(f), 10) }), ",")}
}

// StepOf is a step's info: its action, how many files it touches, and the
// names and values of its label, in pairs.
func StepOf(action string, files int, pairs ...string) c.StepInfo {
	args := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		args[pairs[i]] = pairs[i+1]
	}
	return c.StepInfo{Action: action, Args: args, Files: files}
}

// AsStep makes a step and runs do with it. A step that do wrote nothing
// with is not listed, and the next step drops it.
func AsStep[T any](ctx context.Context, k *Base, info c.StepInfo, do func(step c.StepID) (T, error)) (T, error) {
	step, err := k.Lib.NewStep(ctx, byWhom(ctx, info))
	if err != nil {
		var none T
		return none, apierr.Store(err, apierr.NotBuilt())
	}
	v, err := do(step)
	k.Undo.Send()
	return v, err
}

// InStepPartly is InStep for an action of several writes, each its own
// transaction: when do fails after it wrote something, that stays, a step
// that can be undone, and partly is called to tell what may have changed.
func (k *Base) InStepPartly(ctx context.Context, info c.StepInfo, do func(step c.StepID) error, partly func()) error {
	var made c.StepID
	err := k.InStep(ctx, info, func(step c.StepID) error {
		made = step
		return do(step)
	})
	if err != nil && made != 0 && k.stepWrote(ctx, made) {
		partly()
	}
	return err
}

// stepWrote says whether something was written in the step: only such a
// step is listed. One that cannot be read counts as written.
func (k *Base) stepWrote(ctx context.Context, step c.StepID) bool {
	steps, err := k.Lib.Steps(context.WithoutCancel(ctx), c.UndoKeep)
	return err != nil || slices.ContainsFunc(steps, func(st c.Step) bool { return st.ID == step })
}

// The arguments of a step an assistant made (ADR 0028, board 106): by
// names MCP, client the program, and the history words it "{client}
// added …".
const (
	StepBy       = "by"
	StepByMCP    = "mcp"
	StepByClient = "client"
)

// The arguments of a step an extension made through smidja during one of its
// calls (ADR 0072, step 2.4): by names the extension, extension its ID,
// call the call's ID, for the loop guard of its events.
const (
	StepByExtension = "extension"
	StepExtension   = "extension"
	StepCall        = "call"
)

// extensionKey carries the extension's call a command runs in.
type extensionKey struct{}

// extensionCall is the extension and the call a command runs in.
type extensionCall struct{ id, call string }

// AsExtension is ctx making the writes of the extension id, during its
// call callID.
func AsExtension(ctx context.Context, id, callID string) context.Context {
	return context.WithValue(ctx, extensionKey{}, extensionCall{id: id, call: callID})
}

// ExtensionOf is the extension and its call ctx writes for; "" for none.
func ExtensionOf(ctx context.Context) (id, callID string) {
	e, _ := ctx.Value(extensionKey{}).(extensionCall)
	return e.id, e.call
}

// byWhom is a step's info naming the assistant or the extension ctx
// carries, if any.
func byWhom(ctx context.Context, info c.StepInfo) c.StepInfo {
	client := c.MCPClientOf(ctx)
	id, callID := ExtensionOf(ctx)
	if client == "" && id == "" {
		return info
	}
	if info.Args == nil {
		info.Args = map[string]string{}
	}
	if id != "" {
		info.Args[StepBy], info.Args[StepExtension], info.Args[StepCall] = StepByExtension, id, callID
		return info
	}
	info.Args[StepBy], info.Args[StepByClient] = StepByMCP, client
	return info
}

// InStep is AsStep for an action that returns only an error.
func (k *Base) InStep(ctx context.Context, info c.StepInfo, do func(step c.StepID) error) error {
	_, err := AsStep(ctx, k, info, func(step c.StepID) (struct{}, error) { return struct{}{}, do(step) })
	return err
}

// FileStep records a file operation the app made on disk as one step: the
// paths it changed. The operation is done, so a failure here only loses the
// step, and is logged.
func (k *Base) FileStep(ctx context.Context, info c.StepInfo, changes []c.PathChange) c.StepID {
	if len(changes) == 0 {
		return 0
	}
	ctx = context.WithoutCancel(ctx)
	step, err := k.Lib.NewStep(ctx, info)
	if err == nil {
		err = k.Lib.AddPaths(ctx, step, changes)
	}
	if err != nil {
		logger.Error("undo: the step was not kept", "action", info.Action, "err", err)
		step = 0
	} else {
		k.MarkStep(ctx, step)
	}
	k.Undo.Send()
	return step
}

// Leave adds a file an undo or a redo left as it is to a result.
func Leave(r *api.UndoResult, path, why string) {
	r.Left = append(r.Left, api.UndoLeft{Path: path, Reason: why})
}
