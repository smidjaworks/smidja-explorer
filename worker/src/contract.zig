//! The protocol's contract on the worker's side: docs/design/protocol's
//! schema.json and golden transcripts, the same files the Go tests read
//! (internal/worker). Tests only.
//!
//! Every request line of every transcript goes through `protocol.parseLine`
//! and the params reader of its method (`handlers.readParams`), the code the
//! worker answers with: what they make of the line must be what the
//! transcript's response says, and of a request read whole every field was
//! asked for by the reader. Every response line is written again by the
//! worker's own writers from the values read out of it, and must come out
//! the same byte for byte.
//!
//! The files are embedded by build.zig (`contract_files`); a transcript the
//! manifest lists and this file does not fails the test.

const std = @import("std");
const protocol = @import("protocol.zig");
const handlers = @import("handlers.zig");
const image = @import("image.zig");
const ort = @import("ort.zig");
const infer = @import("infer.zig");
const labels = @import("labels.zig");

const t = std.testing;
const Value = std.json.Value;
const Object = std.json.ObjectMap;

const schema_text = @embedFile("schema.json");
const manifest_text = @embedFile("golden/manifest.json");

const Embedded = struct { name: []const u8, text: []const u8 };

const names = [_][]const u8{
    "lifecycle.jsonl",
    "thumbnail.jsonl",
    "inference.jsonl",
    "errors-shape.jsonl",
    "errors-static.jsonl",
    "bad-request.jsonl",
    "malformed.jsonl",
    "first-request.jsonl",
};

const embedded = blk: {
    var all: [names.len]Embedded = undefined;
    for (names, &all) |name, *e| e.* = .{ .name = name, .text = @embedFile("golden/" ++ name) };
    break :blk all;
};

/// A manifest entry as this test reads it.
const Transcript = struct {
    file: []const u8,
    /// Every request is one the schema allows.
    valid: bool,
    /// Whether `hello` was sent before the first line: known for a replay
    /// transcript, a conversation; null for a shape transcript, a list of
    /// examples in no order.
    greeted: ?bool,
};

/// What the worker's own code makes of a request line.
const Outcome = union(enum) {
    /// Not a request, or one out of turn: `bad_request` under this ID.
    rejected: u64,
    /// The params reader refused it with this code.
    failed: protocol.ErrorCode,
    /// Read whole; the handler would start its work.
    read: protocol.Method,
};

fn parse(a: std.mem.Allocator, text: []const u8) !Value {
    return std.json.parseFromSliceLeaky(Value, a, text, .{});
}

fn field(o: Object, name: []const u8) !Value {
    return o.get(name) orelse {
        std.debug.print("no field {s}\n", .{name});
        return error.MissingField;
    };
}

fn str(o: Object, name: []const u8) ![]const u8 {
    const v = try field(o, name);
    return if (v == .string) v.string else error.NotAString;
}

fn int(o: Object, name: []const u8) !i64 {
    const v = try field(o, name);
    return if (v == .integer) v.integer else error.NotAnInteger;
}

fn list(o: Object, name: []const u8) ![]const Value {
    const v = try field(o, name);
    return if (v == .array) v.array.items else error.NotAList;
}

fn number(v: Value) !f32 {
    return switch (v) {
        .float => |f| @floatCast(f),
        .integer => |n| @floatFromInt(n),
        else => error.NotANumber,
    };
}

fn bytesOf(a: std.mem.Allocator, o: Object, name: []const u8) ![]u8 {
    const text = try str(o, name);
    const bytes = try a.alloc(u8, try std.base64.standard.Decoder.calcSizeForSlice(text));
    try std.base64.standard.Decoder.decode(bytes, text);
    return bytes;
}

/// The numbers of a tensor as the protocol packs them: little endian,
/// float32 or half precision.
fn floatsOf(a: std.mem.Allocator, bytes: []const u8, f16_: bool) ![]f32 {
    const size: usize = if (f16_) 2 else 4;
    if (bytes.len % size != 0) return error.CutNumber;
    const out = try a.alloc(f32, bytes.len / size);
    for (out, 0..) |*v, i| {
        v.* = if (f16_)
            @floatCast(@as(f16, @bitCast(std.mem.readInt(u16, bytes[i * 2 ..][0..2], .little))))
        else
            @bitCast(std.mem.readInt(u32, bytes[i * 4 ..][0..4], .little));
    }
    return out;
}

