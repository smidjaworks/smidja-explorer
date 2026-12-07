//! The wire format: docs/design/protocol.md, version 2.
//!
//! This file holds what every method shares: the envelope, the error codes,
//! field reading with validation, the output buffer, the reply writer and the
//! stderr log. Typed params and results for each method are added beside the
//! code that handles them.

const std = @import("std");
const builtin = @import("builtin");
const os = @import("os.zig");

pub const version = 2;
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

/// Why a step failed, as the reply will say it: the code and a message of
/// at most 400 bytes. `fail` fills it and gives the error to return, so a
/// step deep inside reports exactly what the reply says:
///
///     return why.fail(.unsupported, "input {s} is {s}", .{ name, kind });
pub const Failure = struct {
    code: ErrorCode = .internal,
    mem: [400]u8 = undefined,
    len: usize = 0,

    pub fn fail(self: *Failure, code: ErrorCode, comptime fmt: []const u8, args: anytype) error{Failed} {
        self.code = code;
        const written: []const u8 = std.fmt.bufPrint(&self.mem, fmt, args) catch &self.mem;
        self.len = written.len;
        return error.Failed;
    }

    pub fn message(self: *const Failure) []const u8 {
        return self.mem[0..self.len];
    }
};

pub const Method = enum {
    hello,
    thumbnail,
    header,
    load_runtime,
    load_model,
    unload_model,
    embed,
    tag,
    detect,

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

    /// A finite float32 as the shortest JSON number that reads back as the
    /// same float32.
    pub fn float(self: *Buf, v: f32) !void {
        var tmp: [64]u8 = undefined;
        try self.raw(std.fmt.bufPrint(&tmp, "{d}", .{v}) catch unreachable);
    }

    /// Writes `s` as a JSON string, quotes included. Bytes that are not
    /// UTF-8 become U+FFFD, so a line is valid UTF-8 whatever a library said.
    pub fn string(self: *Buf, s: []const u8) !void {
        try self.byte('"');
        var i: usize = 0;
        while (i < s.len) {
            const n = charLength(s[i..]);
            switch (n) {
                0 => try self.raw("\u{FFFD}"),
                1 => try self.escaped(s[i]),
                else => try self.raw(s[i..][0..n]),
            }
            i += @max(n, 1);
        }
        try self.byte('"');
    }

    /// One ASCII character inside a JSON string.
    fn escaped(self: *Buf, c: u8) !void {
        const hex = "0123456789abcdef";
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

    /// Writes each field of `values` as `"name":value`: an integer as a
    /// number, `Base64` and `Raw` as they say, anything else as a string.
    pub fn fields(self: *Buf, values: anytype) !void {
        inline for (@typeInfo(@TypeOf(values)).@"struct".field_names) |name| {
            try self.key(name);
            try self.value(@field(values, name));
        }
    }

    /// `fields` in braces: a whole JSON object.
    pub fn object(self: *Buf, values: anytype) !void {
        try self.byte('{');
        try self.fields(values);
        try self.byte('}');
    }

    fn value(self: *Buf, v: anytype) !void {
        const T = @TypeOf(v);
        if (T == Base64) return self.base64(v.bytes);
        if (T == Raw) return self.raw(v.json);
        switch (@typeInfo(T)) {
            .int, .comptime_int => return self.int(v),
            else => return self.string(v),
        }
    }
};

/// The result of a method that has nothing to say: `load_model`,
/// `unload_model`.
pub const empty_result = "{}";

/// A field's value written as base64 (`Buf.fields`).
pub const Base64 = struct { bytes: []const u8 };
/// A field's value that is JSON already (`Buf.fields`).
pub const Raw = struct { json: []const u8 };

/// How many bytes the character at the start of `s` takes, or 0 when they
/// are not UTF-8.
fn charLength(s: []const u8) usize {
    const n = std.unicode.utf8ByteSequenceLength(s[0]) catch return 0;
    if (n > s.len) return 0;
    _ = std.unicode.utf8Decode(s[0..n]) catch return 0;
    return n;
}

/// At most `max` bytes of `s`, cut at the start of a character. It backs up
/// no further than one character can be long, so bytes that are not UTF-8
/// are cut where they are.
pub fn cutText(s: []const u8, max: usize) []const u8 {
    if (s.len <= max) return s;
    var n = max;
    while (n + 3 > max and n > 0 and s[n] & 0xC0 == 0x80) n -= 1;
    return s[0..n];
}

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
    /// Tests only: the fields the handler's reader asks for are noted here.
    asked: ?*Asked = null,

    pub fn allocator(self: *Request) std.mem.Allocator {
        return self.arena.allocator();
    }

    pub fn destroy(self: *Request) void {
        const backing = self.arena.child_allocator;
        self.arena.deinit();
        backing.destroy(self);
    }
};

