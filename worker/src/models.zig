//! Loaded models (`load_model`, `unload_model`): what each one's params say,
//! its sessions, its labels, and the queue its inference thread takes
//! batches from (infer.zig). A new model of a known family is a catalogue
//! entry; a new family is a line in `roleOf` and, if it reads differently,
//! code in infer.zig.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const shims = @import("shims.zig");
const ort = @import("ort.zig");
const prep = @import("prep.zig");
const labels_mod = @import("labels.zig");
const infer = @import("infer.zig");

/// What a model's output is read as: one vector, scores per label, or
/// every output as it is, for the app to decode.
pub const Role = enum {
    embedder,
    tagger,
    detector,

    /// The method that takes a model of this role.
    pub fn method(self: Role) protocol.Method {
        return switch (self) {
            .embedder => .embed,
            .tagger => .tag,
            .detector => .detect,
        };
    }

    /// The role with its article, for a message.
    pub fn said(self: Role) []const u8 {
        return switch (self) {
            .embedder => "an embedder",
            .tagger => "a tagger",
            .detector => "a detector",
        };
    }
};

/// `arcface` is a face recogniser (SFace, AuraFace): an image in, one vector
/// out, an embedder with no text half. `yunet` is a face detector.
fn roleOf(family: []const u8) ?Role {
    const known = [_]struct { []const u8, Role }{
        .{ "siglip", .embedder },        .{ "clip", .embedder },
        .{ "danbooru-tagger", .tagger }, .{ "wd-tagger", .tagger },
        .{ "arcface", .embedder },       .{ "yunet", .detector },
    };
    for (known) |k| {
        if (std.mem.eql(u8, k[0], family)) return k[1];
    }
    return null;
}

/// The params of `load_model` the worker uses.
pub const Spec = struct {
    id: []const u8 = "",
    role: Role = .embedder,
    dir: []const u8 = "",
    image: bool = false,
    tokens: bool = false,
    image_file: []const u8 = "",
    text_file: []const u8 = "",
    labels_file: []const u8 = "",
    image_output: []const u8 = "",
    text_output: []const u8 = "",
    /// The outputs a detector returns; empty for all of them.
    outputs: []const []const u8 = &.{},
    sigmoid: bool = false,
    dim: usize = 0,
    prep: ?prep.Image = null,
    max_batch: usize = 16,
    wait_ms: u32 = 10,
    cuda: bool = true,
    mem_limit: usize = 0,
    /// The params as JSON: a second load with the same is no change.
    canon: []const u8 = "",

    /// A copy whose strings are in `alloc`.
    fn dupe(self: Spec, alloc: std.mem.Allocator) error{OutOfMemory}!Spec {
        var out = self;
        const info = @typeInfo(Spec).@"struct";
        inline for (info.field_names, info.field_types) |name, T| {
            if (T == []const u8) @field(out, name) = try alloc.dupe(u8, @field(self, name));
        }
        const outputs = try alloc.alloc([]const u8, self.outputs.len);
        for (outputs, self.outputs) |*o, name| o.* = try alloc.dupe(u8, name);
        out.outputs = outputs;
        return out;
    }
};

/// Reads the params of `load_model`: `bad_request` for a missing or
/// invalid field, `unsupported` for a family or input kind the worker has
/// no code for.
pub fn parseSpec(req: *protocol.Request, why: *protocol.Failure) error{ Failed, OutOfMemory }!Spec {
    var f = protocol.Fields.init(req);
    var s = readFields(&f);
    const family = f.str("family");
    const kinds = f.strList("inputs");
    const outputs = f.strListOr("outputs", shims.ort.max_outputs);
    readPreprocess(&f, &s);
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    s.outputs = try names(req.allocator(), outputs);
    s.role = roleOf(family) orelse return why.fail(.unsupported, "unknown model family \"{s}\"", .{family});
    for (kinds) |k| {
        if (std.mem.eql(u8, k.string, "image")) s.image = true else if (std.mem.eql(u8, k.string, "tokens")) s.tokens = true else return why.fail(.unsupported, "input kind \"{s}\" is not supported", .{k.string});
    }
    if (s.role == .detector and (!s.image or s.tokens)) return why.fail(.unsupported, "a detector reads images only", .{});
    if (missing(s)) |field| return why.fail(.bad_request, "{s} is required", .{field});
    s.canon = try std.json.Stringify.valueAlloc(req.allocator(), std.json.Value{ .object = req.params }, .{});
    return s;
}

fn names(alloc: std.mem.Allocator, values: []const std.json.Value) error{OutOfMemory}![]const []const u8 {
    const out = try alloc.alloc([]const u8, values.len);
    for (out, values) |*o, v| o.* = v.string;
    return out;
}

