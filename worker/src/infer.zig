//! `embed`, `tag` and `detect`: a decode thread reads the request and makes
//! its input (the image's tensor, or the token IDs), then hands it to the
//! model's inference thread, which runs batches and answers each request.
//!
//! A batch is run when `max_batch` like inputs wait, or the oldest has
//! waited `batch_wait_ms`. A request that fails before the queue is answered
//! alone; a batch that fails in ONNX Runtime fails each of its requests
//! with the same code; a sticky CUDA error ends the worker with code 3.
//!
//! A detector's outputs go back as they are, each with its shape: what they
//! mean is the app's to read. Its pictures run one at a time, so no output
//! has to be split by a batch dimension it may not have.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const ort = @import("ort.zig");
const image = @import("image.zig");
const prep = @import("prep.zig");
const cache_mod = @import("cache.zig");
const models = @import("models.zig");
const shims = @import("shims.zig");
const labels_mod = @import("labels.zig");

const Model = models.Model;
const alloc_c = std.heap.c_allocator;

/// What a model's queue holds: an image's tensor (from an `image` or a
/// `warp` input), or token IDs.
pub const Kind = enum { image, tokens };

/// The kinds of `input` on the wire.
pub const InputKind = enum { image, tokens, warp };

/// A namespace's floor of `tag`.
const Floor = struct { ns: []const u8, min: f32 };

/// One request on its way through a model's queue. It lives in the
/// request's arena and goes with it.
pub const Item = struct {
    req: *protocol.Request,
    kind: Kind,
    /// An image's tensor, in the model's element type and layout.
    data: []u8 = &.{},
    ids: []const i64 = &.{},
    f16: bool = false,
    threshold: f32 = 0,
    floors: []const Floor = &.{},
    /// The picture's size after its orientation tag, for `detect`.
    of: cache_mod.Size = .{},
    at: u64 = 0,

    /// Whether two items can be in one batch: the same kind, and for
    /// tokens the same length.
    fn like(self: *const Item, other: *const Item) bool {
        return self.kind == other.kind and self.ids.len == other.ids.len;
    }

    fn floor(self: *const Item, ns: []const u8) f32 {
        for (self.floors) |f| {
            if (std.mem.eql(u8, f.ns, ns)) return f.min;
        }
        return self.threshold;
    }
};

/// The params of `embed`, `tag` and `detect`.
const Params = struct {
    model: []const u8,
    kind: []const u8,
    path: []const u8 = "",
    matrix: prep.Matrix = .{ 1, 0, 0, 1, 0, 0 },
    ids: []const i64 = &.{},
    f16: bool = false,
    threshold: f32 = 0,
    floors: []const Floor = &.{},
};

/// Reads the params of `embed`, `tag` or `detect`; a problem is
/// `bad_request`.
pub fn readParams(req: *protocol.Request, why: *protocol.Failure) error{ Failed, OutOfMemory }!Params {
    var f = protocol.Fields.init(req);
    var p = Params{ .model = f.str("model"), .kind = "" };
    if (f.nested("input", true)) |input| {
        var in = input;
        try readInput(&in, &p, req.allocator());
        f.adopt(in, "input");
    }
    if (req.method == .tag) {
        p.threshold = @floatCast(f.number("threshold", 0, 1));
        p.floors = try readFloors(&f, req.allocator());
    } else {
        p.f16 = std.mem.eql(u8, f.oneOf("encoding", &.{ "f32", "f16" }, "f32"), "f16");
    }
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    if (singular(p.matrix)) return why.fail(.bad_request, "input.matrix must not be singular", .{});
    return p;
}

/// Whether an affine map (a, b, c, d, tx, ty) has no inverse to read the
/// picture through.
fn singular(m: prep.Matrix) bool {
    return !(@abs(m[0] * m[3] - m[1] * m[2]) > 1e-9);
}

/// The input's kind and that kind's fields. A kind the worker does not know
/// is answered `unsupported` later, not refused here.
fn readInput(in: *protocol.Fields, p: *Params, alloc: std.mem.Allocator) error{OutOfMemory}!void {
    p.kind = in.str("kind");
    if (std.mem.eql(u8, p.kind, "image")) {
        p.path = in.str("path");
    } else if (std.mem.eql(u8, p.kind, "warp")) {
        p.path = in.str("path");
        in.numbers("matrix", &p.matrix);
    } else if (std.mem.eql(u8, p.kind, "tokens")) {
        in.intList("ids", 1, 4096);
        if (in.problem != null) return;
        const items = in.obj.get("ids").?.array.items;
        const ids = try alloc.alloc(i64, items.len);
        for (items, ids) |v, *id| id.* = v.integer;
        p.ids = ids;
    }
}