/// The names of the fields a reader asked for, each on a line of its own
/// with its path from the params: `model`, `input.kind`. Tests only: the
/// contract test finds a field of a golden request the worker never reads.
pub const Asked = struct {
    names: Buf,

    pub fn has(self: *const Asked, path: []const u8) bool {
        var lines = std.mem.splitScalar(u8, self.names.slice(), '\n');
        while (lines.next()) |line| {
            if (std.mem.eql(u8, line, path)) return true;
        }
        return false;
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
    /// Tests only: where the names asked for are noted, and this object's
    /// path from the params, ending in a dot.
    asked: ?*Asked = null,
    path: []const u8 = "",

    pub fn init(req: *Request) Fields {
        return .{ .obj = req.params, .alloc = req.allocator(), .asked = req.asked };
    }

    /// The field `name`, or null when the object does not have it.
    fn get(self: *Fields, name: []const u8) ?std.json.Value {
        if (self.asked) |asked| {
            for ([_][]const u8{ self.path, name, "\n" }) |part| asked.names.raw(part) catch {};
        }
        return self.obj.get(name);
    }

    fn fail(self: *Fields, name: []const u8, comptime what: []const u8) void {
        if (self.problem != null) return;
        self.problem = std.fmt.allocPrint(self.alloc, "{s} " ++ what, .{name}) catch "a field is missing or invalid";
    }

    /// A required string.
    pub fn str(self: *Fields, name: []const u8) []const u8 {
        const v = self.get(name) orelse {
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
        if (self.get(name) == null) return default;
        return self.str(name);
    }

    /// An integer within `min..max`. Required when `default` is null.
    pub fn int(self: *Fields, name: []const u8, min: i64, max: i64, default: ?i64) i64 {
        const v = self.get(name) orelse {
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
        const v = self.get(name) orelse return default;
        if (v != .bool) {
            self.fail(name, "must be true or false");
            return default;
        }
        return v.bool;
    }

    /// A required list of `min_len` to `max_len` non-negative integers.
    pub fn intList(self: *Fields, name: []const u8, min_len: usize, max_len: usize) void {
        const v = self.get(name) orelse return self.fail(name, "is required");
        if (v != .array) return self.fail(name, "must be a list of non-negative integers");
        for (v.array.items) |item| {
            if (item != .integer or item.integer < 0) return self.fail(name, "must be a list of non-negative integers");
        }
        if (v.array.items.len < min_len or v.array.items.len > max_len) self.fail(name, "has the wrong length");
    }

    /// The object `name` as its own `Fields`, or null when it is not there
    /// (a problem when `required`). Read it, then hand it to `adopt`.
    pub fn nested(self: *Fields, name: []const u8, required: bool) ?Fields {
        const v = self.get(name) orelse {
            if (required) self.fail(name, "is required");
            return null;
        };
        if (v != .object) {
            self.fail(name, "must be an object");
            return null;
        }
        var inner: Fields = .{ .obj = v.object, .alloc = self.alloc, .asked = self.asked };
        if (self.asked != null) inner.path = std.mem.concat(self.alloc, u8, &.{ self.path, name, "." }) catch "";
        return inner;
    }

    /// Takes the first problem of a nested object's fields, named under
    /// `prefix`.
    pub fn adopt(self: *Fields, inner: Fields, prefix: []const u8) void {
        if (self.problem != null) return;
        if (inner.problem) |msg| {
            self.problem = std.fmt.allocPrint(self.alloc, "{s}.{s}", .{ prefix, msg }) catch msg;
        }
    }

    /// An optional number from `min` to `max`.
    pub fn numberOr(self: *Fields, name: []const u8, min: f64, max: f64, default: f64) f64 {
        if (self.get(name) == null) return default;
        return self.number(name, min, max);
    }

    /// A required list of three numbers.
    pub fn triple(self: *Fields, name: []const u8) [3]f32 {
        var out: [3]f32 = .{ 0, 0, 1 };
        const v = self.get(name) orelse {
            self.fail(name, "is required");
            return out;
        };
        if (v != .array or v.array.items.len != 3) {
            self.fail(name, "must be a list of three numbers");
            return out;
        }
        for (v.array.items, 0..) |item, i| {
            out[i] = switch (item) {
                .float => |f| @floatCast(f),
                .integer => |n| @floatFromInt(n),
                else => {
                    self.fail(name, "must be a list of three numbers");
                    return .{ 0, 0, 1 };
                },
            };
        }
        return out;
    }

    /// An optional colour: three integers from 0 to 255.
    pub fn rgbOr(self: *Fields, name: []const u8, default: [3]u8) [3]u8 {
        const v = self.get(name) orelse return default;
        var out = default;
        if (v != .array or v.array.items.len != 3) {
            self.fail(name, "must be three integers from 0 to 255");
            return default;
        }
        for (v.array.items, 0..) |item, i| {
            if (item != .integer or item.integer < 0 or item.integer > 255) {
                self.fail(name, "must be three integers from 0 to 255");
                return default;
            }
            out[i] = @intCast(item.integer);
        }
        return out;
    }

    /// A required, non-empty list of strings.
    pub fn strList(self: *Fields, name: []const u8) []const std.json.Value {
        const v = self.get(name) orelse {
            self.fail(name, "is required");
            return &.{};
        };
        if (v != .array or v.array.items.len == 0) {
            self.fail(name, "must be a list of strings");
            return &.{};
        }
        for (v.array.items) |item| {
            if (item != .string) {
                self.fail(name, "must be a list of strings");
                return &.{};
            }
        }
        return v.array.items;
    }

    /// An optional list of 1 to `max_len` strings; empty when it is not there.
    pub fn strListOr(self: *Fields, name: []const u8, max_len: usize) []const std.json.Value {
        if (self.get(name) == null) return &.{};
        const items = self.strList(name);
        if (items.len > max_len) self.fail(name, "is too long");
        return items;
    }

    /// A required list of exactly `out.len` finite numbers, into `out`.
    pub fn numbers(self: *Fields, name: []const u8, out: []f64) void {
        const v = self.get(name) orelse return self.fail(name, "is required");
        if (v != .array or v.array.items.len != out.len) return self.fail(name, "has the wrong number of numbers");
        for (v.array.items, out) |item, *o| {
            o.* = switch (item) {
                .float => |f| f,
                .integer => |n| @floatFromInt(n),
                else => return self.fail(name, "must be a list of numbers"),
            };
            if (!std.math.isFinite(o.*)) return self.fail(name, "must be a list of numbers");
        }
    }

    /// An optional string that must be one of `allowed`.
    pub fn oneOf(self: *Fields, name: []const u8, allowed: []const []const u8, default: []const u8) []const u8 {
        const got = self.strOr(name, default);
        for (allowed) |a| {
            if (std.mem.eql(u8, got, a)) return got;
        }
        self.fail(name, "has an unknown value");
        return default;
    }

    /// A number from `min` to `max`; integers are accepted.
    pub fn number(self: *Fields, name: []const u8, min: f64, max: f64) f64 {
        const v = self.get(name) orelse {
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
    /// Tests only: lines go here instead of stdout.
    capture: ?*Buf = null,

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

    /// Answers `id` with `why` when `result` is `Failed` and gives false;
    /// gives true when it succeeded. Out of memory is handed back. The work
    /// is done before the call, filling `why` as it fails:
    /// `if (try reply.attempt(id, &why, work(&why))) ...`.
    pub fn attempt(self: *ReplyWriter, id: u64, why: *const Failure, result: error{ Failed, OutOfMemory }!void) error{OutOfMemory}!bool {
        result catch |err| switch (err) {
            error.Failed => {
                self.fail(id, why.code, why.message());
                return false;
            },
            error.OutOfMemory => return error.OutOfMemory,
        };
        return true;
    }

    pub fn fail(self: *ReplyWriter, id: u64, code: ErrorCode, message: []const u8) void {
        self.lock.lock();
        defer self.lock.unlock();
        self.failLocked(id, code, message);
    }

    fn failLocked(self: *ReplyWriter, id: u64, code: ErrorCode, message: []const u8) void {
        // Room for 400 bytes of message each escaped to six.
        var body_mem: [4096]u8 = undefined;
        var fixed = std.heap.FixedBufferAllocator.init(&body_mem);
        var body = Buf.init(fixed.allocator());
        errorBody(&body, code, message) catch {
            body.reset();
            errorBody(&body, code, "") catch unreachable;
        };
        self.build(id, "error", body.slice()) catch fatal("out of memory while writing an error");
        self.flush();
    }

    fn build(self: *ReplyWriter, id: u64, field: []const u8, body: []const u8) !void {
        self.line.reset();
        try self.line.byte('{');
        try self.line.fields(.{ .id = id });
        try self.line.key(field);
        try self.line.raw(body);
        try self.line.raw("}\n");
    }

    fn flush(self: *ReplyWriter) void {
        if (self.capture) |c| return c.raw(self.line.slice()) catch fatal("out of memory in a test");
        os.writeAll(.stdout, self.line.slice()) catch fatal("writing to stdout failed");
    }
};

/// The `error` object of a reply. The message is for the log, and a
/// library's text can be long: it is cut to 400 bytes.
fn errorBody(body: *Buf, code: ErrorCode, message: []const u8) !void {
    try body.object(.{ .code = code.name(), .message = cutText(message, 400) });
}

// ---------------------------------------------------------------------------
// Log and fatal errors
// ---------------------------------------------------------------------------

pub const Level = enum(u8) { err = 0, warn = 1, info = 2, debug = 3 };

/// The worker logs info and above. A test logs errors only: a passing
/// `zig build test` then prints nothing, not the libvips warnings of the
/// broken test images, which the build runner shows under "failed command"
/// even when every test passed. A test that wants the log sets the level.
var log_level: Level = if (builtin.is_test) .err else .info;
var log_lock: os.Mutex = .{};

/// Whether debug lines are logged: libraries are then asked for their
/// verbose output too.
pub fn debugging() bool {
    return log_level == .debug;
}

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

test "an object from a struct of fields" {
    var b = Buf.init(t.allocator);
    defer b.deinit();
    try b.object(.{ .n = @as(u64, 3), .s = "x", .b = Base64{ .bytes = "hi!" }, .r = Raw{ .json = "[]" } });
    try t.expectEqualStrings("{\"n\":3,\"s\":\"x\",\"b\":\"aGkh\",\"r\":[]}", b.slice());
}

test "a string is written as UTF-8 whatever it holds" {
    var b = Buf.init(t.allocator);
    defer b.deinit();
    // Valid, a lone continuation byte, a surrogate, a character cut short.
    try b.string("\xc3\xa9\x80a\xed\xa0\x80\xe2\x82");
    try t.expectEqualStrings("\"\xc3\xa9\u{FFFD}a\u{FFFD}\u{FFFD}\u{FFFD}\u{FFFD}\u{FFFD}\"", b.slice());
    try t.expect(std.unicode.utf8ValidateSlice(b.slice()));
}

test "a message is cut at a character, and never to nothing" {
    const accented = "\xc3\xa9" ++ "\xc3\xa9" ++ "\xc3\xa9";
    try t.expectEqualStrings("\xc3\xa9\xc3\xa9", cutText(accented, 5));
    try t.expectEqualStrings(accented, cutText(accented, 6));
    const junk = &@as([500]u8, @splat(0x80));
    try t.expect(cutText(junk, 400).len >= 397);
}

test "an error body keeps a long message of control characters" {
    var mem: [4096]u8 = undefined;
    var fixed = std.heap.FixedBufferAllocator.init(&mem);
    var body = Buf.init(fixed.allocator());
    try errorBody(&body, .decode_failed, &@as([500]u8, @splat(1)));
    try t.expect(std.mem.startsWith(u8, body.slice(), "{\"code\":\"decode_failed\",\"message\":\"\\u0001"));
    try t.expectEqual(@as(usize, 400 * 6 + 37), body.slice().len);
}
