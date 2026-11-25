//! The wire format: docs/design/protocol.md, version 1.
//!
//! This file holds what every method shares: the envelope, the error codes,
//! field reading with validation, the output buffer, the reply writer and the
//! stderr log. Typed params and results for each method are added beside the
//! code that handles them.

const std = @import("std");
const os = @import("os.zig");

pub const version = 1;
pub const worker_version = "0.1.0";
/// A line is at most 8 MiB including the line feed, in both directions.
pub const max_line = 8 * 1024 * 1024;
const max_id = (1 << 53) - 1;

// ---------------------------------------------------------------------------
// Error codes and methods
// ---------------------------------------------------------------------------

pub const ErrorCode = enum {
    bad_request,
    not_found,
    decode_failed,
    unsupported,
    runtime_missing,
    model_not_ready,
    out_of_memory,
    internal,

    pub fn name(self: ErrorCode) []const u8 {
        return @tagName(self);
    }
};

pub const Method = enum {
    hello,
    thumbnail,
    load_runtime,
    load_model,
    unload_model,
    embed_image,
    embed_text,
    tag,

    pub fn fromName(s: []const u8) ?Method {
        return std.meta.stringToEnum(Method, s);
    }

    /// Control methods run one at a time, in arrival order.
    pub fn isControl(self: Method) bool {
        return switch (self) {
            .hello, .load_runtime, .load_model, .unload_model => true,
            else => false,
        };
    }
};

// ---------------------------------------------------------------------------
// Output buffer
// ---------------------------------------------------------------------------

/// A growable byte buffer with the few JSON writers the worker needs. Kept
/// here, small and plain, so it does not depend on the standard containers.
pub const Buf = struct {
    alloc: std.mem.Allocator,
    mem: []u8 = &.{},
    len: usize = 0,

    pub fn init(alloc: std.mem.Allocator) Buf {
        return .{ .alloc = alloc };
    }

    pub fn deinit(self: *Buf) void {
        if (self.mem.len > 0) self.alloc.free(self.mem);
        self.* = .{ .alloc = self.alloc };
    }

    pub fn slice(self: *const Buf) []const u8 {
        return self.mem[0..self.len];
    }

    pub fn reset(self: *Buf) void {
        self.len = 0;
    }

    fn reserve(self: *Buf, extra: usize) !void {
        const need = self.len + extra;
        if (need <= self.mem.len) return;
        var cap: usize = if (self.mem.len == 0) 256 else self.mem.len;
        while (cap < need) cap *= 2;
        self.mem = if (self.mem.len == 0) try self.alloc.alloc(u8, cap) else try self.alloc.realloc(self.mem, cap);
    }

    pub fn raw(self: *Buf, bytes: []const u8) !void {
        try self.reserve(bytes.len);
        @memcpy(self.mem[self.len..][0..bytes.len], bytes);
        self.len += bytes.len;
    }

    pub fn byte(self: *Buf, b: u8) !void {
        try self.reserve(1);
        self.mem[self.len] = b;
        self.len += 1;
    }

    pub fn int(self: *Buf, v: anytype) !void {
        var tmp: [32]u8 = undefined;
        try self.raw(std.fmt.bufPrint(&tmp, "{d}", .{v}) catch unreachable);
    }

    /// Writes `s` as a JSON string, quotes included.
    pub fn string(self: *Buf, s: []const u8) !void {
        const hex = "0123456789abcdef";
        try self.byte('"');
        for (s) |c| {
            switch (c) {
                '"' => try self.raw("\\\""),
                '\\' => try self.raw("\\\\"),
                '\n' => try self.raw("\\n"),
                '\r' => try self.raw("\\r"),
                '\t' => try self.raw("\\t"),
                0...8, 11, 12, 14...0x1f => {
                    try self.raw("\\u00");
                    try self.byte(hex[c >> 4]);
                    try self.byte(hex[c & 15]);
                },
                else => try self.byte(c),
            }
        }
        try self.byte('"');
    }

    /// Writes `"name":` with a leading comma unless it is the first field.
    pub fn key(self: *Buf, name: []const u8) !void {
        if (self.len > 0 and self.mem[self.len - 1] != '{' and self.mem[self.len - 1] != '[') try self.byte(',');
        try self.string(name);
        try self.byte(':');
    }

    /// Writes `bytes` as base64 straight into the buffer, quotes included.
    pub fn base64(self: *Buf, bytes: []const u8) !void {
        const enc = std.base64.standard.Encoder;
        const n = enc.calcSize(bytes.len);
        try self.reserve(n + 2);
        self.mem[self.len] = '"';
        _ = enc.encode(self.mem[self.len + 1 ..][0..n], bytes);
        self.mem[self.len + 1 + n] = '"';
        self.len += n + 2;
    }
};

