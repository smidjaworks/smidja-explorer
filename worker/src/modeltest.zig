//! The model path end to end on the CPU build of ONNX Runtime and the tiny
//! models of worker/testdata (cmd/tinyonnx): requests go through the
//! handlers as the reader would send them, and the replies are read back.
//! Nothing needs a graphics card. Tests only.

const std = @import("std");
const build_paths = @import("paths");
const protocol = @import("protocol.zig");
const os = @import("os.zig");
const ort = @import("ort.zig");
const prep = @import("prep.zig");
const models = @import("models.zig");
const harness = @import("harness.zig");

const Harness = harness.Harness;
const quoted = harness.quoted;

const t = std.testing;

/// The test files' folders, absolute.
const Paths = struct { ort_cpu: []const u8, testdata: []const u8 };

var paths: Paths = undefined;

fn findPaths(arena: std.mem.Allocator) !void {
    paths = .{
        .ort_cpu = try os.fullPath(arena, build_paths.ort_cpu),
        .testdata = try os.fullPath(arena, build_paths.testdata),
    };
}

fn testFile(arena: std.mem.Allocator, name: []const u8) ![]u8 {
    return quoted(arena, try std.mem.concat(arena, u8, &.{ paths.testdata, "\\", name }));
}

fn loadCpuRuntime(h: *Harness, arena: std.mem.Allocator) !std.json.Value {
    const line = try std.fmt.allocPrint(arena, "{{\"id\":1,\"method\":\"load_runtime\",\"params\":{{\"dir\":{s}}}}}", .{try quoted(arena, paths.ort_cpu)});
    return h.ok(arena, 1, line);
}

/// `load_model` of a tiny model: `extra` is the rest of its params.
fn loadLine(arena: std.mem.Allocator, id: u64, model: []const u8, extra: []const u8) ![]u8 {
    return std.fmt.allocPrint(arena, "{{\"id\":{d},\"method\":\"load_model\",\"params\":{{\"model\":\"{s}\",\"dir\":{s},\"device\":\"cpu\",{s}}}}}", .{ id, model, try quoted(arena, paths.testdata), extra });
}

const embedder = "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"image\",\"tokens\"],\"image_file\":\"tiny.onnx\",\"text_file\":\"tiny-text.onnx\"," ++
    "\"image_output\":\"pooler_output\",\"text_output\":\"pooler_output\",\"max_batch\":4,\"batch_wait_ms\":1000," ++
    "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"squash\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}";

const tagger = "\"family\":\"danbooru-tagger\",\"inputs\":[\"image\"],\"image_file\":\"tiny.onnx\",\"labels_file\":\"tiny-tags.csv\"," ++
    "\"image_output\":\"prediction\",\"batch_wait_ms\":0," ++
    "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"pad\",\"interp\":\"bicubic\",\"pad_rgb\":[0,0,255],\"mean\":[0.48145466,0.4578275,0.40821073],\"std\":[0.26862954,0.26130258,0.27577711]}}";

fn vectorOf(arena: std.mem.Allocator, v: std.json.Value) ![]f32 {
    const items = v.object.get("vector").?.array.items;
    const out = try arena.alloc(f32, items.len);
    for (items, out) |x, *o| o.* = switch (x) {
        .float => |f| @floatCast(f),
        .integer => |i| @floatFromInt(i),
        else => return error.TestUnexpectedResult,
    };
    return out;
}

fn expectUnit(v: []const f32) !void {
    var sum: f64 = 0;
    for (v) |x| sum += @as(f64, x) * x;
    try t.expectApproxEqAbs(@as(f64, 1), sum, 1e-5);
}

/// tiny.json, the outputs the generator computed.
const Reference = struct {
    logits: [][]f64,
    ids: [][]i64,
    text: [][]f64,
    detect: struct { boxes: []f64, scores: []f64, mean: []f64 },
    warps: []struct { name: []const u8, exact: bool, matrix: [6]f64, vector: []f64 },
};

fn reference(arena: std.mem.Allocator) !Reference {
    const path = try std.mem.concat(arena, u8, &.{ paths.testdata, "\\tiny.json" });
    const text = try os.readFile(arena, path, 1 << 20);
    return std.json.parseFromSliceLeaky(Reference, arena, text, .{ .ignore_unknown_fields = true });
}

