//! ONNX Runtime: loaded once per process from the pack folder (`load_runtime`),
//! and `Head`, one session with what the worker read from its file. Every
//! call goes through ort_shim.c, the only code that sees the header.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const shims = @import("shims.zig");

const api = shims.ort;

const State = struct {
    lock: os.Mutex = .{},
    loaded: std.atomic.Value(bool) = std.atomic.Value(bool).init(false),
    dir: []u8 = &.{},
    version: [32]u8 = @splat(0),
    cuda: bool = false,
};

var state: State = .{};

pub fn loaded() bool {
    return state.loaded.load(.acquire);
}

/// Fails `runtime_missing` until `load_runtime` has succeeded.
pub fn needLoaded(why: *protocol.Failure) error{Failed}!void {
    if (!loaded()) return why.fail(.runtime_missing, "load_runtime has not succeeded", .{});
}

/// Whether the loaded runtime offers the CUDA provider.
pub fn hasCuda() bool {
    return loaded() and state.cuda;
}

/// The `load_runtime` method.
pub fn handleLoad(reply: *protocol.ReplyWriter, req: *protocol.Request) error{OutOfMemory}!void {
    var why: protocol.Failure = .{};
    const dir = readParams(req, &why) catch return reply.fail(req.id, why.code, why.message());
    if (!try reply.attempt(req.id, &why, load(dir, &why))) return;
    var b = protocol.Buf.init(req.allocator());
    try writeResult(&b, std.mem.sliceTo(&state.version, 0), state.cuda);
    reply.ok(req.id, b.slice());
}

/// The params of `load_runtime`: the pack's folder.
pub fn readParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}![]const u8 {
    var f = protocol.Fields.init(req);
    const dir = f.str("dir");
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return dir;
}

/// The result of `load_runtime`: the version of the DLL that was loaded
/// and its providers, CUDA first when it has it.
pub fn writeResult(b: *protocol.Buf, version: []const u8, cuda: bool) error{OutOfMemory}!void {
    try b.object(.{
        .ort_version = version,
        .providers = protocol.Raw{ .json = if (cuda) "[\"cuda\",\"cpu\"]" else "[\"cpu\"]" },
    });
}

/// Loads the runtime from `dir`, once. The same folder again changes
/// nothing; another one is refused, since a process loads it once.
pub fn load(dir: []const u8, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    state.lock.lock();
    defer state.lock.unlock();
    if (loaded()) {
        if (std.mem.eql(u8, state.dir, dir)) return;
        return why.fail(.bad_request, "the runtime is loaded from another folder; restart the worker to change it", .{});
    }
    const alloc = std.heap.c_allocator;
    const get_api_base = os.loadOrt(alloc, dir) catch |err| return loadFailure(err, dir, why);
    var err_buf: [512]u8 = @splat(0);
    var cuda: c_int = 0;
    const rc = api.shim_ort_init(get_api_base, ortLog, @intFromBool(protocol.debugging()), &state.version, &cuda, &err_buf, err_buf.len);
    const said = std.mem.sliceTo(&err_buf, 0);
    if (rc == api.no_api) return why.fail(.runtime_missing, "{s}; the worker is built for {s}", .{ said, api.version });
    if (rc != api.ok) return why.fail(.internal, "onnxruntime: {s}", .{said});
    state.dir = try alloc.dupe(u8, dir);
    state.cuda = cuda != 0;
    state.loaded.store(true, .release);
    protocol.log(.info, "onnxruntime {s} loaded from {s}", .{ std.mem.sliceTo(&state.version, 0), dir });
}