fn readFloors(f: *protocol.Fields, alloc: std.mem.Allocator) error{OutOfMemory}![]const Floor {
    var nested = f.nested("thresholds", false) orelse return &.{};
    var out: std.ArrayList(Floor) = .empty;
    var it = nested.obj.iterator();
    while (it.next()) |e| {
        const min = nested.number(e.key_ptr.*, 0, 1);
        try out.append(alloc, .{ .ns = e.key_ptr.*, .min = @floatCast(min) });
    }
    f.adopt(nested, "thresholds");
    return out.items;
}

/// `embed`, `tag` and `detect` on a decode thread. True when the request went to a
/// model's queue, which then answers and frees it.
pub fn submit(reply: *protocol.ReplyWriter, req: *protocol.Request, max_mb: u32, images: bool) error{OutOfMemory}!bool {
    var why: protocol.Failure = .{};
    return reply.attempt(req.id, &why, queue(req, max_mb, images, &why));
}

fn queue(req: *protocol.Request, max_mb: u32, images: bool, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    const p = try readParams(req, why);
    try ort.needLoaded(why);
    const kind = std.meta.stringToEnum(InputKind, p.kind) orelse return why.fail(.unsupported, "input kind \"{s}\" is not supported", .{p.kind});
    const m = models.acquire(p.model) orelse return why.fail(.model_not_ready, "model \"{s}\" is not loaded", .{p.model});
    defer models.release(m);
    try checkFits(m, req.method, kind, why);
    const item = try req.allocator().create(Item);
    item.* = .{ .req = req, .kind = if (kind == .tokens) .tokens else .image, .ids = p.ids, .f16 = p.f16, .threshold = p.threshold, .floors = p.floors };
    if (kind != .tokens) {
        try image.needStarted(images, why);
        try imageTensor(m, item, p, kind == .warp, @as(u64, max_mb) * 1024 * 1024, why);
    }
    item.at = os.nowMs();
    if (!try m.push(item)) return why.fail(.model_not_ready, "model \"{s}\" is being unloaded", .{p.model});
}

/// Whether the model answers this method for this kind of input.
fn checkFits(m: *Model, method: protocol.Method, kind: InputKind, why: *protocol.Failure) error{Failed}!void {
    const id = m.spec.id;
    const role = m.spec.role;
    if (role.method() != method) return why.fail(.unsupported, "model \"{s}\" is {s}; use {s}", .{ id, role.said(), @tagName(role.method()) });
    if (method == .detect and kind != .image) return why.fail(.unsupported, "detect reads an image input, not {s}", .{@tagName(kind)});
    if (kind != .tokens and !m.spec.image) return why.fail(.unsupported, "model \"{s}\" does not read images", .{id});
    if (kind == .tokens and !m.spec.tokens) return why.fail(.unsupported, "model \"{s}\" does not read tokens", .{id});
}

/// The item's input tensor from the picture's pixels for this model: fitted
/// as its pre-processing says (decoded with those of the other loaded image
/// models, or from the cache), or moved by the input's matrix.
fn imageTensor(m: *Model, item: *Item, p: Params, warp: bool, max_bytes: u64, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    const alloc = item.req.allocator();
    const spec = m.spec.prep.?;
    const px: prep.Pixels = if (warp)
        .{ .px = try prep.warped(alloc, p.path, spec.pixels, p.matrix, max_bytes, why) }
    else
        try prep.pixels(alloc, p.path, spec.pixels, try models.imagePreps(alloc), max_bytes, why);
    const elem = imageElem(&m.image.?);
    item.data = try alloc.alloc(u8, spec.tensorBytes(elem));
    item.of = px.of;
    spec.write(px.px, elem, item.data);
}

fn imageElem(head: *const ort.Head) prep.Elem {
    return if (head.elem() == .float16) .float16 else .float;
}