test "the tiny models on the CPU: runtime, loading, embed, tag, batches, detect, warp, errors, unload" {
    var arena_state = std.heap.ArenaAllocator.init(t.allocator);
    defer arena_state.deinit();
    const a = arena_state.allocator();
    try findPaths(a);
    var h: Harness = undefined;
    try h.init();
    defer h.deinit();

    const rt = try loadCpuRuntime(&h, a);
    try t.expectEqualStrings("1.32.0", rt.object.get("ort_version").?.string);
    try t.expectEqualStrings("cpu", rt.object.get("providers").?.array.items[0].string);
    // The same folder again is no change; the CUDA device is not there.
    _ = try loadCpuRuntime(&h, a);
    try t.expectEqualStrings("unsupported", try h.failed(a, 2, "{\"id\":2,\"method\":\"load_model\",\"params\":{\"model\":\"g\",\"family\":\"siglip\",\"dim\":8,\"dir\":\"C:\\\\m\",\"inputs\":[\"tokens\"],\"text_file\":\"x.onnx\"}}"));

    try testEmbedder(&h, a);
    try testTagger(&h, a);
    try testRefusedModels(&h, a);
    try testFixedBatch(&h, a);
    try testDetector(&h, a);
    try testWarp(&h, a);
    try testUnload(&h, a);
}

fn testEmbedder(h: *Harness, a: std.mem.Allocator) !void {
    _ = try h.ok(a, 10, try loadLine(a, 10, "tiny-embed", embedder));
    // A second load with the same params is no change; with others it is refused.
    _ = try h.ok(a, 11, try loadLine(a, 11, "tiny-embed", embedder));
    try t.expectEqualStrings("bad_request", try h.failed(a, 12, try loadLine(a, 12, "tiny-embed", "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"tokens\"],\"text_file\":\"tiny-text.onnx\"")));

    const wide = try testFile(a, "wide.png");
    const v32 = try vectorOf(a, try h.ok(a, 13, try std.fmt.allocPrint(a, "{{\"id\":13,\"method\":\"embed\",\"params\":{{\"model\":\"tiny-embed\",\"input\":{{\"kind\":\"image\",\"path\":{s}}}}}}}", .{wide})));
    try t.expectEqual(@as(usize, 8), v32.len);
    try expectUnit(v32);
    // The same vector at half precision, rounded once from the same numbers.
    const r16 = try h.ok(a, 14, try std.fmt.allocPrint(a, "{{\"id\":14,\"method\":\"embed\",\"params\":{{\"model\":\"tiny-embed\",\"input\":{{\"kind\":\"image\",\"path\":{s}}},\"encoding\":\"f16\"}}}}", .{wide}));
    var halves: [16]u8 = undefined;
    try std.base64.standard.Decoder.decode(&halves, r16.object.get("vector_f16").?.string);
    for (v32, 0..) |x, i| {
        const want: u16 = @bitCast(@as(f16, @floatCast(x)));
        try t.expectEqual(want, std.mem.readInt(u16, halves[i * 2 ..][0..2], .little));
    }
    try testTokens(h, a);
    try testImageNumbers(a);
}

/// Four token lists sent at once run as one batch, each answered with its own
/// vector, which matches the generator's.
fn testTokens(h: *Harness, a: std.mem.Allocator) !void {
    const ref = try reference(a);
    const m = models.acquire("tiny-embed").?;
    const before = m.batches.load(.monotonic);
    models.release(m);
    for (0..4) |i| {
        const ids = ref.ids[i % 2];
        const line = try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"embed\",\"params\":{{\"model\":\"tiny-embed\",\"input\":{{\"kind\":\"tokens\",\"ids\":[{d},{d},{d},{d}]}}}}}}", .{ 20 + i, ids[0], ids[1], ids[2], ids[3] });
        try h.send(line);
    }
    for (0..4) |i| {
        const got = try vectorOf(a, (try h.result(a, 20 + i)).object.get("result").?);
        for (got, ref.text[i % 2]) |g, w| try t.expectApproxEqAbs(@as(f32, @floatCast(w)), g, 1e-5);
    }
    try t.expectEqual(before + 1, m.batches.load(.monotonic));
}

