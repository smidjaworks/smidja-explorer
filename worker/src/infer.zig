//! `embed` and `tag`: a decode thread reads the request and makes its input
//! (the image's tensor, or the token IDs), then hands it to the model's
//! inference thread, which runs batches and answers each request.
//!
//! A batch is run when `max_batch` like inputs wait, or the oldest has
//! waited `batch_wait_ms`. A request that fails before the queue is answered
//! alone; a batch that fails in ONNX Runtime fails each of its requests
//! with the same code; a sticky CUDA error ends the worker with code 3.

const std = @import("std");
const os = @import("os.zig");
const protocol = @import("protocol.zig");
const ort = @import("ort.zig");
const prep = @import("prep.zig");
const models = @import("models.zig");

const Model = models.Model;
const alloc_c = std.heap.c_allocator;

pub const Kind = enum { image, tokens };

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

/// The params of `embed` and `tag`.
const Params = struct {
    model: []const u8,
    kind: []const u8,
    path: []const u8 = "",
    ids: []const i64 = &.{},
    f16: bool = false,
    threshold: f32 = 0,
    floors: []const Floor = &.{},
};

fn readParams(req: *protocol.Request, why: *protocol.Failure) error{ Failed, OutOfMemory }!Params {
    var f = protocol.Fields.init(req);
    var p = Params{ .model = f.str("model"), .kind = "" };
    if (f.nested("input", true)) |input| {
        var in = input;
        try readInput(&in, &p, req.allocator());
        f.adopt(in, "input");
    }
    if (req.method == .embed) {
        p.f16 = std.mem.eql(u8, f.oneOf("encoding", &.{ "f32", "f16" }, "f32"), "f16");
    } else {
        p.threshold = @floatCast(f.number("threshold", 0, 1));
        p.floors = try readFloors(&f, req.allocator());
    }
    if (f.problem) |msg| return why.fail(.bad_request, "{s}", .{msg});
    return p;
}