// ---------------------------------------------------------------------------
// Requests
// ---------------------------------------------------------------------------

/// One parsed request. It owns an arena that holds the line, the parsed JSON
/// and anything the handler allocates; `destroy` frees all of it at once.
pub const Request = struct {
    arena: std.heap.ArenaAllocator,
    id: u64,
    method: Method,
    params: std.json.ObjectMap,

    pub fn allocator(self: *Request) std.mem.Allocator {
        return self.arena.allocator();
    }

    pub fn destroy(self: *Request) void {
        const backing = self.arena.child_allocator;
        self.arena.deinit();
        backing.destroy(self);
    }
};

/// A line that is not a usable request: answered at once with `bad_request`.
pub const Reject = struct {
    id: u64,
    message: []const u8,
};

pub const Parsed = union(enum) {
    request: *Request,
    reject: Reject,
};

/// Parses one line (without its line feed). Never fails for bad input: that
/// comes back as a `reject` with a static message. Fails only when memory
/// runs out.
pub fn parseLine(backing: std.mem.Allocator, line: []const u8) error{OutOfMemory}!Parsed {
    const req = try backing.create(Request);
    req.* = .{ .arena = std.heap.ArenaAllocator.init(backing), .id = 0, .method = .hello, .params = undefined };
    var keep = false;
    defer if (!keep) req.destroy();
    const a = req.arena.allocator();

    const text = try a.dupe(u8, line);
    const root = std.json.parseFromSliceLeaky(std.json.Value, a, text, .{}) catch |e| switch (e) {
        error.OutOfMemory => return error.OutOfMemory,
        else => return .{ .reject = .{ .id = 0, .message = "invalid JSON" } },
    };
    if (root != .object) return .{ .reject = .{ .id = 0, .message = "a request must be an object" } };
    const obj = root.object;

    const id_val = obj.get("id") orelse return .{ .reject = .{ .id = 0, .message = "id is required" } };
    if (id_val != .integer or id_val.integer < 1 or id_val.integer > max_id)
        return .{ .reject = .{ .id = 0, .message = "id must be an integer from 1 to 2^53 - 1" } };
    const id: u64 = @intCast(id_val.integer);

    const method_val = obj.get("method") orelse return .{ .reject = .{ .id = id, .message = "method is required" } };
    if (method_val != .string) return .{ .reject = .{ .id = id, .message = "method must be a string" } };
    const method = Method.fromName(method_val.string) orelse return .{ .reject = .{ .id = id, .message = "unknown method" } };

    const params_val = obj.get("params") orelse return .{ .reject = .{ .id = id, .message = "params is required" } };
    if (params_val != .object) return .{ .reject = .{ .id = id, .message = "params must be an object" } };

    req.id = id;
    req.method = method;
    req.params = params_val.object;
    keep = true;
    return .{ .request = req };
}

/// Why a request may not come at this point of the conversation, or null:
/// `hello` comes first, and only once.
pub fn orderProblem(greeted: bool, method: Method) ?[]const u8 {
    if (!greeted and method != .hello) return "the first request must be hello";
    if (greeted and method == .hello) return "hello was already sent";
    return null;
}