/// The image session gives the generator's numbers for its inputs, in
/// float32 and from the float16 file.
fn testImageNumbers(a: std.mem.Allocator) !void {
    const ref = try reference(a);
    for ([_][]const u8{ "tiny.onnx", "tiny-f16.onnx" }, [_]prep.Elem{ .float, .float16 }) |file, elem| {
        var why: protocol.Failure = .{};
        const path = try std.mem.concat(a, u8, &.{ paths.testdata, "\\", file });
        var head = try ort.Head.open(a, path, file, "logits", .{ .cuda = false }, &why);
        defer head.close();
        const data = try a.alloc(u8, 2 * 768 * elem.bytes());
        for (0..2) |k| {
            for (0..768) |i| prep.store(data, k * 768 + i, elem, @floatCast(@as(f64, @floatFromInt((i * 7 + k * 3) % 32)) / 16 - 1));
        }
        const out = try head.run(data, &.{ 2, 3, 16, 16 }, &why);
        defer out.free();
        for (0..2) |k| {
            for (out.row(k), ref.logits[k]) |g, w| try t.expectApproxEqAbs(@as(f32, @floatCast(w)), g, 1e-4);
        }
    }
}

fn tagLine(a: std.mem.Allocator, id: u64, model: []const u8, file: []const u8, rest: []const u8) ![]u8 {
    return std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"tag\",\"params\":{{\"model\":\"{s}\",\"input\":{{\"kind\":\"image\",\"path\":{s}}},{s}}}}}", .{ id, model, try testFile(a, file), rest });
}

fn testTagger(h: *Harness, a: std.mem.Allocator) !void {
    _ = try h.ok(a, 30, try loadLine(a, 30, "tiny-tag", tagger));
    // The same file read through logits and a sigmoid applied by the worker.
    const logits = try std.mem.replaceOwned(u8, a, try std.mem.replaceOwned(u8, a, tagger, "\"prediction\"", "\"logits\",\"activation\":\"sigmoid\""), "tiny-tags.csv", "tiny-tags.txt");
    _ = try h.ok(a, 31, try loadLine(a, 31, "tiny-logits", logits));

    const all = (try h.ok(a, 32, try tagLine(a, 32, "tiny-tag", "tall.jpg", "\"threshold\":0"))).object.get("tags").?.array.items;
    try t.expectEqual(@as(usize, 8), all.len);
    var last: f64 = 2;
    for (all) |tag| {
        const s = tag.object.get("score").?.float;
        try t.expect(s <= last);
        last = s;
    }
    const via = (try h.ok(a, 33, try tagLine(a, 33, "tiny-logits", "tall.jpg", "\"threshold\":0"))).object.get("tags").?.array.items;
    try t.expectEqual(all[0].object.get("score").?.float, via[0].object.get("score").?.float);
    try t.expectEqualStrings(all[0].object.get("text").?.string, via[0].object.get("text").?.string);
    try t.expectEqualStrings("general", via[0].object.get("ns").?.string);

    // A floor per namespace, and the threshold for the others.
    const floor = all[3].object.get("score").?.float;
    const rest = try std.fmt.allocPrint(a, "\"threshold\":{d},\"thresholds\":{{\"character\":0,\"rating\":1}}", .{floor});
    const some = (try h.ok(a, 34, try tagLine(a, 34, "tiny-tag", "tall.jpg", rest))).object.get("tags").?.array.items;
    for (some) |tag| {
        const ns = tag.object.get("ns").?.string;
        try t.expect(!std.mem.eql(u8, ns, "rating"));
        try t.expect(std.mem.eql(u8, ns, "character") or tag.object.get("score").?.float >= floor);
    }
    var characters: usize = 0;
    for (some) |tag| characters += @intFromBool(std.mem.eql(u8, tag.object.get("ns").?.string, "character"));
    try t.expectEqual(@as(usize, 1), characters);

    // The embed and tag of one file decode it once: both inputs are kept.
    _ = try h.ok(a, 35, try std.fmt.allocPrint(a, "{{\"id\":35,\"method\":\"embed\",\"params\":{{\"model\":\"tiny-embed\",\"input\":{{\"kind\":\"image\",\"path\":{s}}}}}}}", .{try testFile(a, "tall.jpg")}));
    try t.expect(cachedInputs("tall.jpg") >= 2);
    try testRequestErrors(h, a);
}

fn cachedInputs(name: []const u8) usize {
    prep.cache.lock.lock();
    defer prep.cache.lock.unlock();
    var n: usize = 0;
    for (prep.cache.entries.items) |e| n += @intFromBool(std.mem.endsWith(u8, e.path, name));
    return n;
}