fn loadFailure(err: os.LoadError, dir: []const u8, why: *protocol.Failure) error{ Failed, OutOfMemory } {
    const trimmed = std.mem.trimEnd(u8, dir, "\\/");
    const lib = "{s}" ++ std.fs.path.sep_str ++ os.ort_library;
    return switch (err) {
        error.NotFound => why.fail(.runtime_missing, lib ++ ": not found", .{trimmed}),
        error.LoadFailed => why.fail(.runtime_missing, lib ++ " could not be loaded (error {d})", .{ trimmed, os.lastError() }),
        error.NoEntryPoint => why.fail(.runtime_missing, lib ++ " has no OrtGetApiBase", .{trimmed}),
        error.InvalidPath => why.fail(.bad_request, "dir is not a valid path", .{}),
        error.Unsupported => why.fail(.runtime_missing, "ONNX Runtime cannot be loaded on this system yet", .{}),
        error.OutOfMemory => error.OutOfMemory,
    };
}

/// A log line of ONNX Runtime, into the worker's own log.
fn ortLog(level: c_int, text: [*:0]const u8) callconv(.c) void {
    const known: u8 = @intCast(std.math.clamp(level, 0, 3));
    protocol.log(@fromBackingInt(known), "{s}", .{std.mem.span(text)});
}

fn containsIgnoringCase(haystack: []const u8, needle: []const u8) bool {
    if (needle.len > haystack.len) return false;
    for (0..haystack.len - needle.len + 1) |i| {
        if (std.ascii.startsWithIgnoreCase(haystack[i..], needle)) return true;
    }
    return false;
}

fn mentions(msg: []const u8, words: []const []const u8) bool {
    for (words) |w| {
        if (containsIgnoringCase(msg, w)) return true;
    }
    return false;
}

/// Whether a runtime error is one after which the CUDA context cannot be
/// used again: the worker answers `internal` and exits with code 3.
pub fn isSticky(msg: []const u8) bool {
    return mentions(msg, &.{
        "illegal memory access",      "illegal address",            "cudaErrorIllegalAddress",
        "CUDA_ERROR_ILLEGAL_ADDRESS", "unspecified launch failure", "cudaErrorLaunchFailure",
        "misaligned address",         "illegal instruction",        "hardware stack error",
        "uncorrectable ECC",          "cudaErrorECCUncorrectable",  "context is destroyed",
    });
}

/// Whether a runtime error says memory ran out.
pub fn isOutOfMemory(msg: []const u8) bool {
    return mentions(msg, &.{ "out of memory", "Failed to allocate memory", "cudaErrorMemoryAllocation", "CUDA_ERROR_OUT_OF_MEMORY", "bad_alloc" });
}

/// The protocol's code for a runtime error that is not sticky.
pub fn codeOf(msg: []const u8) protocol.ErrorCode {
    return if (isOutOfMemory(msg)) .out_of_memory else .internal;
}

pub const Elem = enum {
    float,
    float16,
    int32,
    int64,
    other,

    fn of(code: c_int) Elem {
        return switch (code) {
            api.float => .float,
            api.float16 => .float16,
            api.int32 => .int32,
            api.int64 => .int64,
            else => .other,
        };
    }

    pub fn name(self: Elem, code: c_int) []const u8 {
        return switch (self) {
            .float => "float",
            .float16 => "float16",
            .int32 => "int32",
            .int64 => "int64",
            .other => if (code == api.int8) "int8" else "of another type",
        };
    }
};

pub const Options = struct {
    cuda: bool,
    mem_limit: usize = 0,
};

/// What one run gives: `n` rows of `width` numbers, as float32, in memory
/// of the shim's (`free`).
pub const Output = struct {
    values: []f32,
    n: usize,
    width: usize,

    pub fn row(self: Output, i: usize) []const f32 {
        return self.values[i * self.width ..][0..self.width];
    }

    pub fn free(self: Output) void {
        api.shim_ort_free(self.values.ptr);
    }
};