/// The input's kind and that kind's fields. A kind the worker does not know
/// is answered `unsupported` later, not refused here.
fn readInput(in: *protocol.Fields, p: *Params, alloc: std.mem.Allocator) error{OutOfMemory}!void {
    p.kind = in.str("kind");
    if (std.mem.eql(u8, p.kind, "image")) {
        p.path = in.str("path");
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

/// `embed` and `tag` on a decode thread. True when the request went to a
/// model's queue, which then answers and frees it.
pub fn submit(reply: *protocol.ReplyWriter, req: *protocol.Request, max_mb: u32, images: bool) error{OutOfMemory}!bool {
    var why: protocol.Failure = .{};
    queue(req, max_mb, images, &why) catch |err| switch (err) {
        error.Failed => {
            reply.fail(req.id, why.code, why.message());
            return false;
        },
        error.OutOfMemory => return error.OutOfMemory,
    };
    return true;
}

fn queue(req: *protocol.Request, max_mb: u32, images: bool, why: *protocol.Failure) error{ Failed, OutOfMemory }!void {
    const p = try readParams(req, why);
    if (!ort.loaded()) return why.fail(.runtime_missing, "load_runtime has not succeeded", .{});
    const kind = std.meta.stringToEnum(Kind, p.kind) orelse return why.fail(.unsupported, "input kind \"{s}\" is not supported", .{p.kind});
    const m = models.acquire(p.model) orelse return why.fail(.model_not_ready, "model \"{s}\" is not loaded", .{p.model});
    defer models.release(m);
    try checkFits(m, req.method, kind, why);
    const item = try req.allocator().create(Item);
    item.* = .{ .req = req, .kind = kind, .ids = p.ids, .f16 = p.f16, .threshold = p.threshold, .floors = p.floors };
    if (kind == .image) {
        if (!images) return why.fail(.internal, "the image library did not start", .{});
        item.data = try imageTensor(m, req.allocator(), p.path, @as(u64, max_mb) * 1024 * 1024, why);
    }
    item.at = os.nowMs();
    if (!try m.push(item)) return why.fail(.model_not_ready, "model \"{s}\" is being unloaded", .{p.model});
}

/// Whether the model answers this method for this kind of input.
fn checkFits(m: *Model, method: protocol.Method, kind: Kind, why: *protocol.Failure) error{Failed}!void {
    const id = m.spec.id;
    if (method == .embed and m.spec.role == .tagger) return why.fail(.unsupported, "model \"{s}\" is a tagger; use tag", .{id});
    if (method == .tag and m.spec.role == .embedder) return why.fail(.unsupported, "model \"{s}\" is an embedder; use embed", .{id});
    if (kind == .image and !m.spec.image) return why.fail(.unsupported, "model \"{s}\" does not read images", .{id});
    if (kind == .tokens and !m.spec.tokens) return why.fail(.unsupported, "model \"{s}\" does not read tokens", .{id});
}

/// The image's pixels for this model (decoded with those of the other
/// loaded image models, or from the cache), as its input tensor.
fn imageTensor(m: *Model, alloc: std.mem.Allocator, path: []const u8, max_bytes: u64, why: *protocol.Failure) error{ Failed, OutOfMemory }![]u8 {
    const p = m.spec.prep.?;
    const others = try models.imagePreps(alloc);
    const px = try prep.pixels(alloc, path, p.pixels, others, max_bytes, why);
    const elem = imageElem(&m.image.?);
    const data = try alloc.alloc(u8, p.tensorBytes(elem));
    p.write(px, elem, data);
    return data;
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
    const out = head.run(data, &dims, why) catch |err| switch (err) {
        error.Sticky => stickyExit(why),
        error.Failed => return error.Failed,
        error.OutOfMemory => return error.OutOfMemory,
    };
    defer out.free();
    try checkWidth(m, head, out.width, why);
}

/// Whether a run's rows are as long as the model's role needs.
fn checkWidth(m: *Model, head: *const ort.Head, width: usize, why: *protocol.Failure) error{Failed}!void {
    const out = std.mem.sliceTo(&head.output, 0);
    switch (m.spec.role) {
        .embedder => if (width != m.spec.dim)
            return why.fail(.unsupported, "{s}: output {s} gives {d} numbers; dim is {d}", .{ head.file, out, width, m.spec.dim }),
        .tagger => if (width != m.labels.len)
            return why.fail(.unsupported, "{s}: output {s} gives {d} scores; {s} has {d} names", .{ head.file, out, width, m.spec.labels_file, m.labels.len }),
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

/// Runs one batch, in pieces of one for a model whose batch is fixed at 1.
fn run(m: *Model, items: []*Item) void {
    var why: protocol.Failure = .{};
    const head = headFor(m, items[0].kind, &why) catch |err| return switch (err) {
        error.Failed => failAll(m, items, why.code, why.message()),
        error.OutOfMemory => failAll(m, items, .out_of_memory, "out of memory"),
    };
    const step: usize = if (head.one()) 1 else items.len;
    var at: usize = 0;
    while (at < items.len) : (at += step) runPiece(m, head, items[at..@min(at + step, items.len)]);
}

fn runPiece(m: *Model, head: *ort.Head, items: []*Item) void {
    var why: protocol.Failure = .{};
    _ = m.batches.fetchAdd(1, .monotonic);
    const input = buildInput(m, head, items) catch return failAll(m, items, .out_of_memory, "out of memory");
    defer alloc_c.free(input.data);
    const out = head.run(input.data, input.dims[0..input.rank], &why) catch |err| switch (err) {
        error.Sticky => {
            failAll(m, items, .internal, why.message());
            stickyExit(&why);
        },
        error.Failed => return failAll(m, items, why.code, why.message()),
        error.OutOfMemory => return failAll(m, items, .out_of_memory, "out of memory"),
    };
    defer out.free();
    if (out.n != items.len) return failAll(m, items, .internal, "onnxruntime: unexpected output shape");
    for (items, 0..) |it, i| answer(m, head, it, out.row(i));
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
    try b.byte('{');
    try b.fields(.{ .model = m.spec.id });
    if (it.f16) {
        const bytes = try it.req.allocator().alloc(u8, row.len * 2);
        for (row, 0..) |v, i| prep.store(bytes, i, .float16, v * scale);
        try b.fields(.{ .vector_f16 = protocol.Base64{ .bytes = bytes } });
    } else {
        try b.key("vector");
        try b.byte('[');
        for (row, 0..) |v, i| {
            if (i > 0) try b.byte(',');
            try b.float(v * scale);
        }
        try b.byte(']');
    }
    try b.byte('}');
}

const Pick = struct { label: usize, score: f32 };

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
    try b.byte('{');
    try b.fields(.{ .model = m.spec.id });
    try b.key("tags");
    try b.byte('[');
    for (picks.items, 0..) |p, i| {
        if (i > 0) try b.byte(',');
        const label = m.labels[p.label];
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

test "embed and tag params" {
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