fn readFields(f: *protocol.Fields) Spec {
    return .{
        .id = f.str("model"),
        .dir = f.str("dir"),
        .image_file = f.strOr("image_file", ""),
        .text_file = f.strOr("text_file", ""),
        .labels_file = f.strOr("labels_file", ""),
        .image_output = f.strOr("image_output", ""),
        .text_output = f.strOr("text_output", ""),
        .sigmoid = std.mem.eql(u8, f.oneOf("activation", &.{ "none", "sigmoid" }, "none"), "sigmoid"),
        .dim = @intCast(f.int("dim", 1, 1 << 20, 0)),
        .max_batch = @intCast(f.int("max_batch", 1, 256, 16)),
        .wait_ms = @intCast(f.int("batch_wait_ms", 0, 1000, 10)),
        .cuda = std.mem.eql(u8, f.oneOf("device", &.{ "cuda", "cpu" }, "cuda"), "cuda"),
        .mem_limit = @as(usize, @intCast(f.int("gpu_mem_limit_mb", 0, 1 << 24, 0))) * 1024 * 1024,
    };
}

fn readPreprocess(f: *protocol.Fields, s: *Spec) void {
    var outer = f.nested("preprocess", false) orelse return;
    if (outer.nested("image", false)) |image| {
        var inner = image;
        s.prep = prep.parse(&inner);
        outer.adopt(inner, "image");
    }
    f.adopt(outer, "preprocess");
}

/// The field a model of this role and these inputs needs and lacks.
fn missing(s: Spec) ?[]const u8 {
    if (s.role == .embedder and s.dim == 0) return "dim";
    if (s.role == .tagger and s.labels_file.len == 0) return "labels_file";
    if (s.image and s.image_file.len == 0) return "image_file";
    if (s.image and s.prep == null) return "preprocess.image";
    if (s.tokens and s.text_file.len == 0) return "text_file";
    return null;
}

/// How long the text half stays open without a `tokens` input.
pub const text_idle_ms = 5 * 60 * 1000;

pub const Model = struct {
    arena: std.heap.ArenaAllocator,
    spec: Spec,
    reply: *protocol.ReplyWriter,
    image: ?ort.Head = null,
    /// Opened on the first `tokens` input, by the inference thread only.
    text: ?ort.Head = null,
    text_used: u64 = 0,
    labels: []const labels_mod.Label = &.{},

    lock: os.Mutex = .{},
    ready: os.Condition = .{},
    queue: std.ArrayList(*infer.Item) = .empty,
    closing: bool = false,
    thread: ?std.Thread = null,
    /// Batches run so far; the tests read it.
    batches: std.atomic.Value(u32) = std.atomic.Value(u32).init(0),
    /// Decode threads holding the model between lookup and queue.
    refs: std.atomic.Value(u32) = std.atomic.Value(u32).init(0),

    /// Opens the model: its image session, checked and warmed up with one
    /// batch, its labels, and its inference thread.
    fn create(spec: Spec, reply: *protocol.ReplyWriter, why: *protocol.Failure) error{ Failed, OutOfMemory }!*Model {
        const m = try std.heap.c_allocator.create(Model);
        m.* = .{ .arena = std.heap.ArenaAllocator.init(std.heap.c_allocator), .spec = undefined, .reply = reply };
        errdefer m.destroy();
        m.spec = try spec.dupe(m.arena.allocator());
        if (m.spec.role == .tagger) m.labels = try m.readLabels(why);
        if (m.spec.image) {
            m.image = try m.open(m.spec.image_file, m.spec.image_output, why);
            try infer.checkImageInput(&m.image.?, m.spec.prep.?, why);
            if (m.spec.role == .detector) try m.image.?.wantOutputs(m.arena.allocator(), m.spec.outputs, why);
            try infer.warmUp(m, why);
        }
        m.thread = std.Thread.spawn(.{}, infer.loop, .{m}) catch return why.fail(.internal, "no thread for the model", .{});
        return m;
    }

    fn destroy(self: *Model) void {
        if (self.image) |*h| h.close();
        if (self.text) |*h| h.close();
        self.queue.deinit(std.heap.c_allocator);
        self.arena.deinit();
        std.heap.c_allocator.destroy(self);
    }

    /// The full path of one of the model's files; `file` may use `/`.
    pub fn path(self: *Model, file: []const u8) error{OutOfMemory}![]u8 {
        return std.mem.concat(self.arena.allocator(), u8, &.{ std.mem.trimEnd(u8, self.spec.dir, "\\/"), "\\", file });
    }

    /// Opens one of the model's ONNX files with the session options of its
    /// device.
    pub fn open(self: *Model, file: []const u8, output: []const u8, why: *protocol.Failure) error{ Failed, OutOfMemory }!ort.Head {
        const full = try self.path(file);
        return ort.Head.open(self.arena.allocator(), full, file, output, .{ .cuda = self.spec.cuda, .mem_limit = self.spec.mem_limit }, why);
    }

    fn readLabels(self: *Model, why: *protocol.Failure) error{ Failed, OutOfMemory }![]const labels_mod.Label {
        const a = self.arena.allocator();
        const full = try self.path(self.spec.labels_file);
        const text = os.readFile(a, full, 64 * 1024 * 1024) catch |err| return switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.NotFound => why.fail(.not_found, "{s}: not found", .{full}),
            else => why.fail(.internal, "{s}: could not be read", .{full}),
        };
        const csv = std.ascii.endsWithIgnoreCase(self.spec.labels_file, ".csv");
        return labels_mod.parse(a, text, csv) catch |err| switch (err) {
            error.OutOfMemory => error.OutOfMemory,
            error.BadLabels => why.fail(.unsupported, "{s}: no names, or no name column", .{self.spec.labels_file}),
        };
    }

    /// Hands a request to the inference thread. False once unloading.
    pub fn push(self: *Model, item: *infer.Item) error{OutOfMemory}!bool {
        self.lock.lock();
        defer self.lock.unlock();
        if (self.closing) return false;
        try self.queue.append(std.heap.c_allocator, item);
        self.ready.signal();
        return true;
    }

    /// Lets the queue run out, then ends the thread.
    fn stop(self: *Model) void {
        self.lock.lock();
        self.closing = true;
        self.ready.broadcast();
        self.lock.unlock();
        if (self.thread) |th| th.join();
        self.thread = null;
    }
};

