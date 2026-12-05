//! One function per method. `hello` is here, `thumbnail` and `header` in
//! image.zig; the model
//! methods are in ort.zig (`load_runtime`), models.zig (`load_model`,
//! `unload_model`) and infer.zig (`embed`, `tag`, `detect`).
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
        .header => try image.header(ctx.reply, req, ctx.max_file_mb.load(.monotonic), ctx.images),
        .load_runtime => try ort.handleLoad(ctx.reply, req),
        .load_model => try models.handleLoad(ctx.reply, req),
        .unload_model => models.handleUnload(ctx.reply, req),
        .embed, .tag, .detect => return infer.submit(ctx.reply, req, ctx.max_file_mb.load(.monotonic), ctx.images),
    }
    return false;
}

fn thumbnail(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    return image.thumbnail(ctx.reply, req, ctx.max_file_mb.load(.monotonic), ctx.images);
}

/// Reads a request's params as its handler does, and does nothing else:
/// `Failed`, with `why` filled, for params the handler refuses before it
/// starts its work. The contract test reads the golden transcripts with it.
pub fn readParams(req: *protocol.Request, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    switch (req.method) {
        .hello => _ = try helloParams(req, why),
        .thumbnail => _ = try image.readParams(req, why),
        .header => _ = try image.readHeaderParams(req, why),
        .load_runtime => _ = try ort.readParams(req, why),
        .load_model => _ = try models.parseSpec(req, why),
        .unload_model => _ = try models.unloadParams(req, why),
        .embed, .tag, .detect => _ = try infer.readParams(req, why),
    }
}

/// The params of `hello`: the largest file read, in megabytes.
fn helloParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}!u32 {
    var f = protocol.Fields.init(req);
    _ = f.int("protocol", 0, std.math.maxInt(i32), null);
    const max_mb = f.int("max_file_mb", 1, 4096, 256);
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return @intCast(max_mb);
}

/// What `hello` answers besides the protocol version: the worker's own
/// version, the formats it decodes as a JSON array, and the ONNX Runtime
/// version it was built against.
pub const Hello = struct {
    version: []const u8,
    formats: []const u8,
    ort_version: []const u8,
};

/// The result of `hello`.
pub fn writeHello(b: *protocol.Buf, h: Hello) error{OutOfMemory}!void {
    try b.object(.{
        .protocol = protocol.version,
        .version = h.version,
        .formats = protocol.Raw{ .json = h.formats },
        .ort_version = h.ort_version,
    });
}

fn hello(ctx: *Context, req: *protocol.Request) error{OutOfMemory}!void {
    var why: protocol.Failure = .{};
    const max_mb = helloParams(req, &why) catch return ctx.reply.fail(req.id, why.code, why.message());
    ctx.max_file_mb.store(max_mb, .monotonic);

    const formats = if (ctx.images) try image.formats(req.allocator()) else "[]";
    var b = protocol.Buf.init(req.allocator());
    try writeHello(&b, .{ .version = protocol.worker_version, .formats = formats, .ort_version = shims.ort.version });
    ctx.reply.ok(req.id, b.slice());
}
