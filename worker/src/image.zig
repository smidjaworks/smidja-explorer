//! Image work (docs/worker.md, part 4): the `thumbnail` and `header`
//! methods.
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
    return shims.shim_vips_init(1, libraryLog) == shims.ok;
}

/// How many lines libvips and GLib have logged.
var library_lines = std.atomic.Value(u32).init(0);

/// A log line of libvips or GLib, into the worker's own log on stderr.
fn libraryLog(level: c_int, text: [*:0]const u8) callconv(.c) void {
    _ = library_lines.fetchAdd(1, .monotonic);
    const known: u8 = @intCast(std.math.clamp(level, 0, 3));
    protocol.log(@fromBackingInt(@intCast(known)), "{s}", .{std.mem.span(text)});
}

/// The formats libvips can load, as a JSON array; `[]` when it cannot say.
pub fn formats(alloc: std.mem.Allocator) error{OutOfMemory}![]const u8 {
    const list = shims.shim_vips_formats() orelse return "[]";
    defer shims.shim_vips_free(list);
    return alloc.dupe(u8, std.mem.span(list));
}

const Params = struct {
    path: []const u8,
    size: c_int,
    quality: c_int,
    format: c_int,
    probe: bool,
    /// The most frames of an animation; 0 asks for a still.
    frames: c_int = 0,
    /// The frames that start before this much has played.
    max_ms: c_int = max_ms_limit,
    /// The part of the picture the still is of; null is the whole.
    cut: ?shims.Part = null,
};

/// The most `max_ms` may be, and what it is when not given: ten minutes.
const max_ms_limit = 600_000;

/// The pixels decoded for one animation, frames times width times height
/// (ADR 0068): past it fewer frames are read.
const anim_max_pixels: f64 = 128_000_000;

/// The bytes of one animation: in base64 its reply line stays under the
/// protocol's 8 MiB.
const anim_max_bytes: usize = 5 * 1024 * 1024;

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
    played: shims.Played = .{},

    fn free(self: *const Made) void {
        shims.shim_vips_free(@constCast(self.data.ptr));
        if (self.meta.len > 0) shims.shim_vips_free(@constCast(self.meta.ptr));
    }
};

/// The part a request asks for, or null for the whole picture.
fn readCut(f: *protocol.Fields) ?shims.Part {
    var c = f.nested("cut", false) orelse return null;
    const part: shims.Part = .{
        .x = c.number("x", 0, 1),
        .y = c.number("y", 0, 1),
        .w = c.number("w", 0.000001, 1),
        .h = c.number("h", 0.000001, 1),
        .turn = @intCast(c.int("turn", 0, 3, 0)),
    };
    f.adopt(c, "cut");
    return part;
}