fn testRequestErrors(h: *Harness, a: std.mem.Allocator) !void {
    const cases = [_]struct { u64, []const u8, []const u8 }{
        .{ 40, "\"model\":\"nope\",\"input\":{\"kind\":\"tokens\",\"ids\":[1]}", "model_not_ready" },
        .{ 41, "\"model\":\"tiny-tag\",\"input\":{\"kind\":\"tokens\",\"ids\":[1]}", "unsupported" },
        .{ 42, "\"model\":\"tiny-embed\",\"input\":{\"kind\":\"audio\",\"path\":\"C:\\\\a.wav\"}", "unsupported" },
        .{ 43, "\"model\":\"tiny-embed\",\"input\":{\"kind\":\"image\",\"path\":\"Z:\\\\does\\\\not\\\\exist.jpg\"}", "not_found" },
        .{ 44, "\"model\":\"tiny-embed\",\"input\":{\"kind\":\"image\",\"path\":\"relative.png\"}", "bad_request" },
    };
    for (cases) |c| {
        const line = try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"embed\",\"params\":{{{s}}}}}", .{ c[0], c[1] });
        try t.expectEqualStrings(c[2], try h.failed(a, c[0], line));
    }
    const files = [_]struct { u64, []const u8, []const u8 }{ .{ 45, "broken.png", "decode_failed" }, .{ 46, "not-an-image.txt", "unsupported" } };
    for (files) |c| try t.expectEqualStrings(c[2], try h.failed(a, c[0], try tagLine(a, c[0], "tiny-tag", c[1], "\"threshold\":0.5")));
    try t.expectEqualStrings("unsupported", try h.failed(a, 47, try tagLine(a, 47, "tiny-embed", "wide.png", "\"threshold\":0.5")));
}

/// Model files the worker cannot feed are refused at load, with the reason.
fn testRefusedModels(h: *Harness, a: std.mem.Allocator) !void {
    const cases = [_]struct { u64, []const u8, []const u8, []const u8 }{
        .{ 50, "tiny-int8.onnx", "\"size\":16", "tiny-int8.onnx: input pixel_values is int8; only float and float16 are read" },
        .{ 51, "tiny.onnx", "\"size\":32", "tiny.onnx: input pixel_values has a fixed size other than 32 by 32 by 3" },
        .{ 52, "missing.onnx", "\"size\":16", "" },
    };
    for (cases) |c| {
        const extra = try std.fmt.allocPrint(a, "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"{s}\",\"preprocess\":{{\"image\":{{{s},\"resize\":\"squash\",\"mean\":[0,0,0],\"std\":[1,1,1]}}}}", .{ c[1], c[2] });
        const code = try h.failed(a, c[0], try loadLine(a, c[0], "refused", extra));
        if (c[3].len > 0) {
            try t.expectEqualStrings("unsupported", code);
            try t.expectEqualStrings(c[3], try h.message(a, c[0]));
        } else try t.expectEqualStrings("not_found", code);
    }
    // dim is checked against what the warm-up gives.
    const wrong_dim = try std.mem.replaceOwned(u8, a, embedder, "\"dim\":8", "\"dim\":9");
    try t.expectEqualStrings("unsupported", try h.failed(a, 53, try loadLine(a, 53, "refused", wrong_dim)));
    try t.expect(models.acquire("refused") == null);
}

/// A file whose batch is fixed at 1 runs requests one at a time.
fn testFixedBatch(h: *Harness, a: std.mem.Allocator) !void {
    const one = try std.mem.replaceOwned(u8, a, embedder, "\"tiny.onnx\"", "\"tiny-batch1.onnx\"");
    _ = try h.ok(a, 60, try loadLine(a, 60, "tiny-one", one));
    const wide = try testFile(a, "wide.png");
    for (0..3) |i| try h.send(try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"embed\",\"params\":{{\"model\":\"tiny-one\",\"input\":{{\"kind\":\"image\",\"path\":{s}}}}}}}", .{ 61 + i, wide }));
    for (0..3) |i| try expectUnit(try vectorOf(a, (try h.result(a, 61 + i)).object.get("result").?));
}