// ---------------------------------------------------------------------------
// Requests
// ---------------------------------------------------------------------------

fn readRequest(tr: Transcript, line: []const u8) !Outcome {
    const req = switch (try protocol.parseLine(t.allocator, line)) {
        .reject => |r| return .{ .rejected = r.id },
        .request => |r| r,
    };
    defer req.destroy();
    if (tr.greeted) |greeted| {
        if (protocol.orderProblem(greeted, req.method) != null) return .{ .rejected = req.id };
    }
    var asked: protocol.Asked = .{ .names = protocol.Buf.init(req.allocator()) };
    req.asked = &asked;
    var why: protocol.Failure = .{};
    handlers.readParams(req, &why) catch |err| switch (err) {
        error.Failed => return .{ .failed = why.code },
        error.OutOfMemory => return err,
    };
    try expectAllAsked(&asked, req.params, "");
    return .{ .read = req.method };
}

/// Whether the worker has no code for this input's kind: it then reads
/// the kind alone and answers `unsupported`.
fn unknownInput(path: []const u8, o: Object) bool {
    if (!std.mem.eql(u8, path, "input.")) return false;
    const kind = o.get("kind") orelse return false;
    return kind != .string or std.meta.stringToEnum(infer.InputKind, kind.string) == null;
}

/// Every field of a request the reader took whole was asked for by it: a
/// field the app sends and the worker never reads fails here.
fn expectAllAsked(asked: *const protocol.Asked, o: Object, path: []const u8) !void {
    if (unknownInput(path, o)) return;
    var it = o.iterator();
    while (it.next()) |e| {
        var mem: [256]u8 = undefined;
        const name = try std.fmt.bufPrint(&mem, "{s}{s}", .{ path, e.key_ptr.* });
        if (!asked.has(name)) {
            std.debug.print("the worker does not read {s}\n", .{name});
            return error.FieldNotRead;
        }
        if (e.value_ptr.* != .object) continue;
        var inner: [256]u8 = undefined;
        try expectAllAsked(asked, e.value_ptr.object, try std.fmt.bufPrint(&inner, "{s}.", .{name}));
    }
}

/// The code of a response's error, or "" for a result.
fn codeOf(resp: Object) ![]const u8 {
    const e = resp.get("error") orelse return "";
    return str(e.object, "code");
}

/// What the worker made of the request must be what the response says.
fn expectAnswered(tr: Transcript, got: Outcome, resp: Object) !void {
    const code = try codeOf(resp);
    switch (got) {
        .rejected => |id| {
            // A request the schema allows is refused only for its turn.
            try t.expect(!tr.valid or tr.greeted != null);
            try t.expectEqual(@as(i64, @intCast(id)), try int(resp, "id"));
            try t.expectEqualStrings("bad_request", code);
        },
        .failed => |c| try t.expectEqualStrings(c.name(), code),
        .read => try t.expect(!std.mem.eql(u8, code, "bad_request")),
    }
}

// ---------------------------------------------------------------------------
// Responses
// ---------------------------------------------------------------------------

/// A list of strings as the JSON array libvips' shim gives for `formats`.
fn stringList(a: std.mem.Allocator, items: []const Value) ![]const u8 {
    var b = protocol.Buf.init(a);
    try b.byte('[');
    for (items, 0..) |item, i| {
        if (i > 0) try b.byte(',');
        try b.string(item.string);
    }
    try b.byte(']');
    return b.slice();
}

/// A metadata object as libvips' shim hands it over: key, value, key,
/// value, each ended by a zero byte.
fn metaOf(a: std.mem.Allocator, meta: Object) ![]const u8 {
    var b = protocol.Buf.init(a);
    var it = meta.iterator();
    while (it.next()) |e| {
        try b.raw(e.key_ptr.*);
        try b.byte(0);
        try b.raw(e.value_ptr.string);
        try b.byte(0);
    }
    return b.slice();
}

fn thumbnailOf(a: std.mem.Allocator, r: Object) !image.Result {
    var out: image.Result = .{ .width = try int(r, "width"), .height = try int(r, "height"), .data = try bytesOf(a, r, "data") };
    if (r.get("md5") == null) return out;
    out.probe = .{
        .md5 = try str(r, "md5"),
        .grey = try bytesOf(a, r, "grey"),
        .source_format = try str(r, "source_format"),
        .frames = try int(r, "frames"),
        .duration_ms = try int(r, "duration_ms"),
        .meta = try metaOf(a, (try field(r, "metadata")).object),
    };
    return out;
}