/// Reads and checks fields of `params`. The first problem is remembered in
/// `problem`, naming the field; later reads then return harmless defaults, so
/// a handler reads everything and checks once:
///
///     var f = Fields.init(req);
///     const path = f.str("path");
///     const size = f.int("size", 16, 4096, null);
///     if (f.problem) |msg| return reply.fail(req.id, .bad_request, msg);
pub const Fields = struct {
    obj: std.json.ObjectMap,
    alloc: std.mem.Allocator,
    problem: ?[]const u8 = null,

    pub fn init(req: *Request) Fields {
        return .{ .obj = req.params, .alloc = req.allocator() };
    }

    fn fail(self: *Fields, name: []const u8, comptime what: []const u8) void {
        if (self.problem != null) return;
        self.problem = std.fmt.allocPrint(self.alloc, "{s} " ++ what, .{name}) catch "a field is missing or invalid";
    }

    /// A required string.
    pub fn str(self: *Fields, name: []const u8) []const u8 {
        const v = self.obj.get(name) orelse {
            self.fail(name, "is required");
            return "";
        };
        if (v != .string) {
            self.fail(name, "must be a string");
            return "";
        }
        return v.string;
    }

    /// An optional string.
    pub fn strOr(self: *Fields, name: []const u8, default: []const u8) []const u8 {
        if (self.obj.get(name) == null) return default;
        return self.str(name);
    }

    /// An integer within `min..max`. Required when `default` is null.
    pub fn int(self: *Fields, name: []const u8, min: i64, max: i64, default: ?i64) i64 {
        const v = self.obj.get(name) orelse {
            if (default) |d| return d;
            self.fail(name, "is required");
            return min;
        };
        if (v != .integer) {
            self.fail(name, "must be an integer");
            return min;
        }
        if (v.integer < min or v.integer > max) {
            self.fail(name, "is out of range");
            return min;
        }
        return v.integer;
    }

    /// An optional boolean.
    pub fn boolOr(self: *Fields, name: []const u8, default: bool) bool {
        const v = self.obj.get(name) orelse return default;
        if (v != .bool) {
            self.fail(name, "must be true or false");
            return default;
        }
        return v.bool;
    }

    /// A required list of `min_len` to `max_len` non-negative integers.
    pub fn intList(self: *Fields, name: []const u8, min_len: usize, max_len: usize) void {
        const v = self.obj.get(name) orelse return self.fail(name, "is required");
        if (v != .array) return self.fail(name, "must be a list of non-negative integers");
        for (v.array.items) |item| {
            if (item != .integer or item.integer < 0) return self.fail(name, "must be a list of non-negative integers");
        }
        if (v.array.items.len < min_len or v.array.items.len > max_len) self.fail(name, "has the wrong length");
    }

    /// A number from `min` to `max`; integers are accepted.
    pub fn number(self: *Fields, name: []const u8, min: f64, max: f64) f64 {
        const v = self.obj.get(name) orelse {
            self.fail(name, "is required");
            return min;
        };
        const x: f64 = switch (v) {
            .float => |f| f,
            .integer => |i| @floatFromInt(i),
            else => {
                self.fail(name, "must be a number");
                return min;
            },
        };
        if (!(x >= min and x <= max)) {
            self.fail(name, "is out of range");
            return min;
        }
        return x;
    }
};

// ---------------------------------------------------------------------------
// Reply writer
// ---------------------------------------------------------------------------

/// Every thread answers through this. One lock, one write per line, so lines
/// never interleave. A failed write to stdout is fatal: exit code 2.
pub const ReplyWriter = struct {
    lock: os.Mutex = .{},
    line: Buf,

    pub fn init(alloc: std.mem.Allocator) ReplyWriter {
        return .{ .line = Buf.init(alloc) };
    }

    /// Sends `{"id":N,"result":<body>}`. `body` is a complete JSON object.
    pub fn ok(self: *ReplyWriter, id: u64, body: []const u8) void {
        self.lock.lock();
        defer self.lock.unlock();
        if (body.len + 64 > max_line) return self.failLocked(id, .internal, "the result is too large for one line");
        self.build(id, "result", body) catch return self.failLocked(id, .internal, "out of memory while writing the result");
        self.flush();
    }

    pub fn fail(self: *ReplyWriter, id: u64, code: ErrorCode, message: []const u8) void {
        self.lock.lock();
        defer self.lock.unlock();
        self.failLocked(id, code, message);
    }

    fn failLocked(self: *ReplyWriter, id: u64, code: ErrorCode, message: []const u8) void {
        var body_mem: [1024]u8 = undefined;
        var fixed = std.heap.FixedBufferAllocator.init(&body_mem);
        var body = Buf.init(fixed.allocator());
        const text = message[0..@min(message.len, 400)];
        writeError(&body, code, text) catch {
            body.reset();
            writeError(&body, code, "") catch unreachable;
        };
        self.build(id, "error", body.slice()) catch fatal("out of memory while writing an error");
        self.flush();
    }

    fn writeError(body: *Buf, code: ErrorCode, message: []const u8) !void {
        try body.byte('{');
        try body.key("code");
        try body.string(code.name());
        try body.key("message");
        try body.string(message);
        try body.byte('}');
    }

    fn build(self: *ReplyWriter, id: u64, field: []const u8, body: []const u8) !void {
        self.line.reset();
        try self.line.raw("{\"id\":");
        try self.line.int(id);
        try self.line.byte(',');
        try self.line.string(field);
        try self.line.byte(':');
        try self.line.raw(body);
        try self.line.raw("}\n");
    }

    fn flush(self: *ReplyWriter) void {
        os.writeAll(.stdout, self.line.slice()) catch fatal("writing to stdout failed");
    }
};