/// Unloading answers what was queued first; afterwards the model is not ready.
fn testUnload(h: *Harness, a: std.mem.Allocator) !void {
    try h.send("{\"id\":70,\"method\":\"embed\",\"params\":{\"model\":\"tiny-embed\",\"input\":{\"kind\":\"tokens\",\"ids\":[3,4]}}}");
    _ = try h.ok(a, 71, "{\"id\":71,\"method\":\"unload_model\",\"params\":{\"model\":\"tiny-embed\"}}");
    try t.expect((try h.result(a, 70)).object.get("result") != null);
    try t.expectEqualStrings("model_not_ready", try h.failed(a, 72, "{\"id\":72,\"method\":\"embed\",\"params\":{\"model\":\"tiny-embed\",\"input\":{\"kind\":\"tokens\",\"ids\":[3,4]}}}"));
    _ = try h.ok(a, 73, "{\"id\":73,\"method\":\"unload_model\",\"params\":{\"model\":\"never-loaded\"}}");
    for ([_][]const u8{ "tiny-tag", "tiny-logits", "tiny-one" }) |id| models.unload(id);
}

// ---------------------------------------------------------------------------
// `detect` and the `warp` input
// ---------------------------------------------------------------------------

const detector = "\"family\":\"yunet\",\"inputs\":[\"image\"],\"image_file\":\"tiny-detect.onnx\",\"batch_wait_ms\":0," ++
    "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"pad\",\"pad_rgb\":[0,0,255],\"mean\":[0,0,0],\"std\":[1,1,1]}}";

/// A face recogniser's shape: an image in, one vector out, no text half. Its
/// pre-processing is the detector's, so the two can be compared.
const recogniser = "\"family\":\"arcface\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"tiny.onnx\",\"image_output\":\"pooler_output\",\"batch_wait_ms\":0," ++
    "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"pad\",\"pad_rgb\":[0,0,255],\"mean\":[0,0,0],\"std\":[1,1,1]}}";

/// An embedder that cuts the centre square out, white outside a warp.
const cropper = "\"family\":\"arcface\",\"dim\":8,\"inputs\":[\"image\"],\"image_file\":\"tiny.onnx\",\"image_output\":\"pooler_output\",\"batch_wait_ms\":0," ++
    "\"preprocess\":{\"image\":{\"size\":16,\"resize\":\"crop\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}";

/// A request of a model method: `input` is the input object's fields, `rest`
/// what follows it in the params (with its leading comma).
fn modelLine(a: std.mem.Allocator, id: u64, method: []const u8, model: []const u8, input: []const u8, rest: []const u8) ![]u8 {
    return std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"{s}\",\"params\":{{\"model\":\"{s}\",\"input\":{{{s}}}{s}}}}}", .{ id, method, model, input, rest });
}

fn imageInput(a: std.mem.Allocator, file: []const u8) ![]u8 {
    return std.fmt.allocPrint(a, "\"kind\":\"image\",\"path\":{s}", .{try testFile(a, file)});
}

fn warpInput(a: std.mem.Allocator, file: []const u8, m: [6]f64) ![]u8 {
    return std.fmt.allocPrint(a, "\"kind\":\"warp\",\"path\":{s},\"matrix\":[{d},{d},{d},{d},{d},{d}]", .{ try testFile(a, file), m[0], m[1], m[2], m[3], m[4], m[5] });
}

/// One output of a `detect` reply, its numbers decoded.
const Detected = struct { name: []const u8, shape: []i64, values: []f32 };

fn detectedOf(a: std.mem.Allocator, result: std.json.Value, half: bool) ![]Detected {
    const items = result.object.get("outputs").?.array.items;
    const out = try a.alloc(Detected, items.len);
    for (items, out) |item, *o| {
        const dims = item.object.get("shape").?.array.items;
        const shape = try a.alloc(i64, dims.len);
        for (dims, shape) |d, *s| s.* = d.integer;
        const text = item.object.get("data").?.string;
        const bytes = try a.alloc(u8, try std.base64.standard.Decoder.calcSizeForSlice(text));
        try std.base64.standard.Decoder.decode(bytes, text);
        const width: usize = if (half) 2 else 4;
        const values = try a.alloc(f32, bytes.len / width);
        for (values, 0..) |*v, i| v.* = if (half)
            @floatCast(@as(f16, @bitCast(std.mem.readInt(u16, bytes[i * 2 ..][0..2], .little))))
        else
            @bitCast(std.mem.readInt(u32, bytes[i * 4 ..][0..4], .little));
        o.* = .{ .name = item.object.get("name").?.string, .shape = shape, .values = values };
    }
    return out;
}

fn expectSize(result: std.json.Value, width: i64, height: i64) !void {
    try t.expectEqual(width, result.object.get("width").?.integer);
    try t.expectEqual(height, result.object.get("height").?.integer);
}

