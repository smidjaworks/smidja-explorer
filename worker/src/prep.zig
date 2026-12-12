//! Pre-processing of an image input (`load_model`'s `preprocess.image`): the
//! pixels from libvips, kept a while in the cache, then the tensor a model
//! reads. One decode makes the pixels of every loaded image model at once
//! (ADR 0047 §13), so a `tag` after an `embed` of the same file decodes
//! nothing.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const shims = @import("shims.zig");
const cache_mod = @import("cache.zig");
const image = @import("image.zig");

pub const Pixels = cache_mod.Pixels;

/// The element type an image input is written in, as the model file says.
pub const Elem = enum {
    float,
    float16,

    pub fn bytes(self: Elem) usize {
        return if (self == .float) 4 else 2;
    }
};

pub const Image = struct {
    /// Up to the pixels: what the cache is keyed by.
    pixels: shims.Prep,
    scale: f32 = 1.0 / 255.0,
    mean: [3]f32,
    std: [3]f32,
    bgr: bool = false,
    nhwc: bool = false,

    pub fn size(self: Image) usize {
        return @intCast(self.pixels.size);
    }

    /// Bytes of one input's tensor.
    pub fn tensorBytes(self: Image, elem: Elem) usize {
        return self.size() * self.size() * 3 * elem.bytes();
    }

    /// Normalises 8-bit RGB pixels into one input's tensor: times `scale`,
    /// less `mean`, over `std`, per channel, in the model's channel order
    /// and layout.
    pub fn write(self: Image, px: []const u8, elem: Elem, out: []u8) void {
        const plane = self.size() * self.size();
        var a: [3]f32 = undefined;
        var b: [3]f32 = undefined;
        for (0..3) |c| {
            a[c] = self.scale / self.std[c];
            b[c] = -self.mean[c] / self.std[c];
        }
        for (0..plane) |p| {
            for (0..3) |c| {
                const v = @as(f32, @floatFromInt(px[p * 3 + c])) * a[c] + b[c];
                const ch = if (self.bgr) 2 - c else c;
                const at = if (self.nhwc) p * 3 + ch else ch * plane + p;
                store(out, at, elem, v);
            }
        }
    }
};

/// Writes one number of a tensor, little endian, as float32 or float16.
pub fn store(out: []u8, at: usize, elem: Elem, v: f32) void {
    switch (elem) {
        .float => std.mem.writeInt(u32, out[at * 4 ..][0..4], @bitCast(v), .little),
        .float16 => std.mem.writeInt(u16, out[at * 2 ..][0..2], @bitCast(@as(f16, @floatCast(v))), .little),
    }
}

fn named(f: *protocol.Fields, name: []const u8, comptime options: []const []const u8, default: []const u8) c_int {
    const got = f.oneOf(name, options, default);
    for (options, 0..) |o, i| {
        if (std.mem.eql(u8, o, got)) return @intCast(i);
    }
    return 0;
}

/// The required `resize` as the shim's code.
fn fitCode(f: *protocol.Fields) c_int {
    const fit = f.str("resize");
    for ([_][]const u8{ "squash", "crop", "pad" }, 0..) |name, i| {
        if (std.mem.eql(u8, fit, name)) return @intCast(i);
    }
    if (f.problem == null) f.problem = "resize has an unknown value";
    return 0;
}

/// The `std` triple: each a number above zero, which the pixels are divided by.
fn spread(f: *protocol.Fields) [3]f32 {
    const s = f.triple("std");
    for (s) |x| {
        if (!(x > 0) or !std.math.isFinite(x)) {
            if (f.problem == null) f.problem = "std must be three numbers above zero";
            return .{ 1, 1, 1 };
        }
    }
    return s;
}

