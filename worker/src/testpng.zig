//! Test images made by hand: a PNG of any size, depth and colour type, with
//! extra chunks. Used only by the tests; nothing here is in the worker.

const std = @import("std");

pub const Chunk = struct {
    kind: *const [4]u8,
    data: []const u8,
};

pub const Png = struct {
    width: u32,
    height: u32,
    /// Bits per sample: 8 or 16.
    depth: u8 = 8,
    /// 0 grey, 2 RGB, 4 grey and alpha, 6 RGB and alpha.
    colour: u8 = 0,
    /// The rows, top to bottom, without the filter byte of each.
    pixels: []const u8,
    /// Put in after the header, before the pixels.
    chunks: []const Chunk = &.{},
};

/// The file's bytes. The pixels are stored without compression.
pub fn png(alloc: std.mem.Allocator, p: Png) ![]u8 {
    var out: std.ArrayList(u8) = .empty;
    errdefer out.deinit(alloc);
    try out.appendSlice(alloc, "\x89PNG\r\n\x1a\n");
    var ihdr: [13]u8 = undefined;
    std.mem.writeInt(u32, ihdr[0..4], p.width, .big);
    std.mem.writeInt(u32, ihdr[4..8], p.height, .big);
    ihdr[8..13].* = .{ p.depth, p.colour, 0, 0, 0 };
    try chunk(alloc, &out, "IHDR", &ihdr);
    for (p.chunks) |c| try chunk(alloc, &out, c.kind, c.data);
    const idat = try rows(alloc, p);
    defer alloc.free(idat);
    try chunk(alloc, &out, "IDAT", idat);
    try chunk(alloc, &out, "IEND", "");
    return out.toOwnedSlice(alloc);
}

fn chunk(alloc: std.mem.Allocator, out: *std.ArrayList(u8), kind: *const [4]u8, data: []const u8) !void {
    var word: [4]u8 = undefined;
    std.mem.writeInt(u32, &word, @intCast(data.len), .big);
    try out.appendSlice(alloc, &word);
    const start = out.items.len;
    try out.appendSlice(alloc, kind);
    try out.appendSlice(alloc, data);
    std.mem.writeInt(u32, &word, std.hash.Crc32.hash(out.items[start..]), .big);
    try out.appendSlice(alloc, &word);
}

/// The rows with a filter byte of 0 each, as zlib data.
fn rows(alloc: std.mem.Allocator, p: Png) ![]u8 {
    const row = p.pixels.len / p.height;
    var raw: std.ArrayList(u8) = .empty;
    defer raw.deinit(alloc);
    for (0..p.height) |y| {
        try raw.append(alloc, 0);
        try raw.appendSlice(alloc, p.pixels[y * row ..][0..row]);
    }
    return zlibStored(alloc, raw.items);
}

/// Bytes as one stored zlib block: 65,535 at most.
fn zlibStored(alloc: std.mem.Allocator, raw: []const u8) ![]u8 {
    const n: u16 = @intCast(raw.len);
    var out: std.ArrayList(u8) = .empty;
    errdefer out.deinit(alloc);
    try out.appendSlice(alloc, &.{ 0x78, 0x01, 0x01 });
    try out.appendSlice(alloc, &std.mem.toBytes(std.mem.nativeToLittle(u16, n)));
    try out.appendSlice(alloc, &std.mem.toBytes(std.mem.nativeToLittle(u16, ~n)));
    try out.appendSlice(alloc, raw);
    var sum: [4]u8 = undefined;
    std.mem.writeInt(u32, &sum, std.hash.Adler32.hash(raw), .big);
    try out.appendSlice(alloc, &sum);
    return out.toOwnedSlice(alloc);
}

/// An iCCP chunk's data: a colour profile.
pub fn iccp(alloc: std.mem.Allocator, profile: []const u8) ![]u8 {
    const packed_profile = try zlibStored(alloc, profile);
    defer alloc.free(packed_profile);
    return std.mem.concat(alloc, u8, &.{ "swapped\x00\x00", packed_profile });
}

/// A small ICC profile of a made-up display: sRGB's primaries with red and
/// green in each other's place and a gamma of 2.2, so a picture whose
/// profile is read shows its red as green.
pub fn swappedProfile() [280]u8 {
    var out: [280]u8 = @splat(0);
    std.mem.writeInt(u32, out[0..4], out.len, .big);
    out[8..12].* = .{ 2, 0x10, 0, 0 }; // version 2.1
    out[12..24].* = "mntrRGB XYZ ".*;
    out[36..40].* = "acsp".*;
    fixed(out[68..80], .{ 0.9642, 1, 0.8249 }); // D50
    std.mem.writeInt(u32, out[128..132], 6, .big);
    const names = [6]*const [4]u8{ "rXYZ", "gXYZ", "bXYZ", "rTRC", "gTRC", "bTRC" };
    for (names, 0..) |name, i| {
        const entry = out[132 + 12 * i ..][0..12];
        entry[0..4].* = name.*;
        // Three colours of 20 bytes, then one curve for all three.
        const before: u32 = @min(i, 3);
        std.mem.writeInt(u32, entry[4..8], 204 + 20 * before, .big);
        std.mem.writeInt(u32, entry[8..12], if (i < 3) 20 else 14, .big);
    }
    const primaries = [3][3]f64{ .{ 0.3851, 0.7169, 0.0971 }, .{ 0.4361, 0.2225, 0.0139 }, .{ 0.1431, 0.0606, 0.7141 } };
    for (primaries, 0..) |colour, i| {
        const tag = out[204 + 20 * i ..][0..20];
        tag[0..4].* = "XYZ ".*;
        fixed(tag[8..20], colour);
    }
    out[264..268].* = "curv".*;
    std.mem.writeInt(u32, out[272..276], 1, .big);
    std.mem.writeInt(u16, out[276..278], 0x0233, .big); // 2.2 in 8.8 fixed point
    return out;
}

/// Three numbers as ICC writes them, 16.16 fixed point.
fn fixed(out: *[12]u8, values: [3]f64) void {
    for (values, 0..) |v, i| std.mem.writeInt(i32, out[4 * i ..][0..4], @intFromFloat(@round(v * 65536)), .big);
}

/// A tEXt chunk's data: the keyword, a zero byte, the text.
pub fn text(alloc: std.mem.Allocator, keyword: []const u8, value: []const u8) ![]u8 {
    return std.mem.concat(alloc, u8, &.{ keyword, "\x00", value });
}

/// An iTXt chunk's data, not compressed, with no language.
pub fn itext(alloc: std.mem.Allocator, keyword: []const u8, value: []const u8) ![]u8 {
    return std.mem.concat(alloc, u8, &.{ keyword, "\x00\x00\x00\x00\x00", value });
}