// ---------------------------------------------------------------------------
// Log and fatal errors
// ---------------------------------------------------------------------------

pub const Level = enum(u8) { err = 0, warn = 1, info = 2, debug = 3 };

var log_level: Level = .info;
var log_lock: os.Mutex = .{};

pub fn setLevel(name: []const u8) bool {
    const map = [_]struct { []const u8, Level }{ .{ "error", .err }, .{ "warn", .warn }, .{ "info", .info }, .{ "debug", .debug } };
    for (map) |m| {
        if (std.mem.eql(u8, m[0], name)) {
            log_level = m[1];
            return true;
        }
    }
    return false;
}

/// One line on stderr: the level, a space, then the text.
pub fn log(level: Level, comptime fmt: []const u8, args: anytype) void {
    if (@backingInt(level) > @backingInt(log_level)) return;
    const prefix = switch (level) {
        .err => "error ",
        .warn => "warn ",
        .info => "info ",
        .debug => "debug ",
    };
    var mem: [2048]u8 = undefined;
    @memcpy(mem[0..prefix.len], prefix);
    const room = mem[prefix.len .. mem.len - 1];
    const text = std.fmt.bufPrint(room, fmt, args) catch room[0..room.len];
    var n = prefix.len + text.len;
    for (mem[prefix.len..n]) |*c| {
        if (c.* == '\n' or c.* == '\r') c.* = ' ';
    }
    mem[n] = '\n';
    n += 1;
    log_lock.lock();
    defer log_lock.unlock();
    os.writeAll(.stderr, mem[0..n]) catch {};
}

/// The stream can no longer be trusted. Log the reason and exit with code 2.
pub fn fatal(comptime reason: []const u8) noreturn {
    log(.err, reason, .{});
    std.process.exit(2);
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

const t = std.testing;

test "a good request" {
    const p = try parseLine(t.allocator, "{\"id\":7,\"method\":\"thumbnail\",\"params\":{\"path\":\"a\",\"size\":256,\"quality\":80,\"extra\":1}}");
    const req = p.request;
    defer req.destroy();
    try t.expectEqual(@as(u64, 7), req.id);
    try t.expectEqual(Method.thumbnail, req.method);
    var f = Fields.init(req);
    try t.expectEqualStrings("a", f.str("path"));
    try t.expectEqual(@as(i64, 256), f.int("size", 16, 4096, null));
    try t.expect(!f.boolOr("probe", false));
    try t.expect(f.problem == null);
    _ = f.int("quality", 1, 50, null);
    try t.expectEqualStrings("quality is out of range", f.problem.?);
}

test "lines that are not requests" {
    const cases = [_]struct { []const u8, u64, []const u8 }{
        .{ "{\"id\":50,\"method\":\"thumbnail\",\"params\":{\"path\":", 0, "invalid JSON" },
        .{ "", 0, "invalid JSON" },
        .{ "[1,2,3]", 0, "a request must be an object" },
        .{ "{\"method\":\"hello\",\"params\":{}}", 0, "id is required" },
        .{ "{\"id\":1.5,\"method\":\"hello\",\"params\":{}}", 0, "id must be an integer from 1 to 2^53 - 1" },
        .{ "{\"id\":3,\"method\":\"nope\",\"params\":{}}", 3, "unknown method" },
        .{ "{\"id\":4,\"method\":\"hello\"}", 4, "params is required" },
    };
    for (cases) |c| {
        const p = try parseLine(t.allocator, c[0]);
        try t.expectEqual(c[1], p.reject.id);
        try t.expectEqualStrings(c[2], p.reject.message);
    }
}

test "hello comes first, and only once" {
    try t.expectEqualStrings("the first request must be hello", orderProblem(false, .thumbnail).?);
    try t.expect(orderProblem(false, .hello) == null);
    try t.expectEqualStrings("hello was already sent", orderProblem(true, .hello).?);
    try t.expect(orderProblem(true, .tag) == null);
}

test "json strings and base64" {
    var b = Buf.init(t.allocator);
    defer b.deinit();
    try b.byte('{');
    try b.key("path");
    try b.string("D:\\refs\\\"a\"\n\x01");
    try b.key("data");
    try b.base64("hi!");
    try b.byte('}');
    try t.expectEqualStrings("{\"path\":\"D:\\\\refs\\\\\\\"a\\\"\\n\\u0001\",\"data\":\"aGkh\"}", b.slice());
}
