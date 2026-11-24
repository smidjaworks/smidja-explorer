//! A queue and a fixed pool of threads, generic over the job type.
//!
//! No priorities and no reordering: the app has already decided the order.
//! The same two types serve the decode pool (one thread per core), the control
//! thread (a pool of one) and, later, one inference thread per loaded model.

const std = @import("std");
const os = @import("os.zig");

/// A first-in, first-out queue that threads can wait on.
pub fn Queue(comptime T: type) type {
    return struct {
        const Self = @This();
        const Node = struct { item: T, next: ?*Node = null };

        alloc: std.mem.Allocator,
        lock: os.Mutex = .{},
        ready: os.Condition = .{},
        head: ?*Node = null,
        tail: ?*Node = null,
        closed: bool = false,

        pub fn init(alloc: std.mem.Allocator) Self {
            return .{ .alloc = alloc };
        }

        /// Adds an item. Returns false, without taking it, once closed.
        pub fn push(self: *Self, item: T) error{OutOfMemory}!bool {
            const node = try self.alloc.create(Node);
            node.* = .{ .item = item };
            self.lock.lock();
            defer self.lock.unlock();
            if (self.closed) {
                self.alloc.destroy(node);
                return false;
            }
            if (self.tail) |last| last.next = node else self.head = node;
            self.tail = node;
            self.ready.signal();
            return true;
        }

        /// Waits for an item. Returns null once the queue is closed and empty.
        pub fn pop(self: *Self) ?T {
            self.lock.lock();
            defer self.lock.unlock();
            while (self.head == null) {
                if (self.closed) return null;
                self.ready.wait(&self.lock);
            }
            const node = self.head.?;
            self.head = node.next;
            if (self.head == null) self.tail = null;
            const item = node.item;
            self.alloc.destroy(node);
            return item;
        }

        /// Closes the queue. Items still waiting are handed to `drop` and never
        /// run; waiting threads wake up and see the end.
        pub fn close(self: *Self, drop: ?*const fn (T) void) void {
            self.lock.lock();
            var node = self.head;
            self.head = null;
            self.tail = null;
            self.closed = true;
            self.ready.broadcast();
            self.lock.unlock();
            while (node) |n| {
                node = n.next;
                if (drop) |f| f(n.item);
                self.alloc.destroy(n);
            }
        }
    };
}

/// `threads` threads, each taking jobs from one queue and calling `run`.
pub fn Pool(comptime T: type) type {
    return struct {
        const Self = @This();

        queue: Queue(T),
        threads: []std.Thread,
        run: *const fn (T) void,
        alloc: std.mem.Allocator,

        /// The pool must not move after `start`: the threads hold its address.
        pub fn start(self: *Self, alloc: std.mem.Allocator, threads: usize, run: *const fn (T) void) !void {
            self.* = .{ .queue = Queue(T).init(alloc), .threads = try alloc.alloc(std.Thread, threads), .run = run, .alloc = alloc };
            var started: usize = 0;
            errdefer {
                self.queue.close(null);
                for (self.threads[0..started]) |th| th.join();
                alloc.free(self.threads);
            }
            while (started < threads) : (started += 1) {
                self.threads[started] = try std.Thread.spawn(.{}, loop, .{self});
            }
        }

        fn loop(self: *Self) void {
            while (self.queue.pop()) |job| self.run(job);
        }

        /// Hands a job to the pool. Returns false once the pool is stopping.
        pub fn submit(self: *Self, job: T) error{OutOfMemory}!bool {
            return self.queue.push(job);
        }

        /// Lets started jobs finish, hands queued ones to `drop`, and waits for
        /// every thread to end.
        pub fn stop(self: *Self, drop: ?*const fn (T) void) void {
            self.queue.close(drop);
            for (self.threads) |th| th.join();
            self.alloc.free(self.threads);
            self.threads = &.{};
        }
    };
}

var test_sum = std.atomic.Value(u32).init(0);

fn testAdd(n: u32) void {
    _ = test_sum.fetchAdd(n, .monotonic);
}

test "a pool runs every job it accepted before stop" {
    var q = Queue(u32).init(std.testing.allocator);
    try std.testing.expect(try q.push(1));
    try std.testing.expectEqual(@as(?u32, 1), q.pop());
    q.close(null);
    try std.testing.expect(!try q.push(2));
    try std.testing.expectEqual(@as(?u32, null), q.pop());

    var pool: Pool(u32) = undefined;
    try pool.start(std.testing.allocator, 4, testAdd);
    var i: u32 = 1;
    while (i <= 100) : (i += 1) _ = try pool.submit(i);
    // Give the threads time to drain; stop drops whatever is still queued.
    while (test_sum.load(.monotonic) < 5050) std.Thread.yield() catch {};
    pool.stop(null);
    try std.testing.expectEqual(@as(u32, 5050), test_sum.load(.monotonic));
}
