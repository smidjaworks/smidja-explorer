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
    const idat = try zlibStored(alloc, p);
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

/// The rows with a filter byte of 0 each, as one stored zlib block.
fn zlibStored(alloc: std.mem.Allocator, p: Png) ![]u8 {
    const row = p.pixels.len / p.height;
    var raw: std.ArrayList(u8) = .empty;
    defer raw.deinit(alloc);
    for (0..p.height) |y| {
        try raw.append(alloc, 0);
        try raw.appendSlice(alloc, p.pixels[y * row ..][0..row]);
    }
    const n: u16 = @intCast(raw.items.len);
    var out: std.ArrayList(u8) = .empty;
    errdefer out.deinit(alloc);
    try out.appendSlice(alloc, &.{ 0x78, 0x01, 0x01 });
    try out.appendSlice(alloc, &std.mem.toBytes(std.mem.nativeToLittle(u16, n)));
    try out.appendSlice(alloc, &std.mem.toBytes(std.mem.nativeToLittle(u16, ~n)));
    try out.appendSlice(alloc, raw.items);
    var sum: [4]u8 = undefined;
    std.mem.writeInt(u32, &sum, std.hash.Adler32.hash(raw.items), .big);
    try out.appendSlice(alloc, &sum);
    return out.toOwnedSlice(alloc);
}

/// A tEXt chunk's data: the keyword, a zero byte, the text.
pub fn text(alloc: std.mem.Allocator, keyword: []const u8, value: []const u8) ![]u8 {
    return std.mem.concat(alloc, u8, &.{ keyword, "\x00", value });
}

/// An iTXt chunk's data, not compressed, with no language.
pub fn itext(alloc: std.mem.Allocator, keyword: []const u8, value: []const u8) ![]u8 {
    return std.mem.concat(alloc, u8, &.{ keyword, "\x00\x00\x00\x00\x00", value });
}
