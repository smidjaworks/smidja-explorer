// Build script for the worker: Zig, the libvips shim in C, and the prebuilt
// libvips from deps/vips (fetched by `wails3 task worker:deps`). No ONNX
// Runtime yet.
//
//   zig build                                    -> zig-out/bin/rlworker.exe
//   zig build --prefix .. --prefix-exe-dir bin   -> ../bin/rlworker.exe (what the app's build does)
//   zig build test
//
// The plan pins Zig 0.17.1 (docs/build.md). That version builds an executable
// from a module; older ones take the source file directly. Both forms are
// here, chosen at compile time, so the script also runs with an older Zig.
// Only the older form has been run so far (0.14.0-dev).
const std = @import("std");

const module_api = @hasField(std.Build.ExecutableOptions, "root_module");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{
        .default_target = .{ .cpu_arch = .x86_64, .os_tag = .windows, .abi = .gnu },
    });
    const optimize = b.standardOptimizeOption(.{ .preferred_optimize_mode = .ReleaseSafe });
    const root = b.path("src/main.zig");

    const exe = if (module_api)
        b.addExecutable(.{ .name = "rlworker", .root_module = b.createModule(.{
            .root_source_file = root,
            .target = target,
            .optimize = optimize,
            .link_libc = true,
        }) })
    else
        b.addExecutable(.{
            .name = "rlworker",
            .root_source_file = root,
            .target = target,
            .optimize = optimize,
            .link_libc = true,
        });
    addVips(b, exe);
    b.installArtifact(exe);
    // libvips is one DLL and stays a separate file beside the worker (LGPL).
    b.getInstallStep().dependOn(&b.addInstallBinFile(b.path(vips_dll), "libvips-42.dll").step);

    const tests = if (module_api)
        b.addTest(.{ .root_module = b.createModule(.{
            .root_source_file = root,
            .target = target,
            .optimize = optimize,
            .link_libc = true,
        }) })
    else
        b.addTest(.{
            .root_source_file = root,
            .target = target,
            .optimize = optimize,
            .link_libc = true,
        });
    addVips(b, tests);
    const run_tests = b.addRunArtifact(tests);
    run_tests.addPathDir(b.pathFromRoot("deps/vips/bin"));
    const test_step = b.step("test", "Run the unit tests");
    test_step.dependOn(&run_tests.step);
}

const vips_dll = "deps/vips/bin/libvips-42.dll";

/// Compiles the shim, the only code that sees libvips' headers, and links the
/// import library of the prebuilt DLL.
fn addVips(b: *std.Build, step: *std.Build.Step.Compile) void {
    step.addCSourceFile(.{ .file = b.path("src/vips_shim.c"), .flags = &.{"-std=c11"} });
    step.addIncludePath(b.path("deps/vips/include"));
    step.addIncludePath(b.path("deps/vips/include/glib-2.0"));
    step.addIncludePath(b.path("deps/vips/lib/glib-2.0/include"));
    step.addObjectFile(b.path("deps/vips/lib/libvips.lib"));
}
