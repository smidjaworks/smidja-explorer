//! smidja-worker: start-up and the reader loop (docs/worker.md, part 1).
//!
//! One thread reads stdin line by line and hands each request on: control
//! methods to a single control thread, everything else to the decode pool.
//! Every thread answers through one locked writer. The worker keeps no state
//! between runs and writes no files.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const pool = @import("pool.zig");
const handlers = @import("handlers.zig");
const image = @import("image.zig");

const Job = *protocol.Request;

var reply: protocol.ReplyWriter = undefined;
var ctx: handlers.Context = undefined;

fn run(job: Job) void {
    handlers.handle(&ctx, job);
}

/// A request that was queued but not started when stdin closed is discarded.
fn drop(job: Job) void {
    job.destroy();
}

/// Splits what `Source.read` gives into lines. A line longer than the limit
/// is `error.LineTooLong`, which the caller treats as fatal.
fn LineReader(comptime Source: type) type {
    return struct {
        const Self = @This();

        alloc: std.mem.Allocator,
        source: Source,
        mem: []u8,
        start: usize = 0,
        end: usize = 0,

        fn init(alloc: std.mem.Allocator, source: Source) !Self {
            return .{ .alloc = alloc, .source = source, .mem = try alloc.alloc(u8, 64 * 1024) };
        }

        fn deinit(self: *Self) void {
            self.alloc.free(self.mem);
        }

        /// The next line without its line feed or a carriage return before
        /// it, or null at end of input. The slice is valid until the next call.
        fn next(self: *Self) !?[]const u8 {
            var scanned = self.start;
            while (true) {
                if (std.mem.indexOfScalarPos(u8, self.mem[0..self.end], scanned, '\n')) |nl| return try self.take(nl);
                scanned = self.end;
                // With no line feed among them, this many bytes are too many.
                if (self.end - self.start >= protocol.max_line) return error.LineTooLong;
                scanned -= self.compact();
                if (self.end == self.mem.len) {
                    self.mem = try self.alloc.realloc(self.mem, @min(self.mem.len * 2, protocol.max_line + 1));
                }
                const got = try self.source.read(self.mem[self.end..]);
                // A last line with no line feed is not a message; it is dropped.
                if (got == 0) return null;
                self.end += got;
            }
        }

        /// The line that ends at the line feed at `nl`, which counts towards
        /// the limit.
        fn take(self: *Self, nl: usize) error{LineTooLong}![]const u8 {
            if (nl - self.start >= protocol.max_line) return error.LineTooLong;
            var line = self.mem[self.start..nl];
            self.start = nl + 1;
            if (line.len > 0 and line[line.len - 1] == '\r') line = line[0 .. line.len - 1];
            return line;
        }

        /// Moves the unread bytes to the front; returns how far they moved.
        fn compact(self: *Self) usize {
            const moved = self.start;
            if (moved == 0) return 0;
            std.mem.copyForwards(u8, self.mem[0 .. self.end - moved], self.mem[moved..self.end]);
            self.end -= moved;
            self.start = 0;
            return moved;
        }
    };
}

const Stdin = struct {
    fn read(_: Stdin, buf: []u8) os.ReadError!usize {
        return os.readStdin(buf);
    }
};

pub fn main(init: std.process.Init.Minimal) !void {
    os.setup();
    const alloc = std.heap.c_allocator;

    const args = try init.args.toSlice(alloc);
    for (args[1..]) |arg| {
        const prefix = "--log=";
        if (!std.mem.startsWith(u8, arg, prefix) or !protocol.setLevel(arg[prefix.len..])) {
            protocol.log(.err, "unknown argument {s}; the only one is --log=error|warn|info|debug", .{arg});
            std.process.exit(1);
        }
    }

    reply = protocol.ReplyWriter.init(alloc);
    ctx = .{ .reply = &reply, .images = image.init() };
    if (!ctx.images) protocol.log(.err, "libvips did not start; thumbnail will fail", .{});

    const cores = std.Thread.getCpuCount() catch 4;
    var decode: pool.Pool(Job) = undefined;
    try decode.start(alloc, cores, run);
    var control: pool.Pool(Job) = undefined;
    try control.start(alloc, 1, run);
    protocol.log(.info, "worker {s} started, {d} decode threads", .{ protocol.worker_version, cores });

    var lines = try LineReader(Stdin).init(alloc, .{});
    var greeted = false;
    while (lines.next() catch |err| switch (err) {
        error.LineTooLong => protocol.fatal("a request line is longer than 8 MiB"),
        else => return err,
    }) |line| {
        switch (try protocol.parseLine(alloc, line)) {
            .reject => |r| reply.fail(r.id, .bad_request, r.message),
            .request => |req| {
                if (protocol.orderProblem(greeted, req.method)) |msg| {
                    reply.fail(req.id, .bad_request, msg);
                    req.destroy();
                    continue;
                }
                greeted = true;
                const target = if (req.method.isControl()) &control else &decode;
                if (!try target.submit(req)) req.destroy();
            },
        }
    }

    // End of input: started requests finish, queued ones are dropped.
    control.stop(drop);
    decode.stop(drop);
    protocol.log(.info, "stdin closed, stopping", .{});
}

/// Hands out `data` a few bytes at a time, as a pipe might.
const TestSource = struct {
    data: []const u8,
    at: usize = 0,
    step: usize = 7,

    fn read(self: *TestSource, buf: []u8) !usize {
        const n = @min(buf.len, self.step, self.data.len - self.at);
        @memcpy(buf[0..n], self.data[self.at..][0..n]);
        self.at += n;
        return n;
    }
};

fn testLines(data: []const u8, step: usize) !LineReader(*TestSource) {
    const source = try std.testing.allocator.create(TestSource);
    source.* = .{ .data = data, .step = step };
    return LineReader(*TestSource).init(std.testing.allocator, source);
}

fn freeLines(lines: *LineReader(*TestSource)) void {
    std.testing.allocator.destroy(lines.source);
    lines.deinit();
}

test "lines are split at line feeds, a carriage return before one is dropped" {
    var lines = try testLines("a\r\n\nbc\nlast without a line feed", 2);
    defer freeLines(&lines);
    for ([_][]const u8{ "a", "", "bc" }) |want| try std.testing.expectEqualStrings(want, (try lines.next()).?);
    try std.testing.expect(try lines.next() == null);
}

test "a line may be 8 MiB with its line feed, and no longer" {
    const alloc = std.testing.allocator;
    const data = try alloc.alloc(u8, 2 * protocol.max_line + 1);
    defer alloc.free(data);
    @memset(data, 'x');
    // The first line is the longest allowed, the second one byte longer.
    data[protocol.max_line - 1] = '\n';
    data[data.len - 1] = '\n';
    var lines = try testLines(data, 1 << 20);
    defer freeLines(&lines);
    try std.testing.expectEqual(protocol.max_line - 1, (try lines.next()).?.len);
    try std.testing.expectError(error.LineTooLong, lines.next());

    // The same line read in one piece, its line feed already there.
    var whole = try testLines(data[protocol.max_line..], data.len);
    defer freeLines(&whole);
    whole.mem = try alloc.realloc(whole.mem, protocol.max_line + 1);
    try std.testing.expectError(error.LineTooLong, whole.next());
}

test {
    _ = protocol;
    _ = handlers;
    _ = pool;
    _ = image;
    _ = @import("labels.zig");
    _ = @import("cache.zig");
    _ = @import("prep.zig");
    _ = @import("ort.zig");
    _ = @import("models.zig");
    _ = @import("infer.zig");
    _ = @import("modeltest.zig");
    _ = @import("contract.zig");
}