/// Refuses an image input the worker cannot write: another element type,
/// another rank, or a fixed size other than the pre-processing's.
pub fn checkImageInput(head: *const ort.Head, p: prep.Image, why: *protocol.Failure) error{Failed}!void {
    const e = head.elem();
    if (e != .float and e != .float16)
        return why.fail(.unsupported, "{s}: input {s} is {s}; only float and float16 are read", .{ head.file, head.inputName(), e.name(head.input.elem) });
    const dims = head.inputDims();
    const size: i64 = @intCast(p.size());
    const want = if (p.nhwc) [3]i64{ size, size, 3 } else [3]i64{ 3, size, size };
    if (dims.len != 3) return why.fail(.unsupported, "{s}: input {s} has {d} dimensions; an image has 4", .{ head.file, head.inputName(), dims.len + 1 });
    for (dims, want) |d, w| {
        if (d != -1 and d != w) return why.fail(.unsupported, "{s}: input {s} has a fixed size other than {d} by {d} by 3", .{ head.file, head.inputName(), size, size });
    }
}

/// Refuses a token input that is not a batch of integer lists.
fn checkTokensInput(head: *const ort.Head, why: *protocol.Failure) error{Failed}!void {
    const e = head.elem();
    if (e != .int64 and e != .int32)
        return why.fail(.unsupported, "{s}: input {s} is {s}; only int64 and int32 are read", .{ head.file, head.inputName(), e.name(head.input.elem) });
    if (head.inputDims().len != 1) return why.fail(.unsupported, "{s}: input {s} is not a batch of token lists", .{ head.file, head.inputName() });
}

/// The shape of a batch of `n` images.
fn imageDims(p: prep.Image, n: usize) [4]i64 {
    const s: i64 = @intCast(p.size());
    const b: i64 = @intCast(n);
    return if (p.nhwc) .{ b, s, s, 3 } else .{ b, 3, s, s };
}

/// One batch of one zero image before `load_model` answers: cuDNN loads at
/// the first run, so a broken pack fails here, not on the first file. The
/// output's size is checked against `dim` or the labels.
pub fn warmUp(m: *Model, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    const head = &m.image.?;
    const p = m.spec.prep.?;
    const data = try alloc_c.alloc(u8, p.tensorBytes(imageElem(head)));
    defer alloc_c.free(data);
    @memset(data, 0);
    const dims = imageDims(p, 1);
    if (m.spec.role == .detector) {
        const outs = head.runAll(data, &dims, why) catch |err| return warmFailed(err, why);
        return outs.free();
    }
    const out = head.run(data, &dims, why) catch |err| return warmFailed(err, why);
    defer out.free();
    try checkWidth(m, head, out.width, why);
}

fn warmFailed(err: ort.RunError, why: *const protocol.Failure) error{ Failed, OutOfMemory } {
    return switch (err) {
        error.Sticky => stickyExit(why),
        error.Failed => error.Failed,
        error.OutOfMemory => error.OutOfMemory,
    };
}

/// Whether a run's rows are as long as the model's role needs.
fn checkWidth(m: *Model, head: *const ort.Head, width: usize, why: *protocol.Failure) error{Failed}!void {
    const out = std.mem.sliceTo(&head.output, 0);
    switch (m.spec.role) {
        .embedder => if (width != m.spec.dim)
            return why.fail(.unsupported, "{s}: output {s} gives {d} numbers; dim is {d}", .{ head.file, out, width, m.spec.dim }),
        .tagger => if (width != m.labels.len)
            return why.fail(.unsupported, "{s}: output {s} gives {d} scores; {s} has {d} names", .{ head.file, out, width, m.spec.labels_file, m.labels.len }),
        .detector => {},
    }
}

fn stickyExit(why: *const protocol.Failure) noreturn {
    protocol.log(.err, "a CUDA error the context cannot survive: {s}; exiting with code 3", .{why.message()});
    std.process.exit(3);
}

/// The inference thread of one model: batches until the model is unloaded
/// and its queue has run out.
pub fn loop(m: *Model) void {
    var batch: std.ArrayList(*Item) = .empty;
    defer batch.deinit(alloc_c);
    batch.ensureTotalCapacity(alloc_c, m.spec.max_batch) catch return failQueue(m);
    while (next(m, &batch)) {
        run(m, batch.items);
        batch.clearRetainingCapacity();
    }
}

/// With no memory for a batch, every waiting request fails until unload.
fn failQueue(m: *Model) void {
    var batch: [1]*Item = undefined;
    m.lock.lock();
    defer m.lock.unlock();
    while (true) {
        while (m.queue.items.len > 0) {
            batch[0] = m.queue.orderedRemove(0);
            failAll(m, &batch, .out_of_memory, "out of memory");
        }
        if (m.closing) return;
        m.ready.wait(&m.lock);
    }
}

