//! rlworker: start-up and the reader loop (docs/worker.md, part 1).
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

/// Splits stdin into lines. A line longer than the limit is fatal.
const LineReader = struct {
    alloc: std.mem.Allocator,
    mem: []u8,
    start: usize = 0,
    end: usize = 0,

    fn init(alloc: std.mem.Allocator) !LineReader {
        return .{ .alloc = alloc, .mem = try alloc.alloc(u8, 64 * 1024) };
    }

    /// The next line without its line feed or a carriage return before it, or
    /// null at end of input. The slice is valid until the next call.
    fn next(self: *LineReader) !?[]const u8 {
        var scanned = self.start;
        while (true) {
            if (std.mem.indexOfScalarPos(u8, self.mem[0..self.end], scanned, '\n')) |nl| {
                var line = self.mem[self.start..nl];
                self.start = nl + 1;
                if (line.len > 0 and line[line.len - 1] == '\r') line = line[0 .. line.len - 1];
                return line;
            }
            scanned = self.end;
            if (self.end - self.start >= protocol.max_line) protocol.fatal("a request line is longer than 8 MiB");
            if (self.start > 0) {
                std.mem.copyForwards(u8, self.mem[0 .. self.end - self.start], self.mem[self.start..self.end]);
                scanned -= self.start;
                self.end -= self.start;
                self.start = 0;
            }
            if (self.end == self.mem.len) {
                self.mem = try self.alloc.realloc(self.mem, @min(self.mem.len * 2, protocol.max_line + 1));
            }
            const got = try os.readStdin(self.mem[self.end..]);
            // A last line with no line feed is not a message; it is dropped.
            if (got == 0) return null;
            self.end += got;
        }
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

    var lines = try LineReader.init(alloc);
    var greeted = false;
    while (try lines.next()) |line| {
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

test {
    _ = protocol;
    _ = handlers;
    _ = pool;
    _ = image;
}