const Registry = struct {
    lock: os.Mutex = .{},
    models: std.ArrayList(*Model) = .empty,

    fn find(self: *Registry, id: []const u8) ?usize {
        for (self.models.items, 0..) |m, i| {
            if (std.mem.eql(u8, m.spec.id, id)) return i;
        }
        return null;
    }
};

var registry: Registry = .{};

/// The model `id`, held until `release`, or null when it is not loaded.
pub fn acquire(id: []const u8) ?*Model {
    registry.lock.lock();
    defer registry.lock.unlock();
    const i = registry.find(id) orelse return null;
    const m = registry.models.items[i];
    _ = m.refs.fetchAdd(1, .acquire);
    return m;
}

pub fn release(m: *Model) void {
    _ = m.refs.fetchSub(1, .release);
}

/// The pre-processing of every loaded image model, so one decode serves
/// them all.
pub fn imagePreps(alloc: std.mem.Allocator) error{OutOfMemory}![]shims.Prep {
    registry.lock.lock();
    defer registry.lock.unlock();
    var out: std.ArrayList(shims.Prep) = .empty;
    for (registry.models.items) |m| {
        if (m.spec.prep) |p| try out.append(alloc, p.pixels);
    }
    return out.items;
}

/// The `load_model` method.
pub fn handleLoad(reply: *protocol.ReplyWriter, req: *protocol.Request) error{OutOfMemory}!void {
    var why: protocol.Failure = .{};
    if (try reply.attempt(req.id, &why, load(reply, req, &why))) reply.ok(req.id, protocol.empty_result);
}

fn load(reply: *protocol.ReplyWriter, req: *protocol.Request, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    const spec = try parseSpec(req, why);
    try ort.needLoaded(why);
    if (spec.cuda and !ort.hasCuda()) return why.fail(.unsupported, "the CUDA provider is not available", .{});
    if (loadedAs(spec.id)) |canon| {
        if (std.mem.eql(u8, canon, spec.canon)) return;
        return why.fail(.bad_request, "model \"{s}\" is loaded with other params; unload it first", .{spec.id});
    }
    const m = try Model.create(spec, reply, why);
    registry.lock.lock();
    defer registry.lock.unlock();
    registry.models.append(std.heap.c_allocator, m) catch {
        m.stop();
        m.destroy();
        return error.OutOfMemory;
    };
    protocol.log(.info, "model {s} loaded on the {s}", .{ spec.id, if (spec.cuda) "GPU" else "CPU" });
}

/// The params a loaded model was loaded with, or null.
fn loadedAs(id: []const u8) ?[]const u8 {
    registry.lock.lock();
    defer registry.lock.unlock();
    const i = registry.find(id) orelse return null;
    return registry.models.items[i].spec.canon;
}

/// The `unload_model` method: the queue is finished first.
pub fn handleUnload(reply: *protocol.ReplyWriter, req: *protocol.Request) void {
    var why: protocol.Failure = .{};
    const id = unloadParams(req, &why) catch return reply.fail(req.id, why.code, why.message());
    unload(id);
    reply.ok(req.id, protocol.empty_result);
}

