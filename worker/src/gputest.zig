//! The real phase 4 models on the graphics card, against the known answers
//! in internal/models/testdata/known-answer (ADR 0047 §1). Runs only when
//! REFLIB_TEST_MODELS names a folder laid out as the phase 4 spike left it:
//! `runtime` (the GPU pack), `siglip2/onnx`, `pixai` and `joytag`. The root
//! of a test binary of its own, since a process loads one runtime and the
//! CPU tests load the CPU build. Functional only: nothing is timed.

const std = @import("std");
const build_paths = @import("paths");
const os = @import("os.zig");
const harness = @import("harness.zig");

const Harness = harness.Harness;
const quoted = harness.quoted;
const t = std.testing;

/// The known answers: the image embeddings and top tags, the phrases' IDs
/// and embeddings, made on the CPU from the fp32 files with Pillow.
const Expected = struct {
    phrases: []const struct { text: []const u8, ids: []const i64, embedding_l2: []const f64 },
    images: []const struct {
        file: []const u8,
        siglip2_so400m_patch16_384: struct { embedding_l2: []const f64, best_phrase: usize },
        pixai_tagger_v0_9: []const Tag,
        joytag: []const Tag,
    },
};

const Tag = struct { name: []const u8, score: f64 };

/// How far the worker may be from the reference. The worker resizes with
/// libvips, not Pillow, so images are compared by cosine and by the strong
/// tags; text goes through no resizing. Most tags are within 0.01; the
/// checkerboard's fine pattern resizes differently, and PixAI's
/// checkered_background falls by about 0.18 there.
const image_cosine = 0.99;
const text_cosine = 0.999;
const strong_tag = 0.5;
const tag_score = 0.2;

test "the phase 4 models on the graphics card give the known answers" {
    var arena_state = std.heap.ArenaAllocator.init(t.allocator);
    defer arena_state.deinit();
    const a = arena_state.allocator();
    const dir = try os.getEnv(a, "REFLIB_TEST_MODELS") orelse return error.SkipZigTest;
    var h: Harness = undefined;
    try h.init();
    defer h.deinit();

    const rt = try h.ok(a, 1, try std.fmt.allocPrint(a, "{{\"id\":1,\"method\":\"load_runtime\",\"params\":{{\"dir\":{s}}}}}", .{try quoted(a, try join(a, dir, "runtime"))}));
    try t.expectEqualStrings("cuda", rt.object.get("providers").?.array.items[0].string);
    try loadModels(&h, a, dir);

    const answers = try std.fs.path.join(a, &.{ try os.fullPath(a, build_paths.known_answer), "expected.json" });
    const text = try os.readFile(a, answers, 64 << 20);
    const want = try std.json.parseFromSliceLeaky(Expected, a, text, .{ .ignore_unknown_fields = true });
    const phrases = try checkPhrases(&h, a, want);
    for (want.images, 0..) |img, i| try checkImage(&h, a, img, phrases, 100 + i * 10);
}

fn join(a: std.mem.Allocator, dir: []const u8, rest: []const u8) ![]u8 {
    return std.mem.concat(a, u8, &.{ std.mem.trimEnd(u8, dir, "\\/"), "\\", rest });
}

/// SigLIP 2 (fp16, both halves), PixAI and JoyTag as their catalogue
/// entries would load them.
fn loadModels(h: *Harness, a: std.mem.Allocator, dir: []const u8) !void {
    const lines = [_]struct { []const u8, []const u8 }{
        .{ "siglip2", "\"family\":\"siglip\",\"inputs\":[\"image\",\"tokens\"],\"image_file\":\"onnx/vision_model_fp16.onnx\",\"text_file\":\"onnx/text_model_fp16.onnx\",\"image_output\":\"pooler_output\",\"text_output\":\"pooler_output\",\"dim\":1152,\"preprocess\":{\"image\":{\"size\":384,\"resize\":\"squash\",\"interp\":\"bilinear\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}" },
        .{ "pixai", "\"family\":\"danbooru-tagger\",\"inputs\":[\"image\"],\"image_file\":\"model.onnx\",\"labels_file\":\"selected_tags.csv\",\"image_output\":\"prediction\",\"preprocess\":{\"image\":{\"size\":448,\"resize\":\"squash\",\"interp\":\"bilinear\",\"mean\":[0.5,0.5,0.5],\"std\":[0.5,0.5,0.5]}}" },
        .{ "joytag", "\"family\":\"danbooru-tagger\",\"inputs\":[\"image\"],\"image_file\":\"model.onnx\",\"labels_file\":\"top_tags.txt\",\"activation\":\"sigmoid\",\"preprocess\":{\"image\":{\"size\":448,\"resize\":\"pad\",\"interp\":\"bicubic\",\"mean\":[0.48145466,0.4578275,0.40821073],\"std\":[0.26862954,0.26130258,0.27577711]}}" },
    };
    for (lines, 0..) |l, i| {
        const line = try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"load_model\",\"params\":{{\"model\":\"{s}\",\"dir\":{s},{s}}}}}", .{ 10 + i, l[0], try quoted(a, try join(a, dir, l[0])), l[1] });
        _ = try h.ok(a, 10 + i, line);
    }
}