/// What one run of a detector gives: each of the outputs asked for, with the
/// shape the runtime gave it, as float32, in memory of the shim's (`free`).
pub const Outputs = struct {
    ios: []const api.Io,
    raw: [api.max_outputs]api.Out = undefined,

    pub fn count(self: *const Outputs) usize {
        return self.ios.len;
    }

    pub fn name(self: *const Outputs, i: usize) []const u8 {
        return std.mem.sliceTo(&self.ios[i].name, 0);
    }

    pub fn dims(self: *const Outputs, i: usize) []const i64 {
        return self.raw[i].dims[0..@intCast(self.raw[i].rank)];
    }

    pub fn values(self: *const Outputs, i: usize) []const f32 {
        var n: usize = 1;
        for (self.dims(i)) |d| n *= @intCast(@max(d, 0));
        return self.raw[i].values.?[0..n];
    }

    pub fn free(self: *const Outputs) void {
        for (self.raw[0..self.ios.len]) |o| api.shim_ort_free(o.values);
    }
};

/// How a run failed: the sticky kind ends the worker.
pub const RunError = error{ Failed, Sticky, OutOfMemory };

/// One session and what was read from its file: its single input, the
/// output read, and their types and shapes.
pub const Head = struct {
    session: *api.Session,
    file: []const u8,
    input: api.Io,
    output: [128:0]u8,
    /// The output's size per row when the file fixes it.
    width: ?usize,
    /// The outputs `runAll` reads, set by `wantOutputs`: a detector's.
    outs: []const api.Io = &.{},

    pub fn elem(self: *const Head) Elem {
        return Elem.of(self.input.elem);
    }

    pub fn inputName(self: *const Head) []const u8 {
        return std.mem.sliceTo(&self.input.name, 0);
    }

    /// The input's dimensions after the batch: -1 where it varies.
    pub fn inputDims(self: *const Head) []const i64 {
        return self.input.dims[1..@intCast(self.input.rank)];
    }

    /// Whether the batch dimension is fixed at 1: requests then run one at
    /// a time. Another fixed size is refused at open.
    pub fn one(self: *const Head) bool {
        return self.input.dims[0] == 1;
    }

    /// Opens `path` (`file` is its name for messages). `output` names the
    /// output to read; empty takes the first.
    pub fn open(alloc: std.mem.Allocator, path: []const u8, file: []const u8, output: []const u8, opts: Options, why: *protocol.Failure) error{ Failed, OutOfMemory }!Head {
        _ = os.stamp(alloc, path) catch |err| return switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            else => why.fail(.not_found, "{s}: not found", .{path}),
        };
        const model = os.ortPath(alloc, path) catch |err| return switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.InvalidPath => why.fail(.bad_request, "{s}: not a valid path", .{path}),
        };
        defer alloc.free(model);
        var err_buf: [1024]u8 = @splat(0);
        const o = api.Options{ .cuda = @intFromBool(opts.cuda), .device_id = 0, .gpu_mem_limit = opts.mem_limit };
        var session: ?*api.Session = null;
        const rc = api.shim_ort_open(model.ptr, &o, &session, &err_buf, err_buf.len);
        if (rc != api.ok) return openFailure(rc, file, std.mem.sliceTo(&err_buf, 0), why);
        var head = Head{ .session = session.?, .file = file, .input = undefined, .output = @splat(0), .width = null };
        errdefer head.close();
        try head.readInput(why);
        try head.readOutput(output, why);
        return head;
    }

    pub fn close(self: *Head) void {
        api.shim_ort_close(self.session);
    }

    fn readInput(self: *Head, why: *protocol.Failure) error{Failed}!void {
        var err_buf: [512]u8 = @splat(0);
        var ios: [1]api.Io = undefined;
        var n: c_int = 0;
        if (api.shim_ort_inputs(self.session, &ios, 1, &n, &err_buf, err_buf.len) != api.ok)
            return why.fail(.internal, "{s}: {s}", .{ self.file, std.mem.sliceTo(&err_buf, 0) });
        if (n != 1) return why.fail(.unsupported, "{s}: the model has {d} inputs; the worker feeds one", .{ self.file, n });
        self.input = ios[0];
        if (self.input.rank < 2) return why.fail(.unsupported, "{s}: input {s} has no batch dimension", .{ self.file, self.inputName() });
        const batch = self.input.dims[0];
        if (batch != -1 and batch != 1) return why.fail(.unsupported, "{s}: input {s} has a fixed batch of {d}", .{ self.file, self.inputName(), batch });
    }

    /// The session's outputs into `ios`, as many as it holds, and how many
    /// the model has.
    fn listOutputs(self: *Head, ios: *[api.max_outputs]api.Io, why: *protocol.Failure) error{Failed}!usize {
        var err_buf: [512]u8 = @splat(0);
        var n: c_int = 0;
        if (api.shim_ort_outputs(self.session, ios, ios.len, &n, &err_buf, err_buf.len) != api.ok)
            return why.fail(.internal, "{s}: {s}", .{ self.file, std.mem.sliceTo(&err_buf, 0) });
        if (n < 1) return why.fail(.unsupported, "{s}: the model has no output", .{self.file});
        return @intCast(n);
    }

    fn readOutput(self: *Head, want: []const u8, why: *protocol.Failure) error{Failed}!void {
        var ios: [api.max_outputs]api.Io = undefined;
        const count = @min(try self.listOutputs(&ios, why), ios.len);
        const io = find(ios[0..count], want) orelse return why.fail(.unsupported, "{s}: no output named {s}", .{ self.file, want });
        const name = std.mem.sliceTo(&io.name, 0);
        @memcpy(self.output[0..name.len], name);
        self.width = fixedWidth(io);
    }

    /// Sets what `runAll` reads: the outputs `names`, in that order, or with
    /// none named every output in the file's order. In `alloc`, which
    /// outlives the head.
    pub fn wantOutputs(self: *Head, alloc: std.mem.Allocator, names: []const []const u8, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
        var ios: [api.max_outputs]api.Io = undefined;
        const n = try self.listOutputs(&ios, why);
        const count = @min(n, ios.len);
        if (names.len == 0 and n > ios.len) return why.fail(.unsupported, "{s}: the model has {d} outputs; name at most {d} in outputs", .{ self.file, n, ios.len });
        const outs = try alloc.alloc(api.Io, if (names.len == 0) count else names.len);
        for (outs, 0..) |*o, i| {
            o.* = if (names.len == 0) ios[i] else find(ios[0..count], names[i]) orelse return why.fail(.unsupported, "{s}: no output named {s}", .{ self.file, names[i] });
            const e = Elem.of(o.elem);
            if (e != .float and e != .float16)
                return why.fail(.unsupported, "{s}: output {s} is {s}; only float and float16 are read", .{ self.file, std.mem.sliceTo(&o.name, 0), e.name(o.elem) });
        }
        self.outs = outs;
    }

    /// Runs `data`, a batch shaped `dims` (the batch first), and reads the
    /// output. A failure fills `why`; `error.Sticky` when the CUDA context
    /// is gone.
    pub fn run(self: *Head, data: []const u8, dims: []const i64, why: *protocol.Failure) RunError!Output {
        var out: [1]api.Out = undefined;
        try self.runInto(data, dims, &.{&self.output}, &out, why);
        return shaped(out[0].values.?, out[0].dims[0..@intCast(out[0].rank)], @intCast(dims[0]), why);
    }

    /// Runs `data` and reads every output `wantOutputs` set, each with the
    /// shape the runtime gives it.
    pub fn runAll(self: *Head, data: []const u8, dims: []const i64, why: *protocol.Failure) RunError!Outputs {
        var result = Outputs{ .ios = self.outs };
        var names: [api.max_outputs][*:0]const u8 = undefined;
        for (self.outs, 0..) |*io, i| names[i] = @ptrCast(&io.name);
        try self.runInto(data, dims, names[0..self.outs.len], result.raw[0..self.outs.len], why);
        return result;
    }

    fn runInto(self: *Head, data: []const u8, dims: []const i64, names: []const [*:0]const u8, outs: []api.Out, why: *protocol.Failure) RunError!void {
        var err_buf: [1024]u8 = @splat(0);
        const rc = api.shim_ort_run(self.session, @ptrCast(&self.input.name), self.input.elem, data.ptr, data.len, dims.ptr, @intCast(dims.len), names.ptr, @intCast(names.len), outs.ptr, &err_buf, err_buf.len);
        if (rc == api.ok) return;
        const msg = std.mem.sliceTo(&err_buf, 0);
        if (isSticky(msg)) {
            why.fail(.internal, "onnxruntime: {s}", .{msg}) catch {};
            return error.Sticky;
        }
        return why.fail(codeOf(msg), "onnxruntime: {s}", .{msg});
    }
};

