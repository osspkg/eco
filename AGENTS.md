# Agent instructions

## Supported platforms

The `eco` project must support Linux, Windows, and macOS.

- Code in `cmd/`, `pkg/`, `modules/`, and `examples/` must compile and work on all three platforms.
- Do not introduce OS-specific behavior without a portable fix or platform-specific files guarded by build tags (`//go:build linux`, `//go:build windows`, `//go:build darwin`) with fallbacks for the other platforms.
- Use cross-platform APIs such as `path/filepath` instead of hardcoded path separators.
- When changing terminal, filesystem, signal, or process behavior, verify the platform-specific code paths and keep a working implementation for each supported OS.