/// Waits for the next batch and moves it into `batch`. False once the
/// model is unloading and nothing waits.
fn next(m: *Model, batch: *std.ArrayList(*Item)) bool {
    m.lock.lock();
    defer m.lock.unlock();
    while (true) {
        if (m.queue.items.len == 0) {
            if (m.closing) return false;
            idle(m);
            continue;
        }
        const first = m.queue.items[0];
        const waited = os.nowMs() -| first.at;
        if (m.closing or waited >= m.spec.wait_ms or countLike(m, first) >= m.spec.max_batch) {
            take(m, first, batch);
            return true;
        }
        m.ready.timedWait(&m.lock, @intCast(m.spec.wait_ms - waited));
    }
}

/// With nothing to do: closes the text half once it has rested long
/// enough, else waits for work.
fn idle(m: *Model) void {
    if (m.text == null) return m.ready.wait(&m.lock);
    const rested = os.nowMs() -| m.text_used;
    if (rested < models.text_idle_ms) return m.ready.timedWait(&m.lock, @intCast(models.text_idle_ms - rested));
    m.text.?.close();
    m.text = null;
    protocol.log(.info, "model {s}: text half closed after {d} minutes unused", .{ m.spec.id, models.text_idle_ms / 60000 });
}

fn countLike(m: *Model, first: *const Item) usize {
    var n: usize = 0;
    for (m.queue.items) |it| {
        if (it.like(first)) n += 1;
    }
    return n;
}

/// Moves up to `max_batch` items like `first` out of the queue, in order.
fn take(m: *Model, first: *const Item, batch: *std.ArrayList(*Item)) void {
    var i: usize = 0;
    while (i < m.queue.items.len and batch.items.len < m.spec.max_batch) {
        if (m.queue.items[i].like(first)) {
            batch.appendAssumeCapacity(m.queue.orderedRemove(i));
        } else i += 1;
    }
}

/// The session for a kind of input; the text half is opened on first use.
fn headFor(m: *Model, kind: Kind, why: *protocol.Failure) error{ Failed, OutOfMemory }!*ort.Head {
    if (kind == .image) return &m.image.?;
    m.text_used = os.nowMs();
    if (m.text == null) {
        var head = try m.open(m.spec.text_file, m.spec.text_output, why);
        checkTokensInput(&head, why) catch |err| {
            head.close();
            return err;
        };
        m.text = head;
        protocol.log(.info, "model {s}: text half opened", .{m.spec.id});
    }
    return &m.text.?;
}

/// Runs one batch, in pieces of one for a model whose batch is fixed at 1
/// and for a detector.
fn run(m: *Model, items: []*Item) void {
    var why: protocol.Failure = .{};
    const head = headFor(m, items[0].kind, &why) catch |err| return switch (err) {
        error.Failed => failAll(m, items, why.code, why.message()),
        error.OutOfMemory => failAll(m, items, .out_of_memory, "out of memory"),
    };
    const step: usize = if (head.one() or m.spec.role == .detector) 1 else items.len;
    var at: usize = 0;
    while (at < items.len) : (at += step) runPiece(m, head, items[at..@min(at + step, items.len)]);
}

fn runPiece(m: *Model, head: *ort.Head, items: []*Item) void {
    var why: protocol.Failure = .{};
    _ = m.batches.fetchAdd(1, .monotonic);
    const input = buildInput(m, head, items) catch return failAll(m, items, .out_of_memory, "out of memory");
    defer alloc_c.free(input.data);
    const dims = input.dims[0..input.rank];
    if (m.spec.role == .detector) return detectPiece(m, head, items[0], input.data, dims);
    const out = head.run(input.data, dims, &why) catch |err| return runFailed(m, items, err, &why);
    defer out.free();
    if (out.n != items.len) return failAll(m, items, .internal, "onnxruntime: unexpected output shape");
    for (items, 0..) |it, i| answer(m, head, it, out.row(i));
}

/// Fails every request of a piece whose run failed; a sticky error then
/// ends the worker.
fn runFailed(m: *Model, items: []*Item, err: ort.RunError, why: *const protocol.Failure) void {
    switch (err) {
        error.Sticky => {
            failAll(m, items, .internal, why.message());
            stickyExit(why);
        },
        error.Failed => failAll(m, items, why.code, why.message()),
        error.OutOfMemory => failAll(m, items, .out_of_memory, "out of memory"),
    }
}

