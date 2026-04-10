## Why

The InMemory mode was recently added to bbolt (commit c033090) but testing revealed that write performance is unexpectedly worse than the file-based mode. This needs investigation and optimization.

## What Changes

1. **Add benchmark suite** comparing file-based vs in-memory write performance
2. **Identify performance bottlenecks** in InMemory write path
3. **Optimize InMemory write path** if bottlenecks are found:
   - Reduce unnecessary memory allocations
   - Eliminate redundant grow operations
   - Optimize the writeAtInMemory implementation
4. **Verify optimizations** achieve expected performance gains

## Capabilities

### New Capabilities

- `inmemory-bench`: Benchmark suite to measure and compare file vs in-memory write performance
- `inmemory-optimize`: Performance optimizations for the in-memory write path

### Modified Capabilities

<!-- No existing spec requirements are being changed -->

## Impact

- New benchmark code in `db_inmemory_test.go` or `benchmark_test.go`
- Potential modifications to `db.go` (grow, writeAtInMemory functions)
- No API changes
