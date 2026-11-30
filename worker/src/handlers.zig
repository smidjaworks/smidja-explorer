//! One function per method. `hello` and `thumbnail` are here; the model
//! methods are in ort.zig (`load_runtime`), models.zig (`load_model`,
//! `unload_model`) and infer.zig (`embed`, `tag`).
//!
//! To add a method: read its fields with `protocol.Fields`, do the work, build
//! the result object in a `protocol.Buf`, and call `reply.ok`.

const std = @import("std");
const protocol = @import("protocol.zig");
const image = @import("image.zig");
const shims = @import("shims.zig");
const ort = @import("ort.zig");
const models = @import("models.zig");
const infer = @import("infer.zig");

pub const Context = struct {
    reply: *protocol.ReplyWriter,
    /// Set by `hello`. Files larger than this are refused with `unsupported`.
    max_file_mb: std.atomic.Value(u32) = std.atomic.Value(u32).init(256),
    /// False when libvips did not start; `thumbnail` then answers `internal`.
    images: bool = false,
};

/// Runs one request and frees it, unless a model's queue took it: that
/// answers and frees it.
pub fn handle(ctx: *Context, req: *protocol.Request) void {
    const kept = run(ctx, req) catch blk: {
        ctx.reply.fail(req.id, .out_of_memory, "out of memory");
        break :blk false;
    };
    if (!kept) req.destroy();
}

fn run(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!bool {
    switch (req.method) {
        .hello => try hello(ctx, req),
        .thumbnail => try thumbnail(ctx, req),
        .load_runtime => try ort.handleLoad(ctx.reply, req),
        .load_model => try models.handleLoad(ctx.reply, req),
        .unload_model => models.handleUnload(ctx.reply, req),
        .embed, .tag => return infer.submit(ctx.reply, req, ctx.max_file_mb.load(.monotonic), ctx.images),
    }
    return false;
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
        .ort_version = shims.ort.version,
    });
    ctx.reply.ok(req.id, b.slice());
}