fn embeddedOf(a: std.mem.Allocator, r: Object) !infer.Embedded {
    const model = try str(r, "model");
    if (r.get("vector_f16") != null) {
        return .{ .model = model, .row = try floatsOf(a, try bytesOf(a, r, "vector_f16"), true), .f16 = true };
    }
    const items = try list(r, "vector");
    const row = try a.alloc(f32, items.len);
    for (items, row) |item, *v| v.* = try number(item);
    return .{ .model = model, .row = row, .f16 = false };
}

/// The tags as a labels file and the picks from it, in the order given.
fn writeTags(a: std.mem.Allocator, b: *protocol.Buf, r: Object) !void {
    const tags = try list(r, "tags");
    const all = try a.alloc(labels.Label, tags.len);
    const picks = try a.alloc(infer.Pick, tags.len);
    for (tags, all, picks, 0..) |tag, *label, *pick, i| {
        label.* = .{ .name = try str(tag.object, "text"), .ns = try str(tag.object, "ns") };
        pick.* = .{ .label = i, .score = try number(try field(tag.object, "score")) };
    }
    try infer.writeTagList(b, try str(r, "model"), all, picks);
}

fn detectedOf(a: std.mem.Allocator, params: Object, r: Object) !infer.Detected {
    const half = if (params.get("encoding")) |e| std.mem.eql(u8, e.string, "f16") else false;
    const items = try list(r, "outputs");
    const outputs = try a.alloc(infer.Output, items.len);
    for (items, outputs) |item, *o| {
        const shape = try list(item.object, "shape");
        const dims = try a.alloc(i64, shape.len);
        for (shape, dims) |d, *dim| dim.* = d.integer;
        o.* = .{
            .name = try str(item.object, "name"),
            .dims = dims,
            .values = try floatsOf(a, try bytesOf(a, item.object, "data"), half),
        };
    }
    return .{
        .model = try str(r, "model"),
        .width = @intCast(try int(r, "width")),
        .height = @intCast(try int(r, "height")),
        .outputs = outputs,
        .f16 = half,
    };
}

/// Writes the result `r` of `method` with the writer its handler uses.
fn writeResult(a: std.mem.Allocator, b: *protocol.Buf, method: protocol.Method, params: Object, r: Object) !void {
    switch (method) {
        .hello => {
            try t.expectEqual(@as(i64, protocol.version), try int(r, "protocol"));
            const formats = try stringList(a, try list(r, "formats"));
            try handlers.writeHello(b, .{ .version = try str(r, "version"), .formats = formats, .ort_version = try str(r, "ort_version") });
        },
        .thumbnail => try image.writeResult(b, try thumbnailOf(a, r)),
        .header => try image.writeHeader(b, .{
            .width = try int(r, "width"),
            .height = try int(r, "height"),
            .source_format = try str(r, "source_format"),
            .frames = try int(r, "frames"),
            .duration_ms = try int(r, "duration_ms"),
        }),
        .load_runtime => {
            const first = (try list(r, "providers"))[0].string;
            try ort.writeResult(b, try str(r, "ort_version"), std.mem.eql(u8, first, "cuda"));
        },
        .load_model, .unload_model => try b.raw(protocol.empty_result),
        .embed => try infer.writeEmbed(b, a, try embeddedOf(a, r)),
        .tag => try writeTags(a, b, r),
        .detect => try infer.writeDetect(b, a, try detectedOf(a, params, r)),
    }
}

/// The response as the worker's reply writer sends it, line feed included.
fn writeResponse(a: std.mem.Allocator, got: Outcome, req_line: []const u8, resp: Object) ![]const u8 {
    var out = protocol.Buf.init(a);
    var reply = protocol.ReplyWriter.init(a);
    reply.capture = &out;
    const id: u64 = @intCast(try int(resp, "id"));
    if (resp.get("error")) |e| {
        const code = std.meta.stringToEnum(protocol.ErrorCode, try str(e.object, "code")) orelse return error.UnknownErrorCode;
        reply.fail(id, code, try str(e.object, "message"));
        return out.slice();
    }
    // A result answers a request that was read whole.
    if (got != .read) return error.ResultForARefusedRequest;
    const params = (try field((try parse(a, req_line)).object, "params")).object;
    var body = protocol.Buf.init(a);
    try writeResult(a, &body, got.read, params, (try field(resp, "result")).object);
    reply.ok(id, body.slice());
    return out.slice();
}

