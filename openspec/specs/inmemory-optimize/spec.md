## ADDED Requirements

### Requirement: In-memory write performance SHALL meet or exceed file mode

After optimization, in-memory mode write performance SHALL be within 10% of file mode performance for equivalent workloads.

#### Scenario: Sequential writes
- **WHEN** writing 100,000 sequential key-value pairs
- **THEN** in-memory mode completes within 10% of file mode time

#### Scenario: Random writes
- **WHEN** writing 100,000 random key-value pairs
- **THEN** in-memory mode completes within 10% of file mode time

### Requirement: No redundant memory allocations during writes

The in-memory write path SHALL NOT perform unnecessary memory allocations beyond what is needed for data growth.

#### Scenario: Growth happens once per allocation
- **WHEN** a transaction allocates and writes new pages
- **THEN** memory growth occurs only in the `grow()` function
- **AND** `writeAtInMemory()` does not trigger additional growth

### Requirement: Optimizations preserve correctness

All optimizations SHALL maintain database correctness and data integrity.

#### Scenario: Data written is data readable
- **WHEN** data is written in in-memory mode
- **THEN** the same data can be read back correctly

#### Scenario: Concurrent writes are serialized correctly
- **WHEN** multiple goroutines write to the same in-memory database
- **THEN** all writes are serialized through the writer lock
- **AND** no data is lost or corrupted

#### Scenario: Database recovers from grow during write
- **WHEN** a write operation triggers database growth
- **THEN** the grow completes atomically
- **AND** all previously written data remains accessible