/// Reads the request's fields; a problem is `bad_request`.
pub fn readParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}!Params {
    var f = protocol.Fields.init(req);
    const path = f.str("path");
    const size = f.int("size", 16, 4096, null);
    const quality = f.int("quality", 1, 100, null);
    const format = f.strOr("format", "webp");
    const probe = f.boolOr("probe", false);
    const frames = f.int("frames", 2, 256, 0);
    const max_ms = f.int("max_ms", 1, max_ms_limit, max_ms_limit);
    const cut = readCut(&f);
    const jpeg = std.mem.eql(u8, format, "jpeg");
    const known = jpeg or std.mem.eql(u8, format, "webp");
    const problem: ?[]const u8 = f.problem orelse if (!known)
        "format must be webp or jpeg"
    else if (frames > 0 and (jpeg or probe))
        "frames goes with webp and without probe"
    else if (cut != null and (frames > 0 or probe))
        "cut goes without frames and without probe"
    else
        null;
    if (problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return .{
        .path = path,
        .size = @intCast(size),
        .quality = @intCast(quality),
        .format = if (jpeg) shims.format_jpeg else shims.format_webp,
        .probe = probe,
        .frames = @intCast(frames),
        .max_ms = @intCast(max_ms),
        .cut = cut,
    };
}

/// Fails `internal` when libvips did not start: no image can be read.
pub fn needStarted(started: bool, why: *protocol.Failure) error{Failed}!void {
    if (!started) return why.fail(.internal, "the image library did not start", .{});
}

/// A file that could not be read, as the protocol codes it.
pub fn fileFailure(err: os.FileError, path: []const u8, why: *protocol.Failure) error{ Failed, OutOfMemory } {
    return switch (err) {
        error.NotAbsolute => why.fail(.bad_request, "{s}: the path must be absolute", .{path}),
        error.NotFound => why.fail(.not_found, "{s}: file not found", .{path}),
        error.TooBig => why.fail(.unsupported, "{s}: the file is larger than the limit", .{path}),
        error.ReadFailed => why.fail(.internal, "{s}: the file could not be read", .{path}),
        error.Unsupported => why.fail(.unsupported, "{s}: files cannot be looked at on this system yet", .{path}),
        error.OutOfMemory => error.OutOfMemory,
    };
}

/// A failed libvips call, with libvips' own text.
pub fn vipsFailure(rc: c_int, path: []const u8, why: *protocol.Failure) error{Failed} {
    const code: protocol.ErrorCode = switch (rc) {
        shims.unsupported, shims.no_animation, shims.too_large, shims.too_many_pixels => .unsupported,
        shims.decode_failed => .decode_failed,
        else => .internal,
    };
    const text = shims.shim_vips_error();
    defer shims.shim_vips_free(text);
    if (rc == shims.no_animation) return why.fail(code, "{s}: not an animation", .{path});
    if (rc == shims.too_large) return why.fail(code, "{s}: the animation is larger than the limits", .{path});
    if (rc == shims.too_many_pixels) return why.fail(code, "{s}: the picture has more than {d} pixels", .{ path, shims.whole_pixels_max });
    const said = if (text) |msg| std.mem.span(msg) else "";
    return why.fail(code, "{s}: {s}", .{ path, if (said.len > 0) said else "the image could not be read" });
}

/// The limits of the animation a request asks for (ADR 0068).
fn limitsOf(p: Params) shims.AnimLimits {
    return .{ .max_frames = p.frames, .max_ms = p.max_ms, .max_pixels = anim_max_pixels, .max_bytes = anim_max_bytes };
}

/// The start of an animation, within `limits`.
fn makeAnimation(bytes: []const u8, p: Params, limits: shims.AnimLimits, made: *Made) c_int {
    var out: ?[*]u8 = null;
    var out_len: usize = 0;
    const rc = shims.shim_animation(bytes.ptr, bytes.len, p.size, p.quality, &limits, &out, &out_len, &made.width, &made.height);
    if (rc != shims.ok) return rc;
    made.data = out.?[0..out_len];
    made.meta = "";
    return rc;
}

/// A still of one part of the picture.
fn makeCut(bytes: []const u8, p: Params, part: shims.Part, made: *Made) c_int {
    var out: ?[*]u8 = null;
    var out_len: usize = 0;
    const rc = shims.shim_cut(bytes.ptr, bytes.len, &part, p.size, p.quality, p.format, &out, &out_len, &made.width, &made.height);
    if (rc != shims.ok) return rc;
    made.data = out.?[0..out_len];
    made.meta = "";
    return rc;
}

fn make(bytes: []const u8, p: Params, made: *Made) c_int {
    if (p.cut) |part| return makeCut(bytes, p, part, made);
    if (p.frames > 0) return makeAnimation(bytes, p, limitsOf(p), made);
    var out: ?[*]u8 = null;
    var out_len: usize = 0;
    var meta: ?[*]u8 = null;
    var meta_len: usize = 0;
    const rc = shims.shim_thumbnail(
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
        if (p.probe) &made.played else null,
    );
    if (rc != shims.ok) return rc;
    made.data = out.?[0..out_len];
    made.meta = "";
    if (meta) |m| {
        // An empty list is still memory of libvips' to give back.
        if (meta_len == 0) shims.shim_vips_free(m) else made.meta = m[0..meta_len];
    }
    return rc;
}

/// Writes the metadata pairs as a JSON object of string to string.
fn writeMeta(b: *protocol.Buf, meta: []const u8) error{OutOfMemory}!void {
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

/// What a probe adds to the result: the file's MD5 as 32 hex characters,
/// the 32 by 32 grey pixels, the format read from the content, the frames
/// and how long they play, and the metadata as `Made.meta` holds it.
pub const Probe = struct {
    md5: []const u8,
    grey: []const u8,
    source_format: []const u8,
    frames: i64 = 1,
    duration_ms: i64 = 0,
    meta: []const u8,
};

/// The result of `thumbnail`: the original's size, the encoded preview,
/// and the probe when one was asked for.
pub const Result = struct {
    width: i64,
    height: i64,
    data: []const u8,
    probe: ?Probe = null,
};

pub fn writeResult(b: *protocol.Buf, r: Result) error{OutOfMemory}!void {
    try b.byte('{');
    try b.fields(.{ .width = r.width, .height = r.height, .data = protocol.Base64{ .bytes = r.data } });
    if (r.probe) |probe| {
        try b.fields(.{
            .md5 = probe.md5,
            .grey = protocol.Base64{ .bytes = probe.grey },
            .source_format = probe.source_format,
            .frames = probe.frames,
            .duration_ms = probe.duration_ms,
        });
        try b.key("metadata");
        try writeMeta(b, probe.meta);
    }
    try b.byte('}');
}

/// The result of one call: `md5` holds the digest of `bytes` for a probe.
fn resultOf(bytes: []const u8, p: Params, made: *const Made, md5: *[32]u8) Result {
    var r: Result = .{ .width = made.width, .height = made.height, .data = made.data };
    if (!p.probe) return r;
    var digest: [16]u8 = undefined;
    std.crypto.hash.Md5.hash(bytes, &digest, .{});
    md5.* = std.fmt.bytesToHex(digest, .lower);
    r.probe = .{
        .md5 = md5,
        .grey = &made.grey,
        .source_format = std.mem.sliceTo(&made.source_format, 0),
        .frames = made.played.frames,
        .duration_ms = made.played.ms,
        .meta = made.meta,
    };
    return r;
}

/// The `thumbnail` method. `started` is whether libvips started.
pub fn thumbnail(reply: *protocol.ReplyWriter, req: *protocol.Request, max_mb: u32, started: bool) error{OutOfMemory}!void {
    var why: protocol.Failure = .{};
    var b = protocol.Buf.init(req.allocator());
    if (try reply.attempt(req.id, &why, thumbnailInto(&b, req, max_mb, started, &why))) reply.ok(req.id, b.slice());
}

fn thumbnailInto(b: *protocol.Buf, req: *protocol.Request, max_mb: u32, started: bool, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    try needStarted(started, why);
    const p = try readParams(req, why);
    const bytes = os.readFile(req.allocator(), p.path, @as(u64, max_mb) * 1024 * 1024) catch |err| return fileFailure(err, p.path, why);
    var made: Made = undefined;
    const rc = make(bytes, p, &made);
    if (rc != shims.ok) return vipsFailure(rc, p.path, why);
    defer made.free();
    var md5: [32]u8 = undefined;
    try writeResult(b, resultOf(bytes, p, &made, &md5));
}

/// The result of `header`: what the file's header says, no pixel decoded.
pub const Header = struct {
    width: i64,
    height: i64,
    source_format: []const u8,
    frames: i64,
    duration_ms: i64,
};

pub fn writeHeader(b: *protocol.Buf, h: Header) error{OutOfMemory}!void {
    try b.object(.{
        .width = h.width,
        .height = h.height,
        .source_format = h.source_format,
        .frames = h.frames,
        .duration_ms = h.duration_ms,
    });
}

/// The params of `header`: the file's path.
pub fn readHeaderParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}![]const u8 {
    var f = protocol.Fields.init(req);
    const path = f.str("path");
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return path;
}

/// The `header` method. `started` is whether libvips started.
pub fn header(reply: *protocol.ReplyWriter, req: *protocol.Request, max_mb: u32, started: bool) error{OutOfMemory}!void {
    var why: protocol.Failure = .{};
    var b = protocol.Buf.init(req.allocator());
    if (try reply.attempt(req.id, &why, headerInto(&b, req, max_mb, started, &why))) reply.ok(req.id, b.slice());
}

fn headerInto(b: *protocol.Buf, req: *protocol.Request, max_mb: u32, started: bool, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    try needStarted(started, why);
    const path = try readHeaderParams(req, why);
    const bytes = os.readFile(req.allocator(), path, @as(u64, max_mb) * 1024 * 1024) catch |err| return fileFailure(err, path, why);
    var head: Head = undefined;
    const rc = readHead(bytes, &head);
    if (rc != shims.ok) return vipsFailure(rc, path, why);
    try writeHeader(b, head.result());
}

/// What `shim_header` gives of a file.
const Head = struct {
    width: c_int,
    height: c_int,
    source_format: [shims.format_name_len]u8,
    played: shims.Played,

    fn result(self: *const Head) Header {
        return .{
            .width = self.width,
            .height = self.height,
            .source_format = std.mem.sliceTo(&self.source_format, 0),
            .frames = self.played.frames,
            .duration_ms = self.played.ms,
        };
    }
};

fn readHead(bytes: []const u8, head: *Head) c_int {
    head.played = .{};
    return shims.shim_header(bytes.ptr, bytes.len, &head.width, &head.height, &head.source_format, &head.played);
}

const t = std.testing;
const testpng = @import("testpng.zig");

// The smallest GIF: one white pixel.
const one_pixel_gif = "GIF89a\x01\x00\x01\x00\x80\x00\x00\xff\xff\xff\x00\x00\x00!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;";

fn testParams(format: c_int, probe: bool) Params {
    return .{ .path = "", .size = 64, .quality = 80, .format = format, .probe = probe };
}

/// A thumbnail that must succeed; free it with `free`.
fn testMake(file: []const u8, p: Params) !Made {
    try t.expect(init());
    var made: Made = undefined;
    try t.expectEqual(shims.ok, make(file, p, &made));
    return made;
}

/// The metadata of a probe of `file`, as the reply writes it.
fn testMeta(file: []const u8) ![]u8 {
    const made = try testMake(file, testParams(shims.format_webp, true));
    defer made.free();
    var b = protocol.Buf.init(t.allocator);
    defer b.deinit();
    try writeMeta(&b, made.meta);
    return t.allocator.dupe(u8, b.slice());
}

/// The value of `name` among the metadata pairs of a probe of `file`.
fn testValue(file: []const u8, name: []const u8) ![]u8 {
    const made = try testMake(file, testParams(shims.format_webp, true));
    defer made.free();
    var parts = std.mem.splitScalar(u8, made.meta, 0);
    while (parts.next()) |key| {
        const value = parts.next() orelse break;
        if (std.mem.eql(u8, key, name)) return t.allocator.dupe(u8, value);
    }
    return error.TestUnexpectedResult;
}

/// A one-pixel PNG with one text chunk of `kind`.
fn testPng(kind: *const [4]u8, data: []const u8) ![]u8 {
    return testpng.png(t.allocator, .{ .width = 1, .height = 1, .pixels = "\x80", .chunks = &.{.{ .kind = kind, .data = data }} });
}

test "a thumbnail of a real image, with what a probe adds" {
    const made = try testMake(one_pixel_gif, testParams(shims.format_webp, true));
    defer made.free();
    try t.expectEqual(@as(c_int, 1), made.width);
    try t.expectEqual(@as(c_int, 1), made.height);
    try t.expectEqualStrings("gif", std.mem.sliceTo(&made.source_format, 0));
    try t.expectEqualStrings("RIFF", made.data[0..4]);
    try t.expectEqual(@as(u8, 255), made.grey[0]);
    try t.expectEqual(@as(u8, 255), made.grey[shims.grey_len - 1]);
}

test "a 16-bit image gives the same grey as an 8-bit one" {
    const cases = [_]struct { u8, []const u8 }{
        .{ 0, &@as([8]u8, @splat(0x80)) },
        .{ 2, &@as([24]u8, @splat(0x80)) },
    };
    for (cases) |c| {
        const file = try testpng.png(t.allocator, .{ .width = 2, .height = 2, .depth = 16, .colour = c[0], .pixels = c[1] });
        defer t.allocator.free(file);
        const made = try testMake(file, testParams(shims.format_webp, true));
        defer made.free();
        try t.expectEqual(@as(u8, 128), made.grey[0]);
    }
}

test "a probe gives the embedded metadata, and none when there is none" {
    const chunk = try testpng.text(t.allocator, "parameters", "a cat, \"quoted\"\nsteps: 20");
    defer t.allocator.free(chunk);
    const file = try testPng("tEXt", chunk);
    defer t.allocator.free(file);
    const json = try testMeta(file);
    defer t.allocator.free(json);
    try t.expectEqualStrings("{\"png.parameters\":\"a cat, \\\"quoted\\\"\\nsteps: 20\"}", json);

    const none = try testMeta(one_pixel_gif);
    defer t.allocator.free(none);
    try t.expectEqualStrings("{}", none);
}

test "a long value is cut at a character to 64 KiB" {
    const long = try std.mem.join(t.allocator, "", &@as([40000][]const u8, @splat("\xc3\xa9")));
    defer t.allocator.free(long);
    const chunk = try testpng.text(t.allocator, "parameters", long);
    defer t.allocator.free(chunk);
    const file = try testPng("tEXt", chunk);
    defer t.allocator.free(file);
    const value = try testValue(file, "png.parameters");
    defer t.allocator.free(value);
    try t.expectEqual(@as(usize, shims.meta_value_max), value.len);
    try t.expect(std.unicode.utf8ValidateSlice(value));
}

test "bytes that are not UTF-8 become U+FFFD, still within 64 KiB" {
    const chunk = try testpng.itext(t.allocator, "XML:com.adobe.xmp", &@as([70000]u8, @splat(0x80)));
    defer t.allocator.free(chunk);
    const file = try testPng("iTXt", chunk);
    defer t.allocator.free(file);
    const value = try testValue(file, "xmp.packet");
    defer t.allocator.free(value);
    try t.expect(value.len > shims.meta_value_max - 3 and value.len <= shims.meta_value_max);
    try t.expect(std.unicode.utf8ValidateSlice(value));
    try t.expectEqualStrings("\u{FFFD}", value[0..3]);
}

test "a key that is not UTF-8 is written as UTF-8" {
    const chunk = try testpng.text(t.allocator, "caf\xe9", "x");
    defer t.allocator.free(chunk);
    const file = try testPng("tEXt", chunk);
    defer t.allocator.free(file);
    const json = try testMeta(file);
    defer t.allocator.free(json);
    try t.expectEqualStrings("{\"png.caf\u{FFFD}\":\"x\"}", json);
}

test "the value of an EXIF field as libvips writes it" {
    const cases = [_]struct { []const u8, []const u8 }{
        // Plain text.
        .{ "Canon (Canon, ASCII, 6 components, 6 bytes)", "Canon" },
        // Text with " (" inside.
        .{ "Adobe Photoshop 25.1 (Windows) (Adobe Photoshop 25.1 (Windows), ASCII, 31 components, 31 bytes)", "Adobe Photoshop 25.1 (Windows)" },
        // Text whose start comes again inside it.
        .{ "A (A, B) (A (A, B), ASCII, 9 components, 9 bytes)", "A (A, B)" },
        // libexif reads a copyright in its own way.
        .{ "Jane Doe (Jane Doe (Photographer) - [None] (Editor), ASCII, 9 components, 9 bytes)", "Jane Doe" },
        // Empty text, and an empty string.
        .{ " (, ASCII, 1 components, 1 bytes)", "" },
        .{ "", "" },
        // Numbers, read by libexif the same or otherwise.
        .{ "3 (3, Short, 1 components, 2 bytes)", "3" },
        .{ "1 (Top-left, Short, 1 components, 2 bytes)", "1" },
        .{ "1/100 (1/100 sec., Rational, 1 components, 8 bytes)", "1/100" },
        .{ "72/1 72/1 (72, Rational, 2 components, 16 bytes)", "72/1 72/1" },
        // No brackets, or cut short by libvips: kept whole.
        .{ "plain text", "plain text" },
        .{ "Long text cut short (Long text c", "Long text cut short (Long text c" },
    };
    for (cases) |c| {
        const z = try t.allocator.dupeSentinel(u8, c[0], 0);
        defer t.allocator.free(z);
        try t.expectEqualStrings(c[1], c[0][0..shims.shim_exif_value_length(z)]);
    }
}

test "a part of a picture: cut from the whole, never enlarged, turned" {
    // 40 by 20: the left half black, the right half white.
    const row: [40]u8 = @as([20]u8, @splat(0)) ++ @as([20]u8, @splat(255));
    const px: [20][40]u8 = @splat(row);
    const file = try testpng.png(t.allocator, .{ .width = 40, .height = 20, .pixels = std.mem.asBytes(&px) });
    defer t.allocator.free(file);
    const cases = [_]struct { part: shims.Part, w: c_int, h: c_int, grey: u8 }{
        .{ .part = .{ .x = 0.5, .y = 0, .w = 0.5, .h = 1, .turn = 0 }, .w = 20, .h = 20, .grey = 255 },
        .{ .part = .{ .x = 0, .y = 0.25, .w = 0.25, .h = 0.75, .turn = 1 }, .w = 15, .h = 10, .grey = 0 },
        // Past the edge by a rounding, and thinner than a pixel.
        .{ .part = .{ .x = 0.9999, .y = 0.9999, .w = 0.5, .h = 0.00001, .turn = 0 }, .w = 1, .h = 1, .grey = 255 },
    };
    for (cases) |c| {
        var p = testParams(shims.format_webp, false);
        p.cut = c.part;
        const made = try testMake(file, p);
        defer made.free();
        try t.expectEqual(@as(c_int, 40), made.width);
        try t.expectEqual(@as(c_int, 20), made.height);
        const cut = try testMake(made.data, testParams(shims.format_webp, true));
        defer cut.free();
        try t.expectEqual(c.w, cut.width);
        try t.expectEqual(c.h, cut.height);
        try t.expectApproxEqAbs(@as(f32, @floatFromInt(c.grey)), @as(f32, @floatFromInt(cut.grey[0])), 3);
    }
}

test "jpeg output" {
    const made = try testMake(one_pixel_gif, testParams(shims.format_jpeg, false));
    defer made.free();
    try t.expectEqualStrings("\xff\xd8", made.data[0..2]);
    // The GIF's one pixel is transparent: on white, as JPEG has no transparency.
    const again = try testMake(made.data, testParams(shims.format_webp, true));
    defer again.free();
    try t.expect(again.grey[0] > 250);
}

/// The grey of `made`'s probe at x, y of its 32 by 32.
fn greyAt(made: *const Made, x: usize, y: usize) u8 {
    return made.grey[y * 32 + x];
}

test "a picture stored on its side: its header, thumbnail and part are upright" {
    // Stored 32 by 16, red to the right and green downwards, to be shown
    // turned a quarter clockwise: green at the top left, dark at the top
    // right, yellow at the bottom left, red at the bottom right.
    const file = try testFile("turned.jpg");
    defer t.allocator.free(file);
    const head = try testHead(file);
    try t.expectEqual(@as(c_int, 16), head.width);
    try t.expectEqual(@as(c_int, 32), head.height);

    const made = try testMake(file, testParams(shims.format_webp, true));
    defer made.free();
    try t.expectEqual(@as(c_int, 16), made.width);
    try t.expectEqual(@as(c_int, 32), made.height);
    const small = try testHead(made.data);
    try t.expectEqual(@as(c_int, 16), small.width);
    try t.expectEqual(@as(c_int, 32), small.height);
    try t.expect(greyAt(&made, 3, 2) > 150);
    try t.expect(greyAt(&made, 28, 2) < 90);
    try t.expect(greyAt(&made, 3, 29) > 180);
    try t.expect(greyAt(&made, 28, 29) > 100 and greyAt(&made, 28, 29) < 160);

    // The quarters at the top: the left one green in its corner, the right
    // one dark in its own.
    for ([_]f64{ 0, 0.5 }) |x| {
        var p = testParams(shims.format_webp, false);
        p.cut = .{ .x = x, .y = 0, .w = 0.5, .h = 0.5, .turn = 0 };
        const part = try testMake(file, p);
        defer part.free();
        try t.expectEqual(@as(c_int, 16), part.width);
        try t.expectEqual(@as(c_int, 32), part.height);
        const cut = try testMake(part.data, testParams(shims.format_webp, true));
        defer cut.free();
        try t.expectEqual(@as(c_int, 8), cut.width);
        try t.expectEqual(@as(c_int, 16), cut.height);
        if (x == 0) try t.expect(greyAt(&cut, 1, 1) > 150) else try t.expect(greyAt(&cut, 30, 1) < 90);
    }
}

test "a colour profile is honoured, and one that cannot be read is left out" {
    // All red; the profile's red is sRGB's green.
    const red: [64][3]u8 = @splat(.{ 255, 0, 0 });
    var profile = testpng.swappedProfile();
    for ([_]bool{ true, false }) |readable| {
        if (!readable) profile[132..136].* = "none".*; // no red primary
        const chunk = try testpng.iccp(t.allocator, &profile);
        defer t.allocator.free(chunk);
        const file = try testpng.png(t.allocator, .{ .width = 8, .height = 8, .colour = 2, .pixels = std.mem.asBytes(&red), .chunks = &.{.{ .kind = "iCCP", .data = chunk }} });
        defer t.allocator.free(file);

        // The thumbnail, which keeps no profile, read again: the grey of
        // green is 220, that of red 127.
        const made = try testMake(file, testParams(shims.format_webp, false));
        defer made.free();
        const again = try testMake(made.data, testParams(shims.format_webp, true));
        defer again.free();
        try t.expectApproxEqAbs(@as(f32, if (readable) 220 else 127), @as(f32, @floatFromInt(greyAt(&again, 16, 16))), 6);

        // A model's input.
        var px: [16 * 16 * 3]u8 = undefined;
        try t.expectEqual(shims.ok, testInput(file, &px));
        const want: [3]u8 = if (readable) .{ 0, 255, 0 } else .{ 255, 0, 0 };
        for (want, px[0..3]) |w, got| try t.expectApproxEqAbs(@as(f32, @floatFromInt(w)), @as(f32, @floatFromInt(got)), 4);
    }
}

/// What a model's input of 16 by 16 made of `file` ends in; its pixels in `out`.
fn testInput(file: []const u8, out: *[16 * 16 * 3]u8) c_int {
    const spec = [_]shims.Prep{.{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bicubic, .pad_rgb = .{ 0, 0, 0 } }};
    const outs = [_][*]u8{out};
    var w: c_int = 0;
    var h: c_int = 0;
    return shims.shim_prepare(file.ptr, file.len, &spec, 1, &outs, &w, &h);
}

test "a picture of too many pixels is not decoded whole" {
    try t.expect(init());
    // A few KB whose header says 200,010,000 pixels.
    const file = try testpng.png(t.allocator, .{ .width = 20001, .height = 10000, .pixels = &@as([10000]u8, @splat(0)) });
    defer t.allocator.free(file);
    const head = try testHead(file);
    try t.expect(@as(i64, head.width) * head.height > shims.whole_pixels_max);

    var px: [16 * 16 * 3]u8 = undefined;
    try t.expectEqual(shims.too_many_pixels, testInput(file, &px));
    const spec: shims.Prep = .{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bilinear, .pad_rgb = .{ 0, 0, 0 } };
    var w: c_int = 0;
    var h: c_int = 0;
    try t.expectEqual(shims.too_many_pixels, shims.shim_prepare_warp(file.ptr, file.len, &spec, &.{ 1, 0, 0, 1, 0, 0 }, &px, &w, &h));
    var p = testParams(shims.format_webp, false);
    p.cut = .{ .x = 0, .y = 0, .w = 0.5, .h = 0.5, .turn = 0 };
    var made: Made = undefined;
    const rc = make(file, p, &made);
    try t.expectEqual(shims.too_many_pixels, rc);

    var why: protocol.Failure = .{};
    try t.expectError(error.Failed, @as(error{Failed}!void, vipsFailure(rc, "a.png", &why)));
    try t.expectEqual(protocol.ErrorCode.unsupported, why.code);
}

test "bytes that are no image, and an image cut short, logged as the worker logs" {
    try t.expect(init());
    var made: Made = undefined;
    const p = testParams(shims.format_webp, false);
    try t.expectEqual(shims.unsupported, make("this is not an image at all", p, &made));
    const before = library_lines.load(.monotonic);
    try t.expectEqual(shims.decode_failed, make(one_pixel_gif[0..20], p, &made));
    // libvips' warning about the cut came through the worker's log.
    try t.expect(library_lines.load(.monotonic) > before);
    shims.shim_vips_free(shims.shim_vips_error());
}

/// The step two threads have reached in the test below.
var error_steps = std.atomic.Value(u8).init(0);

fn waitStep(step: u8) void {
    while (error_steps.load(.acquire) < step) std.Thread.yield() catch {};
}

/// Fails on bytes that are no image, waits while another thread fails,
/// then reads its own error.
fn failThenRead(text: *[]const u8) void {
    var made: Made = undefined;
    const rc = make("this is not an image at all", testParams(shims.format_webp, false), &made);
    std.debug.assert(rc == shims.unsupported);
    error_steps.store(1, .release);
    waitStep(2);
    const said = shims.shim_vips_error();
    defer shims.shim_vips_free(said);
    text.* = t.allocator.dupe(u8, if (said) |msg| std.mem.span(msg) else "") catch "";
}

test "a failed call's error text is its own, not another thread's" {
    try t.expect(init());
    error_steps.store(0, .release);
    var theirs: []const u8 = "";
    const other = try std.Thread.spawn(.{}, failThenRead, .{&theirs});
    waitStep(1);
    // This thread fails on another file before the first one reads.
    var made: Made = undefined;
    try t.expectEqual(shims.decode_failed, make(one_pixel_gif[0..20], testParams(shims.format_webp, false), &made));
    const said = shims.shim_vips_error();
    defer shims.shim_vips_free(said);
    const mine = if (said) |msg| std.mem.span(msg) else "";
    error_steps.store(2, .release);
    other.join();
    defer t.allocator.free(theirs);
    try t.expect(std.mem.indexOf(u8, theirs, "known format") != null);
    try t.expect(std.mem.indexOf(u8, mine, "known format") == null);
    try t.expect(std.mem.indexOf(u8, theirs, "gif") == null);
    // Read once, the text is given up.
    const again = shims.shim_vips_error();
    defer shims.shim_vips_free(again);
    try t.expectEqual(@as(usize, 0), std.mem.span(again.?).len);
}

test "the formats are a JSON array that names the common ones" {
    try t.expect(init());
    const list = try formats(t.allocator);
    defer t.allocator.free(list);
    for ([_][]const u8{ "\"jpeg\"", "\"png\"", "\"webp\"", "\"gif\"", "\"avif\"" }) |name| {
        try t.expect(std.mem.indexOf(u8, list, name) != null);
    }
}

const build_paths = @import("paths");

/// A picture of every format read, in worker/testdata/formats: tall.jpg
/// saved by libvips' own vips.exe as each, and an SVG written by hand.
const format_files = [_][]const u8{ "whole.jpg", "whole.png", "whole.gif", "whole.webp", "whole.avif", "whole.tif", "whole.svg", "anim.webp" };

/// A file of worker/testdata, read whole; free it with t.allocator.
fn testFile(name: []const u8) ![]u8 {
    const rel = try std.mem.concat(t.allocator, u8, &.{ build_paths.testdata, "/", name });
    defer t.allocator.free(rel);
    const full = try os.fullPath(t.allocator, rel);
    defer t.allocator.free(full);
    return os.readFile(t.allocator, full, 1 << 20);
}

/// A file of worker/testdata/formats, read whole; free it with t.allocator.
fn formatFile(name: []const u8) ![]u8 {
    const rel = try std.mem.concat(t.allocator, u8, &.{ "formats/", name });
    defer t.allocator.free(rel);
    return testFile(rel);
}

/// The two animations of the tests: anim.gif, written by cmd/tinyonnx, 40
/// by 24, six frames of 100, 100, 100, 200, 100 and 100 ms; and the same
/// saved as WebP by libvips' own vips.exe.
const anim_files = [_][]const u8{ "anim.gif", "formats/anim.webp" };

/// What the header of `bytes` says; the bytes must be a picture.
fn testHead(bytes: []const u8) !Head {
    try t.expect(init());
    var head: Head = undefined;
    try t.expectEqual(shims.ok, readHead(bytes, &head));
    return head;
}

fn animParams(frames: c_int, max_ms: c_int) Params {
    return .{ .path = "", .size = 64, .quality = 80, .format = shims.format_webp, .probe = false, .frames = frames, .max_ms = max_ms };
}

/// The frames, the length and the frame size of the animation made of
/// `file` for `p`.
fn animated(file: []const u8, p: Params) !Head {
    const made = try testMake(file, p);
    defer made.free();
    try t.expectEqualStrings("RIFF", made.data[0..4]);
    try t.expect(std.mem.indexOf(u8, made.data, "ANIM") != null);
    return testHead(made.data);
}

test "the header and the probe give an animation's frames and how long they play" {
    for (anim_files) |name| {
        const file = try testFile(name);
        defer t.allocator.free(file);
        const head = try testHead(file);
        try t.expectEqual(@as(c_int, 6), head.played.frames);
        try t.expectEqual(@as(c_longlong, 700), head.played.ms);
        try t.expectEqual(@as(c_int, 40), head.width);
        const made = try testMake(file, testParams(shims.format_webp, true));
        defer made.free();
        try t.expectEqual(@as(c_int, 6), made.played.frames);
        try t.expectEqual(@as(c_longlong, 700), made.played.ms);
        // The thumbnail is still the first frame alone.
        try t.expectEqual(@as(c_int, 1), (try testHead(made.data)).played.frames);
    }
    const still = try testHead(one_pixel_gif);
    try t.expectEqual(@as(c_int, 1), still.played.frames);
    try t.expectEqual(@as(c_longlong, 0), still.played.ms);
}

test "the pages of a picture that is no animation are not frames" {
    const file = try formatFile("whole.tif");
    defer t.allocator.free(file);
    const head = try testHead(file);
    try t.expectEqual(@as(c_int, 1), head.played.frames);
    try t.expectEqual(@as(c_longlong, 0), head.played.ms);
}

test "a frame with a delay of 10 ms or less plays for 100 ms" {
    const file = try formatFile("anim.webp");
    defer t.allocator.free(file);
    // The first frame's length, 24 bits after the frame's place and size.
    const frame = std.mem.indexOf(u8, file, "ANMF").? + 8 + 12;
    for ([_]struct { u8, c_longlong }{ .{ 0, 700 }, .{ 10, 700 }, .{ 11, 611 } }) |c| {
        file[frame] = c[0];
        try t.expectEqual(c[1], (try testHead(file)).played.ms);
    }
}

test "an animation is the file's first frames, each a thumbnail with its own delay" {
    for (anim_files) |name| {
        const file = try testFile(name);
        defer t.allocator.free(file);
        const all = try animated(file, animParams(48, max_ms_limit));
        try t.expectEqual(@as(c_int, 6), all.played.frames);
        try t.expectEqual(@as(c_longlong, 700), all.played.ms);
        try t.expectEqual(@as(c_int, 40), all.width); // never enlarged
        try t.expectEqual(@as(c_int, 24), all.height);

        const four = try animated(file, animParams(4, max_ms_limit));
        try t.expectEqual(@as(c_int, 4), four.played.frames);
        try t.expectEqual(@as(c_longlong, 500), four.played.ms);

        // The frames that start before 250 ms has played: at 0, 100 and 200.
        const start = try animated(file, animParams(48, 250));
        try t.expectEqual(@as(c_int, 3), start.played.frames);
        // Two frames at least, however short the time.
        try t.expectEqual(@as(c_int, 2), (try animated(file, animParams(48, 1))).played.frames);

        var small = animParams(48, max_ms_limit);
        small.size = 20;
        const shrunk = try animated(file, small);
        try t.expectEqual(@as(c_int, 20), shrunk.width);
        try t.expectEqual(@as(c_int, 12), shrunk.height);
        try t.expectEqual(@as(c_int, 6), shrunk.played.frames);
    }
}

test "an animation within its limits: fewer frames, or refused" {
    try t.expect(init());
    const file = try testFile("anim.gif");
    defer t.allocator.free(file);
    const p = animParams(48, max_ms_limit);
    var made: Made = undefined;
    // Pixels: three frames of 40 by 24 fit, then not even two.
    var limits = limitsOf(p);
    limits.max_pixels = 3 * 40 * 24;
    try t.expectEqual(shims.ok, makeAnimation(file, p, limits, &made));
    try t.expectEqual(@as(c_int, 3), (try testHead(made.data)).played.frames);
    made.free();
    limits.max_pixels = 40 * 24 + 1;
    try t.expectEqual(shims.too_large, makeAnimation(file, p, limits, &made));

    // Bytes: half the frames while the result is too long, then refused.
    limits = limitsOf(p);
    try t.expectEqual(shims.ok, makeAnimation(file, p, limits, &made));
    const whole = made.data.len;
    made.free();
    limits.max_bytes = whole - 1;
    try t.expectEqual(shims.ok, makeAnimation(file, p, limits, &made));
    try t.expectEqual(@as(c_int, 3), (try testHead(made.data)).played.frames);
    made.free();
    limits.max_bytes = 16;
    try t.expectEqual(shims.too_large, makeAnimation(file, p, limits, &made));
}

test "a picture of one frame is no animation" {
    try t.expect(init());
    var made: Made = undefined;
    try t.expectEqual(shims.no_animation, make(one_pixel_gif, animParams(48, 3000), &made));
    try t.expectEqual(shims.unsupported, make("this is not an image at all", animParams(48, 3000), &made));
}

/// Whether a call ended in a stated way: a picture, or the file refused
/// with a code the app turns into a failed job.
fn stated(rc: c_int) bool {
    return rc == shims.ok or rc == shims.unsupported or rc == shims.decode_failed or rc == shims.too_many_pixels;
}

/// Makes a thumbnail with a probe, an animation, the header and a model's input, fitted and warped, of
/// bytes that may be damaged, and fails the test unless both end in a stated way.
fn damagedOnce(name: []const u8, bytes: []const u8) !void {
    var made: Made = undefined;
    const thumb = make(bytes, testParams(shims.format_webp, true), &made);
    if (thumb == shims.ok) made.free();
    const moving = make(bytes, animParams(48, 3000), &made);
    if (moving == shims.ok) made.free();
    var head: Head = undefined;
    const header_rc = readHead(bytes, &head);
    var out: [16 * 16 * 3]u8 = undefined;
    const spec = [_]shims.Prep{.{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bicubic, .pad_rgb = .{ 0, 0, 0 } }};
    const outs = [_][*]u8{&out};
    var w: c_int = 0;
    var h: c_int = 0;
    const input = shims.shim_prepare(bytes.ptr, bytes.len, &spec, 1, &outs, &w, &h);
    const warp = shims.shim_prepare_warp(bytes.ptr, bytes.len, &spec[0], &.{ 0.5, -0.25, 0.25, 0.5, 3, -2 }, &out, &w, &h);
    shims.shim_vips_free(shims.shim_vips_error());
    const still = moving == shims.no_animation or moving == shims.too_large;
    if (stated(thumb) and stated(input) and stated(warp) and stated(header_rc) and (stated(moving) or still)) return;
    std.debug.print("{s}, {d} bytes: thumbnail {d}, model input {d}, warped {d}, header {d}, animation {d}\n", .{ name, bytes.len, thumb, input, warp, header_rc, moving });
    return error.TestUnexpectedResult;
}

/// The file cut short at several places, and with bytes in its middle
/// changed.
fn damaged(name: []const u8, file: []const u8) !void {
    for ([_]usize{ 8, file.len / 4, file.len / 2, file.len * 3 / 4, file.len - 8 }) |n| {
        try damagedOnce(name, file[0..n]);
    }
    const changed = try t.allocator.dupe(u8, file);
    defer t.allocator.free(changed);
    for (changed[changed.len / 3 .. changed.len / 2]) |*b| b.* ^= 0x5a;
    try damagedOnce(name, changed);
}

test "a file of every format read, cut short or damaged, gives a picture or a refusal, never a crash" {
    try t.expect(init());
    for (format_files) |name| {
        const file = try formatFile(name);
        defer t.allocator.free(file);
        var made: Made = undefined;
        const whole = make(file, testParams(shims.format_webp, true), &made);
        if (whole != shims.ok) {
            std.debug.print("{s} whole: {d}\n", .{ name, whole });
            return error.TestUnexpectedResult;
        }
        made.free();
        try damaged(name, file);
    }
}