/// Reads `preprocess.image`; problems go to `f`.
pub fn parse(f: *protocol.Fields) Image {
    const size = f.int("size", 16, 4096, null);
    const fit = fitCode(f);
    return .{
        .pixels = .{
            .size = @intCast(size),
            .fit = fit,
            .interp = named(f, "interp", &.{ "bilinear", "bicubic" }, "bilinear"),
            .pad_rgb = f.rgbOr("pad_rgb", .{ 255, 255, 255 }),
        },
        .scale = @floatCast(f.numberOr("scale", 1e-9, 1e9, 1.0 / 255.0)),
        .mean = f.triple("mean"),
        .std = spread(f),
        .bgr = f.boolOr("bgr", false),
        .nhwc = f.boolOr("nhwc", false),
    };
}

/// The resized inputs of recent files, for all models.
pub var cache = cache_mod.Cache{ .alloc = std.heap.c_allocator };

/// The pixels of `path` for the pre-processing `want`, from the cache or
/// from one decode that also makes those of `others` (the other loaded
/// image models) and keeps them all. In `alloc`, the request's arena.
pub fn pixels(alloc: std.mem.Allocator, path: []const u8, want: shims.Prep, others: []const shims.Prep, max_bytes: u64, why: *protocol.Failure) error{ Failed, OutOfMemory }!Pixels {
    const stamp = os.stamp(alloc, path) catch |err| return image.fileFailure(err, path, why);
    const now = os.nowMs();
    if (try cache.get(alloc, path, .{ .stamp = stamp, .prep = want }, now)) |hit| return hit;
    const bytes = os.readFile(alloc, path, max_bytes) catch |err| return image.fileFailure(err, path, why);
    const specs = try distinct(alloc, want, others);
    const outs = try alloc.alloc([*]u8, specs.len);
    for (specs, outs) |s, *o| o.* = (try alloc.alloc(u8, pixelBytes(s))).ptr;
    var w: c_int = 0;
    var h: c_int = 0;
    const rc = shims.shim_prepare(bytes.ptr, bytes.len, specs.ptr, @intCast(specs.len), outs.ptr, &w, &h);
    if (rc != shims.ok) return image.vipsFailure(rc, path, why);
    const of = cache_mod.Size{ .width = @intCast(w), .height = @intCast(h) };
    for (specs, outs) |s, o| cache.put(path, .{ .stamp = stamp, .prep = s }, o[0..pixelBytes(s)], of, now) catch {};
    return .{ .px = outs[0][0..pixelBytes(want)], .of = of };
}

/// An affine map of a `warp` input: a, b, c, d, tx, ty.
pub const Matrix = [6]f64;

/// The pixels of `path` moved by `matrix` into the square of `want`
/// (`shim_prepare_warp`), with the upright picture's size. The file is
/// decoded for this one input: the cache keeps resized inputs, never a
/// decoded original, so a second warp of the same file decodes it again.
pub fn warped(alloc: std.mem.Allocator, path: []const u8, want: shims.Prep, matrix: Matrix, max_bytes: u64, why: *protocol.Failure) error{ Failed, OutOfMemory }!Pixels {
    const bytes = os.readFile(alloc, path, max_bytes) catch |err| return image.fileFailure(err, path, why);
    const out = try alloc.alloc(u8, pixelBytes(want));
    var w: c_int = 0;
    var h: c_int = 0;
    const rc = shims.shim_prepare_warp(bytes.ptr, bytes.len, &want, &matrix, out.ptr, &w, &h);
    if (rc != shims.ok) return image.vipsFailure(rc, path, why);
    return .{ .px = out, .of = .{ .width = @intCast(w), .height = @intCast(h) } };
}

fn pixelBytes(p: shims.Prep) usize {
    const side: usize = @intCast(p.size);
    return side * side * 3;
}

fn samePrep(a: shims.Prep, b: shims.Prep) bool {
    return a.size == b.size and a.fit == b.fit and a.interp == b.interp and std.mem.eql(u8, &a.pad_rgb, &b.pad_rgb);
}

