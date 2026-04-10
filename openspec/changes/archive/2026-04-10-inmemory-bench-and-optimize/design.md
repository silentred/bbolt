## Context

The InMemory mode (commit c033090) was implemented to avoid file I/O by storing data in Go slices instead of using mmap to a file. However, preliminary testing shows write performance is unexpectedly worse than file-based mode.

### Current Architecture

```
File Mode:
  writeAt → file.WriteAt → OS page cache → disk (async)
  Plus: fdatasync on commit

InMemory Mode:
  writeAt → writeAtInMemory → make + copy + copy → db.data slice
  Plus: NO fdatasync (skipped)
```

### Known Code Paths

**db.go key functions:**
- `openInMemory()` (line 1280): Sets up initial buffer, sets `ops.writeAt = writeAtInMemory`
- `writeAtInMemory()` (line 1346): Writes to slice, triggers grow if needed
- `grow()` (line 1217): Handles both file and in-memory growth
- `allocate()` (line 1172): Calls `grow()` then returns page

**Potential Issues Identified:**
1. Double growth: `allocate()` calls `grow()`, then `write()` calls `writeAtInMemory()` which may also grow
2. Unnecessary memory copying during growth
3. `sync.Pool` overhead in `allocate()`

## Goals / Non-Goals

**Goals:**
- Create reliable benchmark to measure file vs in-memory write performance
- Identify exact bottleneck(s) causing slower in-memory writes
- Optimize in-memory write path to match or exceed file mode performance

**Non-Goals:**
- Modifying the file-based mode implementation
- Changing the bbolt API or transaction semantics
- Adding new features beyond performance optimization

## Decisions

### 1. Benchmark Strategy

**Decision**: Create focused Go benchmark tests comparing file and in-memory modes.

**Rationale**: Using `testing.B` benchmarks allows:
- Precise measurement with `b.ReportMetric()`
- Easy comparison with `-benchmem` flag
- Profiling with `-cpuprofile` and `-memprofile`

**Alternatives Considered:**
- CLI-based bench command: Already exists but mixes setup/teardown overhead
- External benchmarking tool: Adds dependencies, harder to reproduce

### 2. InMemory Write Optimization Approach

**Decision**: First benchmark to identify hotspots, then optimize.

**Rationale**: Premature optimization without data leads to wasted effort.

**Optimization candidates** (pending benchmark confirmation):
1. **Eliminate double growth**: Remove growth from `writeAtInMemory`, rely on `allocate()` → `grow()`
2. **Reduce copy operations**: In `grow()`, use `append()` pattern or pre-allocate
3. **Batch growth**: Grow by larger increments instead of page-by-page

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Optimization doesn't help | Benchmark first, don't guess |
| Fixing in-memory breaks file mode | Test both modes after changes |
| Performance variance in measurements | Run multiple iterations, use stable hardware |