/// Runs one picture through a detector and answers with every output.
fn detectPiece(m: *Model, head: *ort.Head, it: *Item, data: []const u8, dims: []const i64) void {
    var why: protocol.Failure = .{};
    var one = [1]*Item{it};
    const outs = head.runAll(data, dims, &why) catch |err| return runFailed(m, &one, err, &why);
    defer outs.free();
    defer it.req.destroy();
    var b = protocol.Buf.init(it.req.allocator());
    writeOutputs(m, it, &outs, &b) catch return m.reply.fail(it.req.id, .out_of_memory, "out of memory");
    m.reply.ok(it.req.id, b.slice());
}

/// One output of a detector: its name, its shape and its numbers.
pub const Output = struct {
    name: []const u8,
    dims: []const i64,
    values: []const f32,
};

/// The result of `detect`: the picture's size after its orientation tag
/// and every output, its numbers as float16 when `f16`.
pub const Detected = struct {
    model: []const u8,
    width: u32,
    height: u32,
    outputs: []const Output,
    f16: bool,
};

/// Answers `detect` with the outputs of one run.
fn writeOutputs(m: *Model, it: *Item, outs: *const ort.Outputs, b: *protocol.Buf) error{OutOfMemory}!void {
    var list: [shims.ort.max_outputs]Output = undefined;
    for (0..outs.count()) |i| list[i] = .{ .name = outs.name(i), .dims = outs.dims(i), .values = outs.values(i) };
    const d: Detected = .{ .model = m.spec.id, .width = it.of.width, .height = it.of.height, .outputs = list[0..outs.count()], .f16 = it.f16 };
    try writeDetect(b, it.req.allocator(), d);
}

/// `{"model":...,"width":...,"height":...,"outputs":[{"name","shape","data"}]}`:
/// each output's numbers in base64, float32 or float16, little endian.
/// `alloc` holds the bytes until the line is sent.
pub fn writeDetect(b: *protocol.Buf, alloc: std.mem.Allocator, d: Detected) error{OutOfMemory}!void {
    const elem: prep.Elem = if (d.f16) .float16 else .float;
    try b.byte('{');
    try b.fields(.{ .model = d.model, .width = d.width, .height = d.height });
    try b.key("outputs");
    try b.byte('[');
    for (d.outputs, 0..) |o, i| {
        if (i > 0) try b.byte(',');
        const bytes = try alloc.alloc(u8, o.values.len * elem.bytes());
        for (o.values, 0..) |v, at| prep.store(bytes, at, elem, v);
        try b.byte('{');
        try b.fields(.{ .name = o.name });
        try b.key("shape");
        try writeShape(b, o.dims);
        try b.fields(.{ .data = protocol.Base64{ .bytes = bytes } });
        try b.byte('}');
    }
    try b.raw("]}");
}

fn writeShape(b: *protocol.Buf, dims: []const i64) error{OutOfMemory}!void {
    try b.byte('[');
    for (dims, 0..) |d, i| {
        if (i > 0) try b.byte(',');
        try b.int(d);
    }
    try b.byte(']');
}

const Input = struct { data: []u8, dims: [4]i64, rank: usize };

/// The batch as one tensor: the images' tensors one after another, or the
/// token lists in the session's integer type.
fn buildInput(m: *Model, head: *const ort.Head, items: []*Item) error{OutOfMemory}!Input {
    if (items[0].kind == .image) {
        const one = items[0].data.len;
        const data = try alloc_c.alloc(u8, one * items.len);
        for (items, 0..) |it, i| @memcpy(data[i * one ..][0..one], it.data);
        return .{ .data = data, .dims = imageDims(m.spec.prep.?, items.len), .rank = 4 };
    }
    const len = items[0].ids.len;
    const wide = head.elem() == .int64;
    const size: usize = if (wide) 8 else 4;
    const data = try alloc_c.alloc(u8, len * items.len * size);
    for (items, 0..) |it, i| {
        for (it.ids, 0..) |id, j| {
            const at = (i * len + j) * size;
            if (wide) std.mem.writeInt(i64, data[at..][0..8], id, .little) else std.mem.writeInt(i32, data[at..][0..4], @intCast(@min(id, std.math.maxInt(i32))), .little);
        }
    }
    return .{ .data = data, .dims = .{ @intCast(items.len), @intCast(len), 0, 0 }, .rank = 2 };
}