/// The output named `want`, or the first when it is empty.
fn find(ios: []const api.Io, want: []const u8) ?api.Io {
    for (ios) |io| {
        if (want.len == 0 or std.mem.eql(u8, std.mem.sliceTo(&io.name, 0), want)) return io;
    }
    return null;
}

/// The output as rows, one per input of the batch.
fn shaped(values: [*]f32, dims: []const i64, n: usize, why: *protocol.Failure) error{Failed}!Output {
    var count: usize = 1;
    for (dims) |d| count *= @intCast(@max(d, 0));
    if (dims.len < 1 or dims[0] != @as(i64, @intCast(n)) or count == 0) {
        api.shim_ort_free(values);
        return why.fail(.internal, "onnxruntime: unexpected output shape", .{});
    }
    return .{ .values = values[0..count], .n = n, .width = count / n };
}

/// The number of values per row the output's shape fixes, or null.
fn fixedWidth(io: api.Io) ?usize {
    if (io.rank < 1) return null; // a scalar: the model file says so, not this code
    var w: usize = 1;
    for (io.dims[1..@intCast(io.rank)]) |d| {
        if (d < 0) return null;
        w *= @intCast(d);
    }
    return w;
}

fn openFailure(rc: c_int, file: []const u8, msg: []const u8, why: *protocol.Failure) error{Failed} {
    if (rc == api.no_provider) return why.fail(.runtime_missing, "the CUDA provider could not be added: {s}", .{msg});
    if (isOutOfMemory(msg)) return why.fail(.out_of_memory, "{s}: {s}", .{ file, msg });
    return why.fail(.unsupported, "{s}: {s}", .{ file, msg });
}