/// `want` first, then each of `others` that differs from all before it.
fn distinct(alloc: std.mem.Allocator, want: shims.Prep, others: []const shims.Prep) error{OutOfMemory}![]shims.Prep {
    var out: std.ArrayList(shims.Prep) = .empty;
    try out.append(alloc, want);
    outer: for (others) |o| {
        for (out.items) |have| {
            if (samePrep(have, o)) continue :outer;
        }
        try out.append(alloc, o);
    }
    return out.items;
}

const t = std.testing;

fn testImage(nhwc: bool, bgr: bool) Image {
    return .{
        .pixels = .{ .size = 1, .fit = shims.fit_squash, .interp = shims.interp_bilinear, .pad_rgb = .{ 255, 255, 255 } },
        .mean = .{ 0.5, 0.5, 0.5 },
        .std = .{ 0.5, 0.25, 0.5 },
        .nhwc = nhwc,
        .bgr = bgr,
    };
}

fn testRead(out: []const u8, i: usize) f32 {
    return @bitCast(std.mem.readInt(u32, out[i * 4 ..][0..4], .little));
}

test "pixels are normalised per channel, in the model's order" {
    var out: [12]u8 = undefined;
    const px = [_]u8{ 0, 255, 51 };
    testImage(false, false).write(&px, .float, &out);
    try t.expectApproxEqAbs(@as(f32, -1), testRead(&out, 0), 1e-6);
    try t.expectApproxEqAbs(@as(f32, 2), testRead(&out, 1), 1e-6);
    try t.expectApproxEqAbs(@as(f32, -0.6), testRead(&out, 2), 1e-6);
    testImage(false, true).write(&px, .float, &out);
    try t.expectApproxEqAbs(@as(f32, -0.6), testRead(&out, 0), 1e-6);
    try t.expectApproxEqAbs(@as(f32, -1), testRead(&out, 2), 1e-6);
}

test "half precision is IEEE binary16, rounded to nearest" {
    var out: [2]u8 = undefined;
    store(&out, 0, .float16, 1.0);
    try t.expectEqual(@as(u16, 0x3c00), std.mem.readInt(u16, &out, .little));
    store(&out, 0, .float16, -0.5);
    try t.expectEqual(@as(u16, 0xb800), std.mem.readInt(u16, &out, .little));
    // 1 + 2^-11 is halfway between two halves: ties go to the even one.
    store(&out, 0, .float16, 1.0 + 1.0 / 2048.0);
    try t.expectEqual(@as(u16, 0x3c00), std.mem.readInt(u16, &out, .little));
}

test "the planes of a channel-first tensor and the pixels of a channel-last one" {
    var img = testImage(false, false);
    img.pixels.size = 2;
    const px = [_]u8{ 255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0 };
    var out: [48]u8 = undefined;
    img.write(&px, .float, &out);
    // Channel first: four reds, then four greens.
    try t.expectApproxEqAbs(@as(f32, 1), testRead(&out, 3), 1e-6);
    try t.expectApproxEqAbs(@as(f32, -2), testRead(&out, 4), 1e-6);
    img.nhwc = true;
    img.write(&px, .float, &out);
    try t.expectApproxEqAbs(@as(f32, 1), testRead(&out, 3), 1e-6);
    try t.expectApproxEqAbs(@as(f32, -2), testRead(&out, 4), 1e-6);
}

test "one decode makes each distinct pre-processing once" {
    const a = shims.Prep{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bilinear, .pad_rgb = .{ 255, 255, 255 } };
    var b = a;
    b.fit = shims.fit_pad;
    var arena = std.heap.ArenaAllocator.init(t.allocator);
    defer arena.deinit();
    const got = try distinct(arena.allocator(), a, &.{ b, a, b });
    try t.expectEqual(@as(usize, 2), got.len);
}

const testpng = @import("testpng.zig");