fn vector(a: std.mem.Allocator, v: std.json.Value) ![]f64 {
    const items = v.object.get("vector").?.array.items;
    const out = try a.alloc(f64, items.len);
    for (items, out) |x, *o| o.* = if (x == .float) x.float else @floatFromInt(x.integer);
    return out;
}

fn cosine(x: []const f64, y: []const f64) f64 {
    var dot: f64 = 0;
    var xx: f64 = 0;
    var yy: f64 = 0;
    for (x, y) |p, q| {
        dot += p * q;
        xx += p * p;
        yy += q * q;
    }
    return dot / @sqrt(xx * yy);
}

/// Each phrase's token IDs give the reference text embedding; the vectors
/// come back for the images' best phrase.
fn checkPhrases(h: *Harness, a: std.mem.Allocator, want: Expected) ![]const []const f64 {
    const out = try a.alloc([]const f64, want.phrases.len);
    for (want.phrases, out, 0..) |p, *o, i| {
        const ids = try idList(a, p.ids);
        const line = try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"embed\",\"params\":{{\"model\":\"siglip2\",\"input\":{{\"kind\":\"tokens\",\"ids\":[{s}]}}}}}}", .{ 20 + i, ids });
        o.* = try vector(a, try h.ok(a, 20 + i, line));
        const c = cosine(o.*, p.embedding_l2);
        if (c < text_cosine) std.debug.print("phrase \"{s}\": cosine {d:.5}\n", .{ p.text, c });
        try t.expect(c >= text_cosine);
    }
    return out;
}

/// The IDs as a JSON list's inside: `262,1855,1`.
fn idList(a: std.mem.Allocator, ids: []const i64) ![]const u8 {
    var b: std.ArrayList(u8) = .empty;
    for (ids, 0..) |id, j| try b.print(a, "{s}{d}", .{ if (j > 0) "," else "", id });
    return b.items;
}

fn checkImage(h: *Harness, a: std.mem.Allocator, img: anytype, phrases: []const []const f64, id: usize) !void {
    const path = try quoted(a, try std.fs.path.join(a, &.{ try os.fullPath(a, build_paths.known_answer), img.file }));
    const input = try std.fmt.allocPrint(a, "\"input\":{{\"kind\":\"image\",\"path\":{s}}}", .{path});
    const v = try vector(a, try h.ok(a, id, try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"embed\",\"params\":{{\"model\":\"siglip2\",{s}}}}}", .{ id, input })));
    const c = cosine(v, img.siglip2_so400m_patch16_384.embedding_l2);
    std.debug.print("{s}: SigLIP 2 cosine {d:.5}\n", .{ img.file, c });
    try t.expect(c >= image_cosine);
    var best: usize = 0;
    for (phrases, 0..) |p, i| {
        if (cosine(v, p) > cosine(v, phrases[best])) best = i;
    }
    try t.expectEqual(img.siglip2_so400m_patch16_384.best_phrase, best);
    for ([_][]const u8{ "pixai", "joytag" }, [_][]const Tag{ img.pixai_tagger_v0_9, img.joytag }, 1..) |model, tags, k| {
        const line = try std.fmt.allocPrint(a, "{{\"id\":{d},\"method\":\"tag\",\"params\":{{\"model\":\"{s}\",{s},\"threshold\":0.2}}}}", .{ id + k, model, input });
        try checkTags(img.file, model, tags, (try h.ok(a, id + k, line)).object.get("tags").?.array.items);
    }
}

/// Every strong reference tag is there, its score near the reference's.
fn checkTags(file: []const u8, model: []const u8, want: []const Tag, got: []const std.json.Value) !void {
    for (want) |w| {
        if (w.score < strong_tag) continue;
        const score = for (got) |g| {
            if (std.mem.eql(u8, g.object.get("text").?.string, w.name)) break switch (g.object.get("score").?) {
                .float => |f| f,
                .integer => |i| @as(f64, @floatFromInt(i)),
                else => 0,
            };
        } else 0;
        std.debug.print("{s} {s} {s}: {d:.3}, reference {d:.3}\n", .{ file, model, w.name, score, w.score });
        try t.expect(@abs(score - w.score) <= tag_score);
    }
}