fn testDetector(h: *Harness, a: std.mem.Allocator) !void {
    _ = try h.ok(a, 80, try loadLine(a, 80, "tiny-detect", detector));
    _ = try h.ok(a, 81, try loadLine(a, 81, "tiny-face", recogniser));
    const wide = try imageInput(a, "wide.png");

    // Every output, in the file's order, each with its own shape, and the
    // picture's size: wide.png is 32 by 16.
    const r = try h.ok(a, 82, try modelLine(a, 82, "detect", "tiny-detect", wide, ""));
    try t.expectEqualStrings("tiny-detect", r.object.get("model").?.string);
    try expectSize(r, 32, 16);
    const outs = try detectedOf(a, r, false);
    try t.expectEqual(@as(usize, 3), outs.len);
    for (outs, [_][]const u8{ "boxes", "scores", "mean" }, [_][]const i64{ &.{ 1, 8 }, &.{ 1, 8 }, &.{ 1, 3, 1, 1 } }) |o, name, shape| {
        try t.expectEqualStrings(name, o.name);
        try t.expectEqualSlices(i64, shape, o.shape);
    }
    try testDetectedNumbers(h, a, outs);
    try testDetectForms(h, a, outs);
    try testDetectErrors(h, a);
    try testOutputNumbers(a);
    for ([_][]const u8{ "tiny-detect", "tiny-face" }) |id| models.unload(id);
}

/// What the picture gives: its left half red, its right half transparent
/// and so the padding's blue, a quarter of the padded square each way; the
/// scores are the boxes' sigmoid, and the boxes point where the recogniser's
/// vector does, since both are the same layer over the same input.
fn testDetectedNumbers(h: *Harness, a: std.mem.Allocator, outs: []const Detected) !void {
    for (outs[2].values, [_]f32{ 0.25, 0, 0.75 }) |got, want| try t.expectApproxEqAbs(want, got, 0.02);
    var sum: f64 = 0;
    for (outs[0].values, outs[1].values) |x, s| {
        try t.expectApproxEqAbs(1 / (1 + @exp(-x)), s, 1e-5);
        sum += @as(f64, x) * x;
    }
    const v = try vectorOf(a, try h.ok(a, 83, try modelLine(a, 83, "embed", "tiny-face", try imageInput(a, "wide.png"), "")));
    try expectUnit(v);
    for (outs[0].values, v) |x, w| try t.expectApproxEqAbs(w, @as(f32, @floatCast(x / @sqrt(sum))), 1e-5);
}

/// Half precision, a picture stored on its side, the outputs named at load,
/// and several requests at once on a batch fixed at 1.
fn testDetectForms(h: *Harness, a: std.mem.Allocator, outs: []const Detected) !void {
    const wide = try imageInput(a, "wide.png");
    const halves = try detectedOf(a, try h.ok(a, 84, try modelLine(a, 84, "detect", "tiny-detect", wide, ",\"encoding\":\"f16\"")), true);
    for (outs, halves) |o, half| {
        try t.expectEqualSlices(i64, o.shape, half.shape);
        for (o.values, half.values) |x, y| try t.expectEqual(@as(f32, @floatCast(@as(f16, @floatCast(x)))), y);
    }
    // turned.jpg is stored 32 by 16 and tagged to be shown turned: 16 by 32.
    try expectSize(try h.ok(a, 85, try modelLine(a, 85, "detect", "tiny-detect", try imageInput(a, "turned.jpg"), "")), 16, 32);
    // The size comes with the cached input too.
    try expectSize(try h.ok(a, 86, try modelLine(a, 86, "detect", "tiny-detect", try imageInput(a, "turned.jpg"), "")), 16, 32);
    // A warp, the part round a face drawn by hand (ADR 0065 §8): the
    // upright picture's size, as for the whole picture.
    try expectSize(try h.ok(a, 89, try modelLine(a, 89, "detect", "tiny-detect", try warpInput(a, "turned.jpg", .{ 2, 0, 0, 2, -4, -8 }), "")), 16, 32);

    const named = try std.mem.concat(a, u8, &.{ detector, ",\"outputs\":[\"mean\",\"scores\"]" });
    _ = try h.ok(a, 87, try loadLine(a, 87, "tiny-detect-two", named));
    const two = try detectedOf(a, try h.ok(a, 88, try modelLine(a, 88, "detect", "tiny-detect-two", wide, "")), false);
    try t.expectEqual(@as(usize, 2), two.len);
    try t.expectEqualStrings("mean", two[0].name);
    try t.expectEqualSlices(f32, outs[1].values, two[1].values);
    models.unload("tiny-detect-two");

    for (0..3) |i| try h.send(try modelLine(a, 90 + i, "detect", "tiny-detect", wide, ""));
    for (0..3) |i| try expectSize((try h.result(a, 90 + i)).object.get("result").?, 32, 16);
}