/// The 16 by 16 pixels libvips makes of a PNG for one pre-processing.
fn testPixels(file: []const u8, fit: c_int, pad: [3]u8) ![16 * 16 * 3]u8 {
    try t.expect(image.init());
    var out: [16 * 16 * 3]u8 = undefined;
    const spec = [_]shims.Prep{.{ .size = 16, .fit = fit, .interp = shims.interp_bilinear, .pad_rgb = pad }};
    const outs = [_][*]u8{&out};
    var w: c_int = 0;
    var h: c_int = 0;
    try t.expectEqual(shims.ok, shims.shim_prepare(file.ptr, file.len, &spec, 1, &outs, &w, &h));
    return out;
}

fn pixelAt(px: []const u8, x: usize, y: usize) [3]u8 {
    return px[(y * 16 + x) * 3 ..][0..3].*;
}

test "a wide image squashed, padded and cropped to a square" {
    // Two pixels: red, then blue.
    const file = try testpng.png(t.allocator, .{ .width = 2, .height = 1, .colour = 2, .pixels = &.{ 255, 0, 0, 0, 0, 255 } });
    defer t.allocator.free(file);
    const green = [3]u8{ 0, 255, 0 };

    const squash = try testPixels(file, shims.fit_squash, green);
    try t.expect(pixelAt(&squash, 0, 0)[0] > 200 and pixelAt(&squash, 15, 15)[2] > 200);

    // Padded on green below the one row, centred as far as whole pixels go.
    const pad = try testPixels(file, shims.fit_pad, green);
    try t.expectEqual(green, pixelAt(&pad, 8, 15));
    try t.expect(pixelAt(&pad, 0, 0)[0] > 200);

    // The centre square of a 2 by 1 image is its first pixel.
    const crop = try testPixels(file, shims.fit_crop, green);
    try t.expectEqual([3]u8{ 255, 0, 0 }, pixelAt(&crop, 15, 15));
}

test "transparent pixels take the padding colour" {
    const file = try testpng.png(t.allocator, .{ .width = 1, .height = 1, .colour = 6, .pixels = &.{ 0, 0, 0, 0 } });
    defer t.allocator.free(file);
    const px = try testPixels(file, shims.fit_squash, .{ 10, 20, 30 });
    try t.expectEqual([3]u8{ 10, 20, 30 }, pixelAt(&px, 7, 7));
}

test "bytes that are no image, and an image cut short" {
    try t.expect(image.init());
    var out: [16 * 16 * 3]u8 = undefined;
    const spec = [_]shims.Prep{.{ .size = 16, .fit = shims.fit_squash, .interp = shims.interp_bicubic, .pad_rgb = .{ 0, 0, 0 } }};
    const outs = [_][*]u8{&out};
    const text = "not an image";
    var w: c_int = 0;
    var h: c_int = 0;
    try t.expectEqual(shims.unsupported, shims.shim_prepare(text.ptr, text.len, &spec, 1, &outs, &w, &h));
    const file = try testpng.png(t.allocator, .{ .width = 4, .height = 4, .colour = 2, .pixels = &(@as([48]u8, @splat(9))) });
    defer t.allocator.free(file);
    try t.expectEqual(shims.decode_failed, shims.shim_prepare(file.ptr, 40, &spec, 1, &outs, &w, &h));
    shims.shim_vips_free(shims.shim_vips_error());
}

test "a spread of zero is refused, not divided by" {
    const p = try protocol.parseLine(std.testing.allocator, "{\"id\":1,\"method\":\"hello\",\"params\":{\"size\":224,\"resize\":\"squash\",\"mean\":[0,0,0],\"std\":[1,0,1]}}");
    const req = p.request;
    defer req.destroy();
    var f = protocol.Fields.init(req);
    const img = parse(&f);
    try std.testing.expectEqualStrings("std must be three numbers above zero", f.problem.?);
    try std.testing.expectEqual(@as(f32, 1), img.std[1]);
}