fn failAll(m: *Model, items: []*Item, code: protocol.ErrorCode, message: []const u8) void {
    for (items) |it| {
        m.reply.fail(it.req.id, code, message);
        it.req.destroy();
    }
}

/// Answers one request from its row of the output, then frees it.
fn answer(m: *Model, head: *const ort.Head, it: *Item, row: []const f32) void {
    defer it.req.destroy();
    var why: protocol.Failure = .{};
    var b = protocol.Buf.init(it.req.allocator());
    const written = switch (m.spec.role) {
        .embedder => writeVector(m, head, it, row, &b, &why),
        .tagger => writeTags(m, it, row, &b, &why),
        .detector => unreachable, // answered by detectPiece
    };
    written catch |err| return switch (err) {
        error.Failed => m.reply.fail(it.req.id, why.code, why.message()),
        error.OutOfMemory => m.reply.fail(it.req.id, .out_of_memory, "out of memory"),
    };
    m.reply.ok(it.req.id, b.slice());
}

/// `{"model":...,"vector":[...]}` or `"vector_f16"`, L2-normalised.
fn writeVector(m: *Model, head: *const ort.Head, it: *Item, row: []const f32, b: *protocol.Buf, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    checkWidth(m, head, row.len, why) catch return why.fail(.internal, "onnxruntime: unexpected output shape", .{});
    var sum: f64 = 0;
    for (row) |v| sum += @as(f64, v) * v;
    const norm = @sqrt(sum);
    if (!(norm > 0) or !std.math.isFinite(norm)) return why.fail(.internal, "the model gave a vector of no length", .{});
    const scale: f32 = @floatCast(1 / norm);
    try writeEmbed(b, it.req.allocator(), .{ .model = m.spec.id, .row = row, .scale = scale, .f16 = it.f16 });
}

/// The result of `embed`: each number of `row` times `scale`, as a JSON
/// array or, when `f16`, as half precision in base64.
pub const Embedded = struct {
    model: []const u8,
    row: []const f32,
    scale: f32 = 1,
    f16: bool,
};

/// `alloc` holds the half-precision bytes until the line is sent.
pub fn writeEmbed(b: *protocol.Buf, alloc: std.mem.Allocator, e: Embedded) error{OutOfMemory}!void {
    try b.byte('{');
    try b.fields(.{ .model = e.model });
    if (e.f16) {
        const bytes = try alloc.alloc(u8, e.row.len * 2);
        for (e.row, 0..) |v, i| prep.store(bytes, i, .float16, v * e.scale);
        try b.fields(.{ .vector_f16 = protocol.Base64{ .bytes = bytes } });
    } else {
        try b.key("vector");
        try b.byte('[');
        for (e.row, 0..) |v, i| {
            if (i > 0) try b.byte(',');
            try b.float(v * e.scale);
        }
        try b.byte(']');
    }
    try b.byte('}');
}

/// A label that passed its floor: its place in the labels and its score.
pub const Pick = struct { label: usize, score: f32 };

fn higher(_: void, a: Pick, c: Pick) bool {
    return a.score > c.score or (a.score == c.score and a.label < c.label);
}

fn sigmoid(x: f32) f32 {
    return 1 / (1 + @exp(-x));
}

/// `{"model":...,"tags":[...]}`: each label at or above its namespace's
/// floor, highest first, the score in thousandths.
fn writeTags(m: *Model, it: *Item, row: []const f32, b: *protocol.Buf, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    if (row.len != m.labels.len) return why.fail(.internal, "onnxruntime: unexpected output shape", .{});
    const alloc = it.req.allocator();
    var picks: std.ArrayList(Pick) = .empty;
    for (row, m.labels, 0..) |x, label, i| {
        const s = if (m.spec.sigmoid) sigmoid(x) else x;
        if (s >= it.floor(label.ns)) try picks.append(alloc, .{ .label = i, .score = std.math.clamp(s, 0, 1) });
    }
    std.mem.sort(Pick, picks.items, {}, higher);
    try writeTagList(b, m.spec.id, m.labels, picks.items);
}

