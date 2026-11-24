// Build script for the worker: Zig, the libvips shim in C, and the prebuilt
// libvips from deps/vips (fetched by `wails3 task worker:deps`). No ONNX
// Runtime yet.
//
//   zig build                                    -> zig-out/bin/rlworker.exe
//   zig build --prefix .. --prefix-exe-dir bin   -> ../bin/rlworker.exe (what the app's build does)
//   zig build test
//
// Written for Zig 0.17.1, the release the plan pins (docs/build.md).
const std = @import("std");

const vips_dll = "deps/vips/bin/libvips-42.dll";

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{
        .default_target = .{ .cpu_arch = .x86_64, .os_tag = .windows, .abi = .gnu },
    });
    const optimize = b.standardOptimizeOption(.{ .preferred_optimize_mode = .ReleaseSafe });

    const exe = b.addExecutable(.{ .name = "rlworker", .root_module = workerModule(b, target, optimize) });
    b.installArtifact(exe);
    // libvips is one DLL and stays a separate file beside the worker (LGPL).
    b.getInstallStep().dependOn(&b.addInstallBinFile(b.path(vips_dll), "libvips-42.dll").step);

    const tests = b.addTest(.{ .root_module = workerModule(b, target, optimize) });
    const run_tests = b.addRunArtifact(tests);
    // Windows looks for a DLL in the working folder: run where libvips is.
    run_tests.setCwd(b.path("deps/vips/bin"));
    const test_step = b.step("test", "Run the unit tests");
    test_step.dependOn(&run_tests.step);
}

/// The worker's sources with the shim, the only code that sees libvips'
/// headers, and the import library of the prebuilt DLL.
fn workerModule(b: *std.Build, target: std.Build.ResolvedTarget, optimize: std.builtin.OptimizeMode) *std.Build.Module {
    const mod = b.createModule(.{
        .root_source_file = b.path("src/main.zig"),
        .target = target,
        .optimize = optimize,
        .link_libc = true,
    });
    mod.addCSourceFile(.{ .file = b.path("src/vips_shim.c"), .flags = &.{"-std=c11"} });
    mod.addIncludePath(b.path("deps/vips/include"));
    mod.addIncludePath(b.path("deps/vips/include/glib-2.0"));
    mod.addIncludePath(b.path("deps/vips/lib/glib-2.0/include"));
    mod.addObjectFile(b.path("deps/vips/lib/libvips.lib"));
    return mod;
}
