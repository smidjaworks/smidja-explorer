//! One function per method. Only `hello` is real; the others answer with the
//! error the protocol gives a worker that cannot do the work yet, so the Go
//! client can be built and tested against this binary today.
//!
//! To add a method: read its fields with `protocol.Fields`, do the work, build
//! the result object in a `protocol.Buf`, and call `reply.ok`.

const std = @import("std");
const protocol = @import("protocol.zig");

pub const Context = struct {
    reply: *protocol.ReplyWriter,
    /// Set by `hello`. Files larger than this are refused with `unsupported`.
    max_file_mb: std.atomic.Value(u32) = std.atomic.Value(u32).init(256),
};

/// Runs one request and frees it. Called on a pool thread.
pub fn handle(ctx: *Context, req: *protocol.Request) void {
    defer req.destroy();
    const result = switch (req.method) {
        .hello => hello(ctx, req),
        .thumbnail => notBuilt(ctx, req, .unsupported, "thumbnail is not built yet"),
        .load_runtime => notBuilt(ctx, req, .runtime_missing, "the inference runtime is not built yet"),
        .load_model, .embed_image, .embed_text, .tag => notBuilt(ctx, req, .runtime_missing, "ONNX Runtime is not loaded"),
        .unload_model => notBuilt(ctx, req, .model_not_ready, "the model is not loaded"),
    };
    result catch ctx.reply.fail(req.id, .out_of_memory, "out of memory");
}

fn notBuilt(ctx: *Context, req: *protocol.Request, code: protocol.ErrorCode, message: []const u8) error{OutOfMemory}!void {
    ctx.reply.fail(req.id, code, message);
}

fn hello(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    var f = protocol.Fields.init(req);
    _ = f.int("protocol", 0, std.math.maxInt(i32), null);
    const max_mb = f.int("max_file_mb", 1, 4096, 256);
    if (f.problem) |msg| return ctx.reply.fail(req.id, .bad_request, msg);
    ctx.max_file_mb.store(@intCast(max_mb), .monotonic);

    var b = protocol.Buf.init(req.allocator());
    try b.byte('{');
    try b.key("protocol");
    try b.int(protocol.version);
    try b.key("version");
    try b.string(protocol.worker_version);
    // Filled from libvips once image.zig exists.
    try b.key("formats");
    try b.raw("[]");
    try b.key("ort_version");
    try b.string("");
    try b.byte('}');
    ctx.reply.ok(req.id, b.slice());
}
