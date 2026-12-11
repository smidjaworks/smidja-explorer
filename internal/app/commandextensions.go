package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/conv"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/shape"
)

// smidja's commands of the extensions (ADR 0072, step 2.4): the list, on and
// off; and the call an extension's tool runs smidja in (SMIDJA_CALL).

// inCall is ctx making the writes of the extension whose call req names;
// ctx as it is when it names none. A call that is not under way is
// refused, and so is switching extensions on from within one.
func (cl *CommandLine) inCall(ctx context.Context, req instance.Request) (context.Context, error) {
	if req.Call == "" {
		return ctx, nil
	}
	x := cl.a.k.Extensions
	id, ok := "", false
	if x != nil {
		id, ok = x.CallOf(req.Call)
	}
	if !ok {
		return ctx, &mcp.Error{Code: mcp.CodeInvalid, Message: "no extension's call is under way with the ID of " + instance.CallEnv, Name: req.Call}
	}
	if req.Command == instance.CmdExtensionsOn {
		return ctx, &mcp.Error{Code: mcp.CodeInvalid, Message: "an extension does not switch extensions on", Name: id}
	}
	return base.AsExtension(ctx, id, req.Call), nil
}

// extensionsOf answers smidja extensions list, on and off: the list as it is
// after the switch.
func (cl *CommandLine) extensionsOf(ctx context.Context, req instance.Request) (shape.Extensions, error) {
	x := cl.a.k.Extensions
	if x == nil {
		return shape.Extensions{}, mcp.Fail(mcp.CodeUnavailable, "extensions are not ready")
	}
	if req.Command != instance.CmdExtensions {
		if err := switchExtensions(ctx, x, req.Extension, req.Command == instance.CmdExtensionsOn); err != nil {
			return shape.Extensions{}, err
		}
	}
	list, err := extensions.NewExtensionService(x).List(ctx)
	if err != nil {
		return shape.Extensions{}, err
	}
	return shape.Extensions{On: list.On, Extensions: conv.Map(list.Extensions, shapeExtension)}, nil
}

// switchExtensions switches the extension id, or with none the switch
// for all.
func switchExtensions(ctx context.Context, x *extensions.Extensions, id string, on bool) error {
	if id == "" {
		return x.SwitchAll(ctx, on)
	}
	return x.Switch(ctx, id, on)
}

// shapeExtension is an extension as smidja prints it: its English name.
func shapeExtension(e api.Extension) shape.Extension {
	name := e.Name["en"]
	if name == "" {
		name = e.ID
	}
	return shape.Extension{
		ID: e.ID, Name: name, Version: e.Version, Form: e.Form, FullPath: e.Path, Address: e.Address,
		On: e.On, Off: e.Off, Reach: e.Reach, Failure: e.Failure, FailureCode: e.FailureCode,
	}
}
