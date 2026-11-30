//! One function per method. `hello` and `thumbnail` are real; the model
//! methods check their params and then answer as the protocol says a worker
//! with no runtime does, so the Go client can be built and tested against
//! this binary.
//!
//! To add a method: read its fields with `protocol.Fields`, do the work, build
//! the result object in a `protocol.Buf`, and call `reply.ok`.

const std = @import("std");
const protocol = @import("protocol.zig");
const image = @import("image.zig");

pub const Context = struct {
    reply: *protocol.ReplyWriter,
    /// Set by `hello`. Files larger than this are refused with `unsupported`.
    max_file_mb: std.atomic.Value(u32) = std.atomic.Value(u32).init(256),
    /// False when libvips did not start; `thumbnail` then answers `internal`.
    images: bool = false,
};

/// Runs one request and frees it. Called on a pool thread.
pub fn handle(ctx: *Context, req: *protocol.Request) void {
    defer req.destroy();
    const result = switch (req.method) {
        .hello => hello(ctx, req),
        .thumbnail => thumbnail(ctx, req),
        .load_runtime, .load_model, .unload_model, .embed, .tag => notBuilt(ctx, req),
    };
    result catch ctx.reply.fail(req.id, .out_of_memory, "out of memory");
}

/// A model method while there is no runtime. Bad params are `bad_request`
/// first, as they will be with one; unloading a model that is not loaded
/// succeeds; the rest is `runtime_missing`.
fn notBuilt(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    if (modelParamsProblem(req)) |msg| return ctx.reply.fail(req.id, .bad_request, msg);
    switch (req.method) {
        .unload_model => ctx.reply.ok(req.id, "{}"),
        .load_runtime => ctx.reply.fail(req.id, .runtime_missing, "the inference runtime is not built yet"),
        else => ctx.reply.fail(req.id, .runtime_missing, "ONNX Runtime is not loaded"),
    }
}

/// The first problem with the required params of a model method, or null.
fn modelParamsProblem(req: *protocol.Request) ?[]const u8 {
    var f = protocol.Fields.init(req);
    switch (req.method) {
        .load_runtime => _ = f.str("dir"),
        .load_model => {
            _ = f.str("model");
            _ = f.str("family");
            _ = f.str("dir");
        },
        .unload_model => _ = f.str("model"),
        .embed => {
            _ = f.str("model");
            f.input();
            _ = f.oneOf("encoding", &.{ "f32", "f16" }, "f32");
        },
        .tag => {
            _ = f.str("model");
            f.input();
            _ = f.number("threshold", 0, 1);
        },
        .hello, .thumbnail => {},
    }
    return f.problem;
}

fn thumbnail(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    if (!ctx.images) return ctx.reply.fail(req.id, .internal, "the image library did not start");
    return image.thumbnail(ctx.reply, req, ctx.max_file_mb.load(.monotonic));
}

fn hello(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    var f = protocol.Fields.init(req);
    _ = f.int("protocol", 0, std.math.maxInt(i32), null);
    const max_mb = f.int("max_file_mb", 1, 4096, 256);
    if (f.problem) |msg| return ctx.reply.fail(req.id, .bad_request, msg);
    ctx.max_file_mb.store(@intCast(max_mb), .monotonic);

    const formats = if (ctx.images) try image.formats(req.allocator()) else "[]";
    var b = protocol.Buf.init(req.allocator());
    try b.object(.{
        .protocol = protocol.version,
        .version = protocol.worker_version,
        .formats = protocol.Raw{ .json = formats },
        .ort_version = "",
    });
    ctx.reply.ok(req.id, b.slice());
}

const t = std.testing;

test "a model method's params are checked before the missing runtime" {
    const cases = [_]struct { []const u8, ?[]const u8 }{
        .{ "{\"id\":1,\"method\":\"tag\",\"params\":{\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"model\":\"m\",\"threshold\":1.5}}", "threshold is out of range" },
        .{ "{\"id\":2,\"method\":\"tag\",\"params\":{\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"model\":\"m\",\"threshold\":0.35}}", null },
        .{ "{\"id\":3,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"image\"}}}", "input.path is required" },
        .{ "{\"id\":4,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[262,-1]},\"model\":\"m\"}}", "input.ids must be a list of non-negative integers" },
        .{ "{\"id\":5,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[]},\"model\":\"m\"}}", "input.ids has the wrong length" },
        .{ "{\"id\":6,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[262,1]},\"model\":\"m\",\"encoding\":\"f16\"}}", null },
        .{ "{\"id\":9,\"method\":\"embed\",\"params\":{\"model\":\"m\"}}", "input is required" },
        .{ "{\"id\":10,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"audio\"},\"model\":\"m\"}}", null },
        .{ "{\"id\":11,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[1]},\"model\":\"m\",\"encoding\":\"f8\"}}", "encoding has an unknown value" },
        .{ "{\"id\":7,\"method\":\"unload_model\",\"params\":{}}", "model is required" },
        .{ "{\"id\":8,\"method\":\"load_runtime\",\"params\":{\"dir\":\"Z:\\\\pack\"}}", null },
    };
    for (cases) |c| {
        const req = (try protocol.parseLine(t.allocator, c[0])).request;
        defer req.destroy();
        const got = modelParamsProblem(req);
        if (c[1]) |want| try t.expectEqualStrings(want, got.?) else try t.expect(got == null);
    }
}
