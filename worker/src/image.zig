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
    return shims.rl_vips_init(1, libraryLog) == shims.ok;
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

/// Reads the request's fields; a problem is `bad_request`.
pub fn readParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}!Params {
    var f = protocol.Fields.init(req);
    const path = f.str("path");
    const size = f.int("size", 16, 4096, null);
    const quality = f.int("quality", 1, 100, null);
    const format = f.strOr("format", "webp");
    const probe = f.boolOr("probe", false);
    const jpeg = std.mem.eql(u8, format, "jpeg");
    const known = jpeg or std.mem.eql(u8, format, "webp");
    const problem: ?[]const u8 = f.problem orelse if (known) null else "format must be webp or jpeg";
    if (problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return .{
        .path = path,
        .size = @intCast(size),
        .quality = @intCast(quality),
        .format = if (jpeg) shims.format_jpeg else shims.format_webp,
        .probe = probe,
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
        error.OutOfMemory => error.OutOfMemory,
    };
}

/// A failed libvips call, with libvips' own text.
pub fn vipsFailure(rc: c_int, path: []const u8, why: *protocol.Failure) error{Failed} {
    const code: protocol.ErrorCode = switch (rc) {
        shims.unsupported => .unsupported,
        shims.decode_failed => .decode_failed,
        else => .internal,
    };
    const text = shims.rl_vips_error();
    defer shims.rl_vips_free(text);
    const said = if (text) |msg| std.mem.span(msg) else "";
    return why.fail(code, "{s}: {s}", .{ path, if (said.len > 0) said else "the image could not be read" });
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
/// the 32 by 32 grey pixels, the format read from the content, and the
/// metadata as `Made.meta` holds it.
pub const Probe = struct {
    md5: []const u8,
    grey: []const u8,
    source_format: []const u8,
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
        try t.expectEqualStrings(c[1], c[0][0..shims.rl_exif_value_length(z)]);
    }
}

test "jpeg output" {
    const made = try testMake(one_pixel_gif, testParams(shims.format_jpeg, false));
    defer made.free();
    try t.expectEqualStrings("\xff\xd8", made.data[0..2]);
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

const build_paths = @import("paths");

/// A picture of every format read, in worker/testdata/formats: tall.jpg
/// saved by libvips' own vips.exe as each, and an SVG written by hand.
const format_files = [_][]const u8{ "whole.jpg", "whole.png", "whole.gif", "whole.webp", "whole.avif", "whole.tif", "whole.svg" };

/// A file of worker/testdata/formats, read whole; free it with t.allocator.
fn formatFile(name: []const u8) ![]u8 {
    const rel = try std.mem.concat(t.allocator, u8, &.{ build_paths.testdata, "/formats/", name });
    defer t.allocator.free(rel);
    const full = try os.fullPath(t.allocator, rel);
    defer t.allocator.free(full);
    return os.readFile(t.allocator, full, 1 << 20);
}

/// Whether a call ended in a stated way: a picture, or the file refused
/// with a code the app turns into a failed job.
fn stated(rc: c_int) bool {
    return rc == shims.ok or rc == shims.unsupported or rc == shims.decode_failed;
}

/// Makes a thumbnail with a probe and a model's input, fitted and warped, of
/// bytes that may be damaged, and fails the test unless both end in a stated way.
fn damagedOnce(name: []const u8, bytes: []const u8) !void {
    var made: Made = undefined;
    const thumb = make(bytes, testParams(shims.format_webp, true), &made);
    if (thumb == shims.ok) made.free();
    var out: [16 * 16 * 3]u8 = undefined;
    const spec = [_]shims.Prep{.{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bicubic, .pad_rgb = .{ 0, 0, 0 } }};
    const outs = [_][*]u8{&out};
    var w: c_int = 0;
    var h: c_int = 0;
    const input = shims.rl_prepare(bytes.ptr, bytes.len, &spec, 1, &outs, &w, &h);
    const warp = shims.rl_prepare_warp(bytes.ptr, bytes.len, &spec[0], &.{ 0.5, -0.25, 0.25, 0.5, 3, -2 }, &out);
    shims.rl_vips_free(shims.rl_vips_error());
    if (stated(thumb) and stated(input) and stated(warp)) return;
    std.debug.print("{s}, {d} bytes: thumbnail {d}, model input {d}, warped {d}\n", .{ name, bytes.len, thumb, input, warp });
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
