//! Image work (docs/worker.md, part 4): the `thumbnail` method.
//!
//! The file is read into memory once. The same bytes give the MD5 and go to
//! libvips, which never sees a file name. Memory the shim returns is freed
//! with the shim's own function, never with a Zig allocator.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const shims = @import("shims.zig");

/// Starts libvips. Each request uses one pool thread, so libvips' own
/// threading is turned down to one: the two would multiply.
pub fn init() bool {
    return shims.rl_vips_init(1) == shims.ok;
}

/// The formats libvips can load, as a JSON array; `[]` when it cannot say.
pub fn formats(alloc: std.mem.Allocator) error{OutOfMemory}![]const u8 {
    const list = shims.rl_vips_formats() orelse return "[]";
    defer shims.rl_vips_free(list);
    return alloc.dupe(u8, std.mem.span(list));
}

const Params = struct {
    path: []const u8,
    size: c_int,
    quality: c_int,
    format: c_int,
    probe: bool,
};

/// What one thumbnail call gives. `data` and `meta` belong to libvips:
/// call `free`. `meta` holds the embedded metadata of a probe as strings
/// that each end in a zero byte: key, value, key, value.
const Made = struct {
    data: []const u8,
    width: c_int,
    height: c_int,
    source_format: [shims.format_name_len]u8,
    grey: [shims.grey_len]u8,
    meta: []const u8 = "",

    fn free(self: *const Made) void {
        shims.rl_vips_free(@constCast(self.data.ptr));
        if (self.meta.len > 0) shims.rl_vips_free(@constCast(self.meta.ptr));
    }
};

/// Reads the request's fields, or answers `bad_request` and returns null.
fn params(reply: *protocol.ReplyWriter, req: *protocol.Request) ?Params {
    var f = protocol.Fields.init(req);
    const path = f.str("path");
    const size = f.int("size", 16, 4096, null);
    const quality = f.int("quality", 1, 100, null);
    const format = f.strOr("format", "webp");
    const probe = f.boolOr("probe", false);
    const jpeg = std.mem.eql(u8, format, "jpeg");
    const known = jpeg or std.mem.eql(u8, format, "webp");
    const problem: ?[]const u8 = f.problem orelse if (known) null else "format must be webp or jpeg";
    if (problem) |msg| {
        reply.fail(req.id, .bad_request, msg);
        return null;
    }
    return .{
        .path = path,
        .size = @intCast(size),
        .quality = @intCast(quality),
        .format = if (jpeg) shims.format_jpeg else shims.format_webp,
        .probe = probe,
    };
}

/// Reads the file, or answers with the reason and returns null.
fn read(reply: *protocol.ReplyWriter, req: *protocol.Request, path: []const u8, max_mb: u32) ?[]const u8 {
    return os.readFile(req.allocator(), path, @as(u64, max_mb) * 1024 * 1024) catch |err| {
        switch (err) {
            error.NotAbsolute => reply.fail(req.id, .bad_request, "path must be absolute"),
            error.NotFound => reply.fail(req.id, .not_found, "the file is not there"),
            error.TooBig => reply.fail(req.id, .unsupported, "the file is larger than the limit"),
            error.ReadFailed => reply.fail(req.id, .internal, "the file could not be read"),
            error.OutOfMemory => reply.fail(req.id, .out_of_memory, "out of memory"),
        }
        return null;
    };
}

/// Answers with libvips' own text for a failed call.
fn failWith(reply: *protocol.ReplyWriter, id: u64, rc: c_int) void {
    const code: protocol.ErrorCode = switch (rc) {
        shims.unsupported => .unsupported,
        shims.decode_failed => .decode_failed,
        else => .internal,
    };
    const text = shims.rl_vips_error();
    defer shims.rl_vips_free(text);
    const said = if (text) |msg| std.mem.span(msg) else "";
    reply.fail(id, code, if (said.len > 0) said else "the image could not be made");
}

fn make(bytes: []const u8, p: Params, made: *Made) c_int {
    var out: ?[*]u8 = null;
    var out_len: usize = 0;
    var meta: ?[*]u8 = null;
    var meta_len: usize = 0;
    const rc = shims.rl_thumbnail(
        bytes.ptr,
        bytes.len,
        p.size,
        p.quality,
        p.format,
        &out,
        &out_len,
        &made.width,
        &made.height,
        &made.source_format,
        if (p.probe) &made.grey else null,
        if (p.probe) &meta else null,
        if (p.probe) &meta_len else null,
    );
    if (rc != shims.ok) return rc;
    made.data = out.?[0..out_len];
    made.meta = "";
    if (meta) |m| {
        // An empty list is still memory of libvips' to give back.
        if (meta_len == 0) shims.rl_vips_free(m) else made.meta = m[0..meta_len];
    }
    return rc;
}

/// Writes the metadata pairs as a JSON object of string to string.
fn writeMeta(b: *protocol.Buf, meta: []const u8) !void {
    try b.byte('{');
    var parts = std.mem.splitScalar(u8, meta, 0);
    while (parts.next()) |name| {
        const value = parts.next() orelse break;
        if (name.len == 0) break;
        try b.key(name);
        try b.string(value);
    }
    try b.byte('}');
}

