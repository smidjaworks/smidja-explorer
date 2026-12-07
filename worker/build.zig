// Build script for the worker: Zig, the libvips shim and the ONNX Runtime
// shim in C, the prebuilt libvips from deps/vips and ONNX Runtime's headers
// from deps/onnxruntime (both fetched by `wails3 task worker:deps`).
// onnxruntime.dll is not linked: the worker loads it at run time from the
// GPU pack folder, and the tests from the CPU build in deps/onnxruntime.
//
//   zig build                                    -> zig-out/bin/rlworker.exe
//   zig build --prefix .. --prefix-exe-dir bin   -> ../bin/rlworker.exe (what the app's build does)
//   zig build test                               (REFLIB_TEST_MODELS=<folder> adds the real models on the GPU)
//
// Written for Zig 0.17.1, the release the plan pins (docs/build.md).
const std = @import("std");

const vips_dll = "deps/vips/bin/libvips-42.dll";

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{
        .default_target = .{ .cpu_arch = .x86_64, .os_tag = .windows, .abi = .gnu },
    });
    const optimize = b.standardOptimizeOption(.{ .preferred_optimize_mode = .ReleaseSafe });

    const exe = b.addExecutable(.{ .name = "rlworker", .root_module = workerModule(b, "src/main.zig", target, optimize) });
    b.installArtifact(exe);
    // libvips is one DLL and stays a separate file beside the worker (LGPL).
    b.getInstallStep().dependOn(&b.addInstallBinFile(b.path(vips_dll), "libvips-42.dll").step);

    // The unit tests and the CPU model path; then the real models on the
    // graphics card, in a process of their own (one runtime per process),
    // skipped unless REFLIB_TEST_MODELS is set.
    const test_step = b.step("test", "Run the unit tests");
    for ([_][]const u8{ "src/main.zig", "src/gputest.zig" }) |root| {
        const tests = b.addTest(.{ .root_module = workerModule(b, root, target, optimize) });
        const run_tests = b.addRunArtifact(tests);
        // Windows looks for a DLL in the working folder: run where libvips is.
        run_tests.setCwd(b.path("deps/vips/bin"));
        // What the GPU tests do depends on the environment: never cached.
        run_tests.has_side_effects = std.mem.endsWith(u8, root, "gputest.zig");
        test_step.dependOn(&run_tests.step);
    }
}

/// The worker's sources with the two shims, the only code that sees the
/// libraries' headers, and the import library of the prebuilt libvips.
/// `root` is main.zig, or a test file that is the root of a test binary;
/// `paths` tells the tests where their files are.
fn workerModule(b: *std.Build, root: []const u8, target: std.Build.ResolvedTarget, optimize: std.builtin.OptimizeMode) *std.Build.Module {
    const mod = b.createModule(.{
        .root_source_file = b.path(root),
        .target = target,
        .optimize = optimize,
        .link_libc = true,
    });
    mod.addCSourceFile(.{ .file = b.path("src/vips_shim.c"), .flags = &.{"-std=c11"} });
    mod.addIncludePath(b.path("deps/vips/include"));
    mod.addIncludePath(b.path("deps/vips/include/glib-2.0"));
    mod.addIncludePath(b.path("deps/vips/lib/glib-2.0/include"));
    mod.addObjectFile(b.path("deps/vips/lib/libvips.lib"));
    mod.addCSourceFile(.{ .file = b.path("src/ort_shim.c"), .flags = &.{"-std=c11"} });
    mod.addIncludePath(b.path("deps/onnxruntime/build/native/include"));

    // From the folder the tests run in (deps/vips/bin, below).
    const paths = b.addOptions();
    paths.addOption([]const u8, "ort_cpu", "../../onnxruntime/runtimes/win-x64/native");
    paths.addOption([]const u8, "testdata", "../../../testdata");
    paths.addOption([]const u8, "known_answer", "../../../../internal/models/testdata/known-answer");
    mod.addOptions("paths", paths);
    addContract(b, mod);
    return mod;
}

/// The protocol's schema and golden transcripts, under these names for
/// `@embedFile` in src/contract.zig, the only file that reads them: the
/// tests then run again when one of them changes, from any folder.
const contract_files = [_][]const u8{
    "schema.json",
    "golden/manifest.json",
    "golden/lifecycle.jsonl",
    "golden/thumbnail.jsonl",
    "golden/inference.jsonl",
    "golden/errors-shape.jsonl",
    "golden/errors-static.jsonl",
    "golden/bad-request.jsonl",
    "golden/malformed.jsonl",
    "golden/first-request.jsonl",
};

fn addContract(b: *std.Build, mod: *std.Build.Module) void {
    for (contract_files) |name| {
        const file = b.path(b.fmt("../docs/design/protocol/{s}", .{name}));
        mod.addAnonymousImport(name, .{ .root_source_file = file });
    }
}
