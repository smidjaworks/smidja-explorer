// Build script for the worker base: no libvips and no ONNX Runtime yet.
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
    b.installArtifact(exe);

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
    const test_step = b.step("test", "Run the unit tests");
    test_step.dependOn(&b.addRunArtifact(tests).step);
}