fn testDetectErrors(h: *Harness, a: std.mem.Allocator) !void {
    const wide = try imageInput(a, "wide.png");
    const cases = [_]struct { u64, []const u8, []const u8, []const u8, []const u8, []const u8 }{
        .{ 100, "detect", "tiny-face", wide, "", "unsupported" },
        .{ 101, "embed", "tiny-detect", wide, "", "unsupported" },
        .{ 102, "tag", "tiny-detect", wide, ",\"threshold\":0.5", "unsupported" },
        .{ 103, "detect", "tiny-detect", "\"kind\":\"tokens\",\"ids\":[1]", "", "unsupported" },
        .{ 104, "detect", "tiny-detect", try warpInput(a, "wide.png", .{ 1, 2, 2, 4, 0, 0 }), "", "bad_request" },
        .{ 105, "detect", "tiny-detect", "\"kind\":\"image\",\"path\":\"Z:\\\\does\\\\not\\\\exist.jpg\"", "", "not_found" },
        .{ 106, "detect", "tiny-detect", try imageInput(a, "broken.png"), "", "decode_failed" },
        .{ 107, "detect", "nope", wide, "", "model_not_ready" },
        .{ 108, "detect", "tiny-detect", wide, ",\"encoding\":\"f8\"", "bad_request" },
    };
    for (cases) |c| try t.expectEqualStrings(c[5], try h.failed(a, c[0], try modelLine(a, c[0], c[1], c[2], c[3], c[4])));
    try t.expectEqualStrings("model \"tiny-face\" is an embedder; use embed", try h.message(a, 100));
    try t.expectEqualStrings("model \"tiny-detect\" is a detector; use detect", try h.message(a, 101));
    // An output the file does not have is refused at load, by name.
    const missing = try std.mem.concat(a, u8, &.{ detector, ",\"outputs\":[\"boxes\",\"landmarks\"]" });
    try t.expectEqualStrings("unsupported", try h.failed(a, 109, try loadLine(a, 109, "refused", missing)));
    try t.expectEqualStrings("tiny-detect.onnx: no output named landmarks", try h.message(a, 109));
}

/// The detector's session gives the generator's numbers for its input, each
/// output with its shape.
fn testOutputNumbers(a: std.mem.Allocator) !void {
    const ref = try reference(a);
    var why: protocol.Failure = .{};
    const path = try std.mem.concat(a, u8, &.{ paths.testdata, "\\tiny-detect.onnx" });
    var head = try ort.Head.open(a, path, "tiny-detect.onnx", "", .{ .cuda = false }, &why);
    defer head.close();
    try head.wantOutputs(a, &.{}, &why);
    const data = try a.alloc(u8, 768 * 4);
    for (0..768) |i| prep.store(data, i, .float, @floatCast(@as(f64, @floatFromInt((i * 7) % 32)) / 16 - 1));
    const outs = try head.runAll(data, &.{ 1, 3, 16, 16 }, &why);
    defer outs.free();
    try t.expectEqual(@as(usize, 3), outs.count());
    try t.expectEqualSlices(i64, &.{ 1, 3, 1, 1 }, outs.dims(2));
    for ([_][]const f64{ ref.detect.boxes, ref.detect.scores, ref.detect.mean }, 0..) |want, i| {
        try t.expectEqual(want.len, outs.values(i).len);
        for (outs.values(i), want) |g, w| try t.expectApproxEqAbs(@as(f32, @floatCast(w)), g, 1e-4);
    }
}

fn expectClose(got: []const f32, want: []const f32, tolerance: f32) !void {
    try t.expectEqual(want.len, got.len);
    for (got, want) |g, w| try t.expectApproxEqAbs(w, g, tolerance);
}

