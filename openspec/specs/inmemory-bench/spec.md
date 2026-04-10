## ADDED Requirements

### Requirement: Benchmark shall compare file and in-memory write performance

The benchmark suite SHALL provide clear, measurable comparison of write performance between file-based and in-memory database modes.

#### Scenario: Sequential write performance comparison
- **WHEN** benchmark runs sequential write test
- **THEN** it reports ops/sec for both file and in-memory modes
- **AND** the report shows which mode is faster and by what percentage

#### Scenario: Random write performance comparison
- **WHEN** benchmark runs random write test
- **THEN** it reports ops/sec for both file and in-memory modes
- **AND** the report shows which mode is faster and by what percentage

#### Scenario: Batch write performance comparison
- **WHEN** benchmark runs batch write test
- **THEN** it reports ops/sec for both file and in-memory modes
- **AND** the report shows which mode is faster and by what percentage

### Requirement: Benchmark shall identify performance bottlenecks

The benchmark suite SHALL help identify where time is spent in the write path.

#### Scenario: CPU profiling data
- **WHEN** benchmark runs with `-cpuprofile`
- **THEN** it generates a profile file usable by `go tool pprof`
- **AND** the top functions clearly show where CPU time is spent

#### Scenario: Memory allocation profiling
- **WHEN** benchmark runs with `-benchmem`
- **THEN** it reports allocs/op for both modes
- **AND** the comparison reveals memory allocation differences