const t = std.testing;

test "sticky CUDA errors and running out of memory are told apart" {
    try t.expect(isSticky("CUDA failure 700: an illegal memory access was encountered ; GPU=0"));
    try t.expect(isSticky("CUDA error cudaErrorLaunchFailure:unspecified launch failure"));
    try t.expect(!isSticky("CUDA failure 2: out of memory"));
    try t.expectEqual(protocol.ErrorCode.out_of_memory, codeOf("Failed to allocate memory for requested buffer of size 2147483648"));
    try t.expectEqual(protocol.ErrorCode.out_of_memory, codeOf("CUDA failure 2: OUT OF MEMORY"));
    try t.expectEqual(protocol.ErrorCode.internal, codeOf("Got invalid dimensions for input"));
}

test "a missing pack is runtime_missing with the file named" {
    // Once a test has loaded the runtime, another folder is refused instead.
    if (loaded()) return error.SkipZigTest;
    var why: protocol.Failure = .{};
    try t.expectError(error.Failed, load("Z:\\no\\such\\pack\\", &why));
    try t.expectEqual(protocol.ErrorCode.runtime_missing, why.code);
    try t.expectEqualStrings("Z:\\no\\such\\pack\\onnxruntime.dll: not found", why.message());
    try t.expect(!loaded());
}