fn writeResult(b: *protocol.Buf, bytes: []const u8, p: Params, made: *const Made) !void {
    try b.byte('{');
    try b.key("width");
    try b.int(made.width);
    try b.key("height");
    try b.int(made.height);
    try b.key("data");
    try b.base64(made.data);
    if (p.probe) {
        var digest: [16]u8 = undefined;
        std.crypto.hash.Md5.hash(bytes, &digest, .{});
        try b.key("md5");
        try b.string(&std.fmt.bytesToHex(digest, .lower));
        try b.key("grey");
        try b.base64(&made.grey);
        try b.key("source_format");
        try b.string(std.mem.sliceTo(&made.source_format, 0));
        try b.key("metadata");
        try writeMeta(b, made.meta);
    }
    try b.byte('}');
}

/// The `thumbnail` method.
pub fn thumbnail(reply: *protocol.ReplyWriter, req: *protocol.Request, max_mb: u32) error{OutOfMemory}!void {
    const p = params(reply, req) orelse return;
    const bytes = read(reply, req, p.path, max_mb) orelse return;
    var made: Made = undefined;
    const rc = make(bytes, p, &made);
    if (rc != shims.ok) return failWith(reply, req.id, rc);
    defer made.free();
    var b = protocol.Buf.init(req.allocator());
    try writeResult(&b, bytes, p, &made);
    reply.ok(req.id, b.slice());
}

const t = std.testing;

// The smallest GIF: one white pixel.
const one_pixel_gif = "GIF89a\x01\x00\x01\x00\x80\x00\x00\xff\xff\xff\x00\x00\x00!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;";

test "a thumbnail of a real image, with what a probe adds" {
    try t.expect(init());
    var made: Made = undefined;
    const p: Params = .{ .path = "", .size = 256, .quality = 80, .format = shims.format_webp, .probe = true };
    try t.expectEqual(shims.ok, make(one_pixel_gif, p, &made));
    defer made.free();
    try t.expectEqual(@as(c_int, 1), made.width);
    try t.expectEqual(@as(c_int, 1), made.height);
    try t.expectEqualStrings("gif", std.mem.sliceTo(&made.source_format, 0));
    try t.expectEqualStrings("RIFF", made.data[0..4]);
    try t.expectEqual(@as(u8, 255), made.grey[0]);
    try t.expectEqual(@as(u8, 255), made.grey[shims.grey_len - 1]);
}

/// The one-pixel PNG with a tEXt chunk put in after its header.
fn pngWithText(alloc: std.mem.Allocator, keyword: []const u8, text: []const u8) ![]u8 {
    const png = "\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89" ++
        "\x00\x00\x00\x0aIDAT\x78\x9c\x63\x00\x01\x00\x00\x05\x00\x01\x0d\x0a\x2d\xb4\x00\x00\x00\x00IEND\xaeB`\x82";
    const head = 33; // the signature and IHDR
    var chunk: std.ArrayList(u8) = .empty;
    defer chunk.deinit(alloc);
    try chunk.appendSlice(alloc, "tEXt");
    try chunk.appendSlice(alloc, keyword);
    try chunk.append(alloc, 0);
    try chunk.appendSlice(alloc, text);
    var len: [4]u8 = undefined;
    std.mem.writeInt(u32, &len, @intCast(chunk.items.len - 4), .big);
    var crc: [4]u8 = undefined;
    std.mem.writeInt(u32, &crc, std.hash.Crc32.hash(chunk.items), .big);
    return std.mem.concat(alloc, u8, &.{ png[0..head], &len, chunk.items, &crc, png[head..] });
}

test "a probe gives the embedded metadata, and none when there is none" {
    try t.expect(init());
    const file = try pngWithText(t.allocator, "parameters", "a cat, \"quoted\"\nsteps: 20");
    defer t.allocator.free(file);
    const p: Params = .{ .path = "", .size = 64, .quality = 80, .format = shims.format_webp, .probe = true };
    var made: Made = undefined;
    try t.expectEqual(shims.ok, make(file, p, &made));
    defer made.free();
    var b = protocol.Buf.init(t.allocator);
    defer b.deinit();
    try writeMeta(&b, made.meta);
    try t.expectEqualStrings("{\"png.parameters\":\"a cat, \\\"quoted\\\"\\nsteps: 20\"}", b.slice());

    var plain: Made = undefined;
    try t.expectEqual(shims.ok, make(one_pixel_gif, p, &plain));
    defer plain.free();
    var e = protocol.Buf.init(t.allocator);
    defer e.deinit();
    try writeMeta(&e, plain.meta);
    try t.expectEqualStrings("{}", e.slice());
}

test "jpeg output" {
    try t.expect(init());
    var made: Made = undefined;
    const p: Params = .{ .path = "", .size = 64, .quality = 80, .format = shims.format_jpeg, .probe = false };
    try t.expectEqual(shims.ok, make(one_pixel_gif, p, &made));
    defer made.free();
    try t.expectEqualStrings("\xff\xd8", made.data[0..2]);
}

test "bytes that are no image, and an image cut short" {
    try t.expect(init());
    var made: Made = undefined;
    const p: Params = .{ .path = "", .size = 64, .quality = 80, .format = shims.format_webp, .probe = false };
    try t.expectEqual(shims.unsupported, make("this is not an image at all", p, &made));
    try t.expectEqual(shims.decode_failed, make(one_pixel_gif[0..20], p, &made));
    shims.rl_vips_free(shims.rl_vips_error());
}

test "the formats are a JSON array that names the common ones" {
    try t.expect(init());
    const list = try formats(t.allocator);
    defer t.allocator.free(list);
    for ([_][]const u8{ "\"jpeg\"", "\"png\"", "\"webp\"", "\"gif\"", "\"avif\"" }) |name| {
        try t.expect(std.mem.indexOf(u8, list, name) != null);
    }
}
