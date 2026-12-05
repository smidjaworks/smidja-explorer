//! The resized inputs of recent files (ADR 0047 §13): the 8-bit pixels of a
//! model's input after resizing and padding, before normalisation, keyed by
//! path, size, modified time and the pre-processing. An entry lives 10
//! seconds; all of them together hold at most 96 MB, the oldest dropped
//! first. Decoded originals are never kept.

const std = @import("std");
const os = @import("os.zig");
const shims = @import("shims.zig");

pub const ttl_ms = 10_000;
pub const max_bytes = 96 * 1024 * 1024;

/// What decides the pixels: the file's version and the pre-processing up to
/// the pixels.
pub const Key = struct {
    stamp: os.Stamp,
    prep: shims.Prep,

    fn same(a: Key, b: Key) bool {
        return a.stamp.size == b.stamp.size and a.stamp.modified == b.stamp.modified and
            a.prep.size == b.prep.size and a.prep.fit == b.prep.fit and a.prep.interp == b.prep.interp and
            std.mem.eql(u8, &a.prep.pad_rgb, &b.prep.pad_rgb);
    }
};

/// The picture's size after its orientation tag, in pixels.
pub const Size = struct { width: u32 = 0, height: u32 = 0 };

/// An input and the size of the picture it was made from.
pub const Pixels = struct { px: []u8, of: Size = .{} };

const Entry = struct {
    path: []u8,
    key: Key,
    pixels: []u8,
    of: Size,
    at: u64,
};

pub const Cache = struct {
    alloc: std.mem.Allocator,
    lock: os.Mutex = .{},
    /// Oldest first.
    entries: std.ArrayList(Entry) = .empty,
    bytes: usize = 0,
    limit: usize = max_bytes,

    pub fn init(alloc: std.mem.Allocator) Cache {
        return .{ .alloc = alloc };
    }

    pub fn deinit(self: *Cache) void {
        for (self.entries.items) |e| self.free(e);
        self.entries.deinit(self.alloc);
    }

    /// A copy of the pixels in `out`, or null when they are not kept.
    pub fn get(self: *Cache, out: std.mem.Allocator, path: []const u8, key: Key, now: u64) error{OutOfMemory}!?Pixels {
        self.lock.lock();
        defer self.lock.unlock();
        self.expire(now);
        for (self.entries.items) |e| {
            if (Key.same(e.key, key) and std.mem.eql(u8, e.path, path)) return .{ .px = try out.dupe(u8, e.pixels), .of = e.of };
        }
        return null;
    }

    /// Keeps a copy of the pixels. An input larger than the whole limit is
    /// not kept.
    pub fn put(self: *Cache, path: []const u8, key: Key, pixels: []const u8, of: Size, now: u64) error{OutOfMemory}!void {
        if (pixels.len > self.limit) return;
        const entry = Entry{ .path = try self.alloc.dupe(u8, path), .key = key, .pixels = try self.alloc.dupe(u8, pixels), .of = of, .at = now };
        self.lock.lock();
        defer self.lock.unlock();
        self.expire(now);
        self.entries.append(self.alloc, entry) catch |err| {
            self.free(entry);
            return err;
        };
        self.bytes += pixels.len;
        while (self.bytes > self.limit) self.dropOldest();
    }

    fn expire(self: *Cache, now: u64) void {
        while (self.entries.items.len > 0 and now -| self.entries.items[0].at >= ttl_ms) self.dropOldest();
    }

    fn dropOldest(self: *Cache) void {
        const e = self.entries.orderedRemove(0);
        self.bytes -= e.pixels.len;
        self.free(e);
    }

    fn free(self: *Cache, e: Entry) void {
        self.alloc.free(e.path);
        self.alloc.free(e.pixels);
    }
};

const t = std.testing;

fn testKey(size: c_int, modified: u64) Key {
    return .{ .stamp = .{ .size = 10, .modified = modified }, .prep = .{ .size = size, .fit = shims.fit_squash, .interp = shims.interp_bilinear, .pad_rgb = .{ 255, 255, 255 } } };
}

const test_size = Size{ .width = 4, .height = 3 };

test "an input is found by path, file version and pre-processing, with its picture's size" {
    var c = Cache.init(t.allocator);
    defer c.deinit();
    try c.put("a", testKey(16, 1), "pixels", test_size, 0);
    const got = (try c.get(t.allocator, "a", testKey(16, 1), 5)).?;
    defer t.allocator.free(got.px);
    try t.expectEqualStrings("pixels", got.px);
    try t.expectEqual(test_size, got.of);
    try t.expect(try c.get(t.allocator, "b", testKey(16, 1), 5) == null);
    try t.expect(try c.get(t.allocator, "a", testKey(32, 1), 5) == null);
    try t.expect(try c.get(t.allocator, "a", testKey(16, 2), 5) == null);
}

test "an input is dropped after 10 seconds" {
    var c = Cache.init(t.allocator);
    defer c.deinit();
    try c.put("a", testKey(16, 1), "pixels", test_size, 1000);
    try t.expect(try c.get(t.allocator, "a", testKey(16, 1), 1000 + ttl_ms) == null);
    try t.expectEqual(@as(usize, 0), c.bytes);
}

test "past the limit in bytes the oldest go first" {
    var c = Cache.init(t.allocator);
    defer c.deinit();
    c.limit = 10;
    try c.put("a", testKey(16, 1), "1234", test_size, 0);
    try c.put("b", testKey(16, 1), "5678", test_size, 1);
    try c.put("c", testKey(16, 1), "9012", test_size, 2);
    try t.expectEqual(@as(usize, 8), c.bytes);
    try t.expect(try c.get(t.allocator, "a", testKey(16, 1), 3) == null);
    const b = (try c.get(t.allocator, "b", testKey(16, 1), 3)).?;
    t.allocator.free(b.px);
    try c.put("huge", testKey(16, 1), "12345678901", test_size, 4);
    try t.expectEqual(@as(usize, 2), c.entries.items.len);
}
