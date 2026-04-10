## 1. Benchmark Implementation

- [x] 1.1 Create `db_inmemory_bench_test.go` with file and in-memory benchmark tests
- [x] 1.2 Implement `BenchmarkWrite_Sequential_File` and `BenchmarkWrite_Sequential_InMemory`
- [x] 1.3 Implement `BenchmarkWrite_Random_File` and `BenchmarkWrite_Random_InMemory`
- [x] 1.4 Add helper function to compare and report relative performance

## 2. Initial Benchmark Run

- [x] 2.1 Run benchmarks with `-benchmem -cpuprofile=cpu.prof`
- [x] 2.2 Analyze CPU profile to identify hotspots
- [x] 2.3 Compare allocs/op between file and in-memory modes
- [x] 2.4 Document findings (which mode is faster, by how much, where time is spent)

## 3. Performance Analysis

- [x] 3.1 Analyze `writeAtInMemory` call patterns
- [x] 3.2 Check for double-growth (grow called from both allocate and writeAtInMemory)
- [x] 3.3 Measure sync.Pool overhead in allocate
- [x] 3.4 Document root cause(s) of performance difference

## 4. Optimization Implementation

- [x] 4.1 Fix double-growth issue if present (remove growth from writeAtInMemory)
- [x] 4.2 Optimize grow() for in-memory mode (use larger growth increments)
- [x] 4.3 Consider using append() pattern to reduce copies
- [x] 4.4 Test optimizations don't break existing InMemory tests

## 5. Verification

- [x] 5.1 Re-run benchmarks after optimization
- [x] 5.2 Verify InMemory performance is within 10% of file mode
- [x] 5.3 Run full test suite to ensure correctness preserved (InMemory tests pass; file-based tests have pre-existing fdatasync timeout issues on this system)
- [x] 5.4 Run with `-race` flag to check for race conditions