/// The params of `unload_model`: the model's ID.
pub fn unloadParams(req: *protocol.Request, why: *protocol.Failure) error{Failed}![]const u8 {
    var f = protocol.Fields.init(req);
    const id = f.str("model");
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return id;
}

/// Unloads `id`, if it is loaded, once its queue has run out.
pub fn unload(id: []const u8) void {
    registry.lock.lock();
    const at = registry.find(id);
    const m = if (at) |i| registry.models.orderedRemove(i) else null;
    registry.lock.unlock();
    const model = m orelse return;
    model.stop();
    // A decode thread that found the model before it left the table is
    // turned away at its queue; wait until none holds it.
    while (model.refs.load(.acquire) > 0) os.sleepMs(1);
    model.destroy();
    protocol.log(.info, "model {s} unloaded", .{id});
}

const t = std.testing;

fn testSpec(line: []const u8) !struct { protocol.Failure, ?Spec } {
    const req = (try protocol.parseLine(t.allocator, line)).request;
    defer req.destroy();
    var why: protocol.Failure = .{};
    const s = parseSpec(req, &why) catch |err| switch (err) {
        error.Failed => return .{ why, null },
        error.OutOfMemory => return err,
    };
    return .{ why, s };
}

test "load_model params: what is required by role and input, and what is unknown" {
    const head = "{\"id\":1,\"method\":\"load_model\",\"params\":{\"model\":\"m\",\"dir\":\"C:\\\\m\",";
    const pre = "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"pad\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}";
    const cases = [_]struct { []const u8, ?protocol.ErrorCode, []const u8 }{
        .{ "\"family\":\"siglip\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\"," ++ pre ++ "}}", .bad_request, "dim is required" },
        .{ "\"family\":\"danbooru-tagger\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\"," ++ pre ++ "}}", .bad_request, "labels_file is required" },
        .{ "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"a.onnx\"}}", .bad_request, "preprocess.image is required" },
        .{ "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"tokens\"]}}", .bad_request, "text_file is required" },
        .{ "\"family\":\"dinov3\",\"inputs\":[\"image\"]}}", .unsupported, "unknown model family \"dinov3\"" },
        .{ "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"audio\"]}}", .unsupported, "input kind \"audio\" is not supported" },
        .{ "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"a.onnx\",\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"tile\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}}}", .bad_request, "preprocess.image.resize has an unknown value" },
        .{ "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"a.onnx\",\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"pad\",\"mean\":[0.5,0.5],\"std\":[0.5,0.5,0.5]}}}}", .bad_request, "preprocess.image.mean must be a list of three numbers" },
        .{ "\"family\":\"yunet\",\"inputs\":[\"tokens\"],\"text_file\":\"a.onnx\"}}", .unsupported, "a detector reads images only" },
        .{ "\"family\":\"yunet\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\",\"outputs\":[]," ++ pre ++ "}}", .bad_request, "outputs must be a list of strings" },
        .{ "\"family\":\"arcface\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\"," ++ pre ++ "}}", .bad_request, "dim is required" },
        .{ "\"family\":\"wd-tagger\",\"labels_file\":\"t.csv\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\",\"activation\":\"sigmoid\"," ++ pre ++ "}}", null, "" },
    };
    for (cases) |c| {
        const line = try std.mem.concat(t.allocator, u8, &.{ head, c[0] });
        defer t.allocator.free(line);
        const why, const spec = try testSpec(line);
        if (c[1]) |code| {
            try t.expectEqual(code, why.code);
            try t.expectEqualStrings(c[2], why.message());
        } else {
            try t.expect(spec.?.sigmoid and spec.?.role == .tagger and spec.?.prep.?.pixels.fit == shims.fit_pad);
        }
    }
}

test "a detector's params: the outputs it returns, in the order named" {
    const line = "{\"id\":1,\"method\":\"load_model\",\"params\":{\"model\":\"d\",\"dir\":\"C:\\\\m\",\"family\":\"yunet\",\"inputs\":[\"image\"],\"image_file\":\"a.onnx\",\"outputs\":[\"loc\",\"conf\"]," ++
        "\"preprocess\":{\"image\":{\"size\":640,\"resize\":\"pad\",\"scale\":1,\"mean\":[0,0,0],\"std\":[1,1,1],\"bgr\":true}}}}";
    const req = (try protocol.parseLine(t.allocator, line)).request;
    defer req.destroy();
    var why: protocol.Failure = .{};
    const s = try parseSpec(req, &why);
    try t.expectEqual(Role.detector, s.role);
    try t.expectEqual(@as(usize, 2), s.outputs.len);
    try t.expectEqualStrings("conf", s.outputs[1]);
    try t.expect(s.prep.?.bgr and s.prep.?.scale == 1);
}
