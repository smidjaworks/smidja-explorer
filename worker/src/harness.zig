//! Drives the handlers as the reader would and reads the replies back, for
//! the tests of the model path (modeltest.zig on the CPU, gputest.zig on
//! the graphics card), and unpacks the numbers of a reply for them and for
//! contract.zig. Tests only.

const std = @import("std");
const protocol = @import("protocol.zig");
const handlers = @import("handlers.zig");
const image = @import("image.zig");
const os = @import("os.zig");

const t = std.testing;

/// Sends request lines to the handlers and collects the reply lines.
pub const Harness = struct {
    out: protocol.Buf,
    reply: protocol.ReplyWriter,
    ctx: handlers.Context,
    seen: usize = 0,

    pub fn init(self: *Harness) !void {
        self.out = protocol.Buf.init(t.allocator);
        self.reply = protocol.ReplyWriter.init(t.allocator);
        self.reply.capture = &self.out;
        self.ctx = .{ .reply = &self.reply, .images = image.init() };
        try t.expect(self.ctx.images);
    }

    pub fn deinit(self: *Harness) void {
        self.out.deinit();
        self.reply.line.deinit();
    }

    /// Hands one line to the handlers on this thread, as a pool thread would.
    pub fn send(self: *Harness, line: []const u8) !void {
        handlers.handle(&self.ctx, (try protocol.parseLine(t.allocator, line)).request);
    }

    /// The reply to `id`, waiting for it: model replies come from the
    /// inference thread. Owned by the caller's arena.
    pub fn result(self: *Harness, arena: std.mem.Allocator, id: u64) !std.json.Value {
        var waited: u32 = 0;
        while (waited < 60_000) : (waited += 5) {
            if (try self.find(arena, id)) |v| return v;
            os.sleepMs(5);
        }
        return error.NoReply;
    }

    fn find(self: *Harness, arena: std.mem.Allocator, id: u64) !?std.json.Value {
        self.reply.lock.lock();
        const text = try arena.dupe(u8, self.out.slice());
        self.reply.lock.unlock();
        var lines = std.mem.splitScalar(u8, text, '\n');
        while (lines.next()) |line| {
            if (line.len == 0) continue;
            const v = try std.json.parseFromSliceLeaky(std.json.Value, arena, line, .{});
            if (v.object.get("id").?.integer == id) return v;
        }
        return null;
    }

    /// Sends a line and returns its reply's `result`, failing on an error.
    pub fn ok(self: *Harness, arena: std.mem.Allocator, id: u64, line: []const u8) !std.json.Value {
        try self.send(line);
        const v = try self.result(arena, id);
        if (v.object.get("error")) |e| {
            std.debug.print("request {d}: {s}: {s}\n", .{ id, e.object.get("code").?.string, e.object.get("message").?.string });
            return error.TestUnexpectedResult;
        }
        return v.object.get("result").?;
    }

    /// Sends a line and returns the code of its reply's error.
    pub fn failed(self: *Harness, arena: std.mem.Allocator, id: u64, line: []const u8) ![]const u8 {
        try self.send(line);
        const v = try self.result(arena, id);
        const e = v.object.get("error") orelse return error.TestUnexpectedResult;
        return e.object.get("code").?.string;
    }

    /// The message of an error reply.
    pub fn message(self: *Harness, arena: std.mem.Allocator, id: u64) ![]const u8 {
        const v = try self.result(arena, id);
        return v.object.get("error").?.object.get("message").?.string;
    }
};

/// A JSON string of a path, its backslashes escaped.
pub fn quoted(arena: std.mem.Allocator, path: []const u8) ![]u8 {
    var b = protocol.Buf.init(arena);
    try b.string(path);
    return @constCast(b.slice());
}

/// The numbers of a tensor as the protocol packs them: little endian,
/// float32 or half precision.
pub fn floatsOf(a: std.mem.Allocator, bytes: []const u8, f16_: bool) ![]f32 {
    const size: usize = if (f16_) 2 else 4;
    if (bytes.len % size != 0) return error.CutNumber;
    const out = try a.alloc(f32, bytes.len / size);
    for (out, 0..) |*v, i| {
        v.* = if (f16_)
            @floatCast(@as(f16, @bitCast(std.mem.readInt(u16, bytes[i * 2 ..][0..2], .little))))
        else
            @bitCast(std.mem.readInt(u32, bytes[i * 4 ..][0..4], .little));
    }
    return out;
}