fn testWarp(h: *Harness, a: std.mem.Allocator) !void {
    _ = try h.ok(a, 120, try loadLine(a, 120, "tiny-crop", cropper));
    _ = try h.ok(a, 119, try loadLine(a, 119, "tiny-text-only", "\"family\":\"siglip\",\"dim\":8,\"inputs\":[\"tokens\"],\"text_file\":\"tiny-text.onnx\""));
    // The centre square of tall.jpg, 16 by 32, cut out by the fit and by a
    // shift of eight rows: the same pixels, the same vector.
    const fitted = try vectorOf(a, try h.ok(a, 121, try modelLine(a, 121, "embed", "tiny-crop", try imageInput(a, "tall.jpg"), "")));
    const shifted = try vectorOf(a, try h.ok(a, 122, try modelLine(a, 122, "embed", "tiny-crop", try warpInput(a, "tall.jpg", .{ 1, 0, 0, 1, 0, -8 }), "")));
    try expectClose(shifted, fitted, 1e-6);
    // Elsewhere it is another vector.
    const top = try vectorOf(a, try h.ok(a, 123, try modelLine(a, 123, "embed", "tiny-crop", try warpInput(a, "tall.jpg", .{ 1, 0, 0, 1, 0, 0 }), "")));
    var apart: f32 = 0;
    for (top, fitted) |x, y| apart = @max(apart, @abs(x - y));
    try t.expect(apart > 1e-3);

    // The generator's maps of grid.png: exact where whole pixels are read;
    // between pixels libvips weighs in steps of its own, so a pixel may come
    // out a level away, which moves a number of the vector by thousandths (a
    // map a pixel off moves it by hundredths).
    const ref = try reference(a);
    try t.expectEqual(@as(usize, 4), ref.warps.len);
    for (ref.warps, 0..) |w, i| {
        const got = try vectorOf(a, try h.ok(a, 130 + i, try modelLine(a, 130 + i, "embed", "tiny-crop", try warpInput(a, "grid.png", w.matrix), "")));
        const want = try a.alloc(f32, w.vector.len);
        for (want, w.vector) |*o, x| o.* = @floatCast(x);
        try expectUnit(got);
        try expectClose(got, want, if (w.exact) 1e-5 else 6e-3);
    }
    try testWarpErrors(h, a);
    for ([_][]const u8{ "tiny-crop", "tiny-text-only" }) |id| models.unload(id);
}

fn testWarpErrors(h: *Harness, a: std.mem.Allocator) !void {
    const grid = try testFile(a, "grid.png");
    const cases = [_]struct { u64, []const u8, []const u8 }{
        .{ 140, "\"matrix\":[1,2,2,4,0,0]", "bad_request" },
        .{ 141, "\"matrix\":[0,0,0,0,0,0]", "bad_request" },
        .{ 142, "\"matrix\":[1,0,0,1,0]", "bad_request" },
        .{ 143, "\"matrix\":[1,0,0,\"1\",0,0]", "bad_request" },
        .{ 144, "\"x\":1", "bad_request" },
    };
    for (cases) |c| {
        const input = try std.fmt.allocPrint(a, "\"kind\":\"warp\",\"path\":{s},{s}", .{ grid, c[1] });
        try t.expectEqualStrings(c[2], try h.failed(a, c[0], try modelLine(a, c[0], "embed", "tiny-crop", input, "")));
    }
    try t.expectEqualStrings("input.matrix must not be singular", try h.message(a, 140));
    const gone = "\"kind\":\"warp\",\"path\":\"Z:\\\\does\\\\not\\\\exist.jpg\",\"matrix\":[1,0,0,1,0,0]";
    try t.expectEqualStrings("not_found", try h.failed(a, 145, try modelLine(a, 145, "embed", "tiny-crop", gone, "")));
    try t.expectEqualStrings("decode_failed", try h.failed(a, 146, try modelLine(a, 146, "embed", "tiny-crop", try warpInput(a, "broken.png", .{ 1, 0, 0, 1, 0, 0 }), "")));
    // A model with no image half does not read a warp; a tagger does.
    try t.expectEqualStrings("unsupported", try h.failed(a, 147, try modelLine(a, 147, "embed", "tiny-text-only", try warpInput(a, "grid.png", .{ 1, 0, 0, 1, 0, 0 }), "")));
    const tags = try h.ok(a, 148, try modelLine(a, 148, "tag", "tiny-tag", try warpInput(a, "grid.png", .{ 0.5, 0, 0, 0.5, 0, 0 }), ",\"threshold\":0"));
    try t.expectEqual(@as(usize, 8), tags.object.get("tags").?.array.items.len);
}