// ---------------------------------------------------------------------------
// Transcripts
// ---------------------------------------------------------------------------

fn checkPair(a: std.mem.Allocator, tr: Transcript, req_line: []const u8, resp_line: []const u8) !void {
    const resp = (try parse(a, resp_line)).object;
    const got = try readRequest(tr, req_line);
    try expectAnswered(tr, got, resp);
    const written = try writeResponse(a, got, req_line, resp);
    try t.expectEqualStrings(resp_line, written[0 .. written.len - 1]);
    try t.expectEqual(@as(u8, '\n'), written[written.len - 1]);
}

fn checkTranscript(a: std.mem.Allocator, tr: Transcript, text: []const u8) !void {
    var lines = std.mem.splitScalar(u8, text[0 .. text.len - 1], '\n');
    var n: usize = 1;
    while (lines.next()) |req_line| : (n += 2) {
        const resp_line = lines.next() orelse return error.RequestWithNoResponse;
        checkPair(a, tr, req_line, resp_line) catch |err| {
            std.debug.print("{s}:{d}: {s}\n", .{ tr.file, n, @errorName(err) });
            return err;
        };
    }
}

fn flag(o: Object, name: []const u8, default: bool) bool {
    return if (o.get(name)) |v| v.bool else default;
}

fn transcriptOf(entry: Object) !Transcript {
    const replay = std.mem.eql(u8, try str(entry, "mode"), "replay");
    return .{
        .file = try str(entry, "file"),
        .valid = flag(entry, "requests_valid", true) and !flag(entry, "raw", false),
        .greeted = if (replay) flag(entry, "send_hello", true) else null,
    };
}

fn textOf(file: []const u8) ![]const u8 {
    for (embedded) |e| {
        if (std.mem.eql(u8, e.name, file)) return e.text;
    }
    std.debug.print("{s} is in the manifest; add it to contract.zig and build.zig\n", .{file});
    return error.TranscriptNotEmbedded;
}

test "every golden line is read and written by the worker's own code" {
    var arena_state = std.heap.ArenaAllocator.init(t.allocator);
    defer arena_state.deinit();
    const a = arena_state.allocator();
    const entries = try list((try parse(a, manifest_text)).object, "transcripts");
    try t.expectEqual(embedded.len, entries.len);
    for (entries) |entry| {
        const tr = try transcriptOf(entry.object);
        try checkTranscript(a, tr, try textOf(tr.file));
    }
}

test "the protocol version is the schema's and the manifest's" {
    var arena_state = std.heap.ArenaAllocator.init(t.allocator);
    defer arena_state.deinit();
    const a = arena_state.allocator();
    try t.expectEqual(@as(i64, protocol.version), try int((try parse(a, schema_text)).object, "protocol_version"));
    try t.expectEqual(@as(i64, protocol.version), try int((try parse(a, manifest_text)).object, "protocol"));
}

/// The values of the enum at `path` under the schema's `$defs`.
fn schemaEnum(a: std.mem.Allocator, def: []const u8, property: []const u8) ![]const Value {
    var at = (try field((try parse(a, schema_text)).object, "$defs")).object;
    for ([_][]const u8{ def, "properties", property }) |name| at = (try field(at, name)).object;
    return list(at, "enum");
}

fn expectNames(comptime E: type, values: []const Value) !void {
    try t.expectEqual(std.enums.values(E).len, values.len);
    for (values) |v| {
        if (std.meta.stringToEnum(E, v.string) == null) {
            std.debug.print("the schema names {s}; the worker does not\n", .{v.string});
            return error.NameTheWorkerLacks;
        }
    }
}

test "the methods and the error codes are the schema's" {
    var arena_state = std.heap.ArenaAllocator.init(t.allocator);
    defer arena_state.deinit();
    const a = arena_state.allocator();
    try expectNames(protocol.Method, try schemaEnum(a, "request", "method"));
    try expectNames(protocol.ErrorCode, try schemaEnum(a, "error", "code"));
}
