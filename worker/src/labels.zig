//! A tagger's labels file, read once at `load_model`: one name per output,
//! with its namespace. A CSV (PixAI's and WD's `selected_tags.csv`) has a
//! header naming the columns `name` and `category`; any other file is a
//! plain list, one name a line, every name `general` (JoyTag's
//! `top_tags.txt`).

const std = @import("std");

pub const Label = struct {
    name: []const u8,
    ns: []const u8,
};

/// Danbooru's category numbers as the namespaces the protocol names. A
/// category that is not a number is taken as it is written.
fn namespace(category: []const u8) []const u8 {
    const known = [_]struct { []const u8, []const u8 }{
        .{ "0", "general" },   .{ "1", "artist" }, .{ "3", "copyright" },
        .{ "4", "character" }, .{ "5", "meta" },   .{ "9", "rating" },
    };
    for (known) |k| {
        if (std.mem.eql(u8, k[0], category)) return k[1];
    }
    return category;
}

/// The labels of `text`, in output order, allocated in `alloc` (an arena:
/// nothing is freed one by one). `csv` says which form the file is.
pub fn parse(alloc: std.mem.Allocator, text: []const u8, csv: bool) error{ OutOfMemory, BadLabels }![]Label {
    return if (csv) parseCsv(alloc, text) else parseList(alloc, text);
}

fn parseList(alloc: std.mem.Allocator, text: []const u8) error{ OutOfMemory, BadLabels }![]Label {
    var out: std.ArrayList(Label) = .empty;
    var lines = std.mem.splitScalar(u8, text, '\n');
    while (lines.next()) |raw| {
        const name = std.mem.trimEnd(u8, raw, "\r");
        if (name.len == 0) continue;
        try out.append(alloc, .{ .name = name, .ns = "general" });
    }
    if (out.items.len == 0) return error.BadLabels;
    return out.items;
}

/// Splits one CSV record: commas outside quotes, `""` inside quotes for a
/// quote. Gives the fields and where the next record starts.
const Csv = struct {
    text: []const u8,
    at: usize = 0,

    fn record(self: *Csv, alloc: std.mem.Allocator) error{OutOfMemory}!?[][]const u8 {
        if (self.at >= self.text.len) return null;
        var fields: std.ArrayList([]const u8) = .empty;
        while (true) {
            try fields.append(alloc, try self.field(alloc));
            if (self.at >= self.text.len) break;
            const c = self.text[self.at];
            self.at += 1;
            if (c == '\n') break;
        }
        return fields.items;
    }

    /// One field, up to the comma or line end that follows it (not taken).
    fn field(self: *Csv, alloc: std.mem.Allocator) error{OutOfMemory}![]const u8 {
        const text = self.text;
        if (self.at >= text.len or text[self.at] != '"') {
            const start = self.at;
            while (self.at < text.len and text[self.at] != ',' and text[self.at] != '\n') self.at += 1;
            return std.mem.trimEnd(u8, text[start..self.at], "\r");
        }
        var out: std.ArrayList(u8) = .empty;
        self.at += 1;
        while (self.at < text.len) : (self.at += 1) {
            if (text[self.at] != '"') {
                try out.append(alloc, text[self.at]);
            } else if (self.at + 1 < text.len and text[self.at + 1] == '"') {
                try out.append(alloc, '"');
                self.at += 1;
            } else break;
        }
        self.at += 1;
        // A carriage return after the closing quote belongs to the line end.
        while (self.at < text.len and text[self.at] == '\r') self.at += 1;
        return out.items;
    }
};

fn column(header: []const []const u8, name: []const u8) ?usize {
    for (header, 0..) |h, i| {
        if (std.mem.eql(u8, h, name)) return i;
    }
    return null;
}

fn parseCsv(alloc: std.mem.Allocator, text: []const u8) error{ OutOfMemory, BadLabels }![]Label {
    var csv = Csv{ .text = text };
    const header = try csv.record(alloc) orelse return error.BadLabels;
    const name_at = column(header, "name") orelse return error.BadLabels;
    const category_at = column(header, "category");
    var out: std.ArrayList(Label) = .empty;
    while (try csv.record(alloc)) |fields| {
        if (fields.len == 1 and fields[0].len == 0) continue; // an empty line
        if (name_at >= fields.len) return error.BadLabels;
        const category = if (category_at) |c| (if (c < fields.len) fields[c] else "") else "";
        try out.append(alloc, .{ .name = fields[name_at], .ns = if (category.len == 0) "general" else namespace(category) });
    }
    if (out.items.len == 0) return error.BadLabels;
    return out.items;
}

const t = std.testing;

test "a CSV with Danbooru's categories, quoted names and line ends of both kinds" {
    var arena = std.heap.ArenaAllocator.init(t.allocator);
    defer arena.deinit();
    const text = "id,tag_id,name,category,count,ips\r\n" ++
        "0,1,red,0,5,[]\r\n" ++
        "1,2,hu_tao_(genshin_impact),4,5,\"[\"\"genshin_impact\"\"]\"\r\n" ++
        "2,3,\"say_\"\"hi\"\", twice\",0,5,[]\n" ++
        "3,4,general,9,5,[]\n" ++
        "4,5,odd,7,5,[]\n";
    const got = try parse(arena.allocator(), text, true);
    try t.expectEqual(@as(usize, 5), got.len);
    try t.expectEqualStrings("red", got[0].name);
    try t.expectEqualStrings("general", got[0].ns);
    try t.expectEqualStrings("character", got[1].ns);
    try t.expectEqualStrings("say_\"hi\", twice", got[2].name);
    try t.expectEqualStrings("rating", got[3].ns);
    try t.expectEqualStrings("7", got[4].ns);
}

test "a plain list is all general, its last line with or without a line feed" {
    var arena = std.heap.ArenaAllocator.init(t.allocator);
    defer arena.deinit();
    const got = try parse(arena.allocator(), "1girl\r\nsolo\n\nlong_hair", false);
    try t.expectEqual(@as(usize, 3), got.len);
    try t.expectEqualStrings("long_hair", got[2].name);
    try t.expectEqualStrings("general", got[2].ns);
}

test "a file with no names, or a CSV with no name column, is refused" {
    var arena = std.heap.ArenaAllocator.init(t.allocator);
    defer arena.deinit();
    try t.expectError(error.BadLabels, parse(arena.allocator(), "", false));
    try t.expectError(error.BadLabels, parse(arena.allocator(), "tag,category\na,0\n", true));
}