/// The result of `tag`: `picks` in the order given, each with its label's
/// name and namespace.
pub fn writeTagList(b: *protocol.Buf, model: []const u8, labels: []const labels_mod.Label, picks: []const Pick) error{OutOfMemory}!void {
    try b.byte('{');
    try b.fields(.{ .model = model });
    try b.key("tags");
    try b.byte('[');
    for (picks, 0..) |p, i| {
        if (i > 0) try b.byte(',');
        const label = labels[p.label];
        try b.byte('{');
        try b.fields(.{ .text = label.name, .ns = label.ns });
        try b.key("score");
        try writeScore(b, p.score);
        try b.byte('}');
    }
    try b.raw("]}");
}

/// A score from 0 to 1 in thousandths: `0.992`, `1`.
fn writeScore(b: *protocol.Buf, score: f32) error{OutOfMemory}!void {
    const v: u32 = @intFromFloat(@round(score * 1000));
    if (v >= 1000) return b.raw("1");
    var tmp: [8]u8 = undefined;
    try b.raw(std.fmt.bufPrint(&tmp, "0.{d:0>3}", .{v}) catch unreachable);
}

const t = std.testing;

test "embed, tag and detect params" {
    const cases = [_]struct { []const u8, ?[]const u8 }{
        .{ "{\"id\":1,\"method\":\"tag\",\"params\":{\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"model\":\"m\",\"threshold\":1.5}}", "threshold is out of range" },
        .{ "{\"id\":2,\"method\":\"tag\",\"params\":{\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"model\":\"m\",\"threshold\":0.35}}", null },
        .{ "{\"id\":3,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"image\"}}}", "input.path is required" },
        .{ "{\"id\":4,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[262,-1]},\"model\":\"m\"}}", "input.ids must be a list of non-negative integers" },
        .{ "{\"id\":5,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[]},\"model\":\"m\"}}", "input.ids has the wrong length" },
        .{ "{\"id\":6,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[262,1]},\"model\":\"m\",\"encoding\":\"f16\"}}", null },
        .{ "{\"id\":9,\"method\":\"embed\",\"params\":{\"model\":\"m\"}}", "input is required" },
        .{ "{\"id\":10,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"audio\"},\"model\":\"m\"}}", null },
        .{ "{\"id\":11,\"method\":\"embed\",\"params\":{\"input\":{\"kind\":\"tokens\",\"ids\":[1]},\"model\":\"m\",\"encoding\":\"f8\"}}", "encoding has an unknown value" },
        .{ "{\"id\":13,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"warp\",\"path\":\"a\",\"matrix\":[0.5,0,0,0.5,-3,4.25]}}}", null },
        .{ "{\"id\":14,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"warp\",\"path\":\"a\"}}}", "input.matrix is required" },
        .{ "{\"id\":15,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"warp\",\"path\":\"a\",\"matrix\":[1,0,0,1,0]}}}", "input.matrix has the wrong number of numbers" },
        .{ "{\"id\":16,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"warp\",\"path\":\"a\",\"matrix\":[1,0,0,\"1\",0,0]}}}", "input.matrix must be a list of numbers" },
        .{ "{\"id\":17,\"method\":\"embed\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"warp\",\"path\":\"a\",\"matrix\":[1,2,2,4,0,0]}}}", "input.matrix must not be singular" },
        .{ "{\"id\":18,\"method\":\"detect\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"encoding\":\"f16\"}}", null },
        .{ "{\"id\":19,\"method\":\"detect\",\"params\":{\"model\":\"m\",\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"encoding\":\"f8\"}}", "encoding has an unknown value" },
        .{ "{\"id\":12,\"method\":\"tag\",\"params\":{\"input\":{\"kind\":\"image\",\"path\":\"a\"},\"model\":\"m\",\"threshold\":0.3,\"thresholds\":{\"character\":2}}}", "thresholds.character is out of range" },
    };
    for (cases) |c| {
        const req = (try protocol.parseLine(t.allocator, c[0])).request;
        defer req.destroy();
        var why: protocol.Failure = .{};
        const got = readParams(req, &why);
        if (c[1]) |want| {
            try t.expectError(error.Failed, got);
            try t.expectEqualStrings(want, why.message());
        } else _ = try got;
    }
}

test "a score is written in thousandths" {
    var b = protocol.Buf.init(t.allocator);
    defer b.deinit();
    for ([_]f32{ 0.99216, 0.05, 0.0004, 0.9996, 1 }) |s| {
        try writeScore(&b, s);
        try b.byte(' ');
    }
    try t.expectEqualStrings("0.992 0.050 0.000 1 1 ", b.slice());
}
