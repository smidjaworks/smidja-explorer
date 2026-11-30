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
const Reference = struct { logits: [][]f64, ids: [][]i64, text: [][]f64 };

fn reference(arena: std.mem.Allocator) !Reference {
    const path = try std.mem.concat(arena, u8, &.{ paths.testdata, "\\tiny.json" });
    const text = try os.readFile(arena, path, 1 << 20);
    return std.json.parseFromSliceLeaky(Reference, arena, text, .{ .ignore_unknown_fields = true });
}

test "the tiny models on the CPU: runtime, loading, embed, tag, batches, errors, unload" {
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
