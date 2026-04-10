## ADDED Requirements

### Requirement: In-Memory Mode
When `Options.InMemory` is set to `true`, the database SHALL operate entirely in memory without creating, writing, or modifying any files on disk.

#### Scenario: Open database in pure in-memory mode
- **WHEN** user calls `bbolt.Open("", 0600, &bbolt.Options{InMemory: true})`
- **THEN** no file is created at any path
- **AND** the database is fully functional in memory

#### Scenario: Data resides in Go slice
- **WHEN** `InMemory` is `true`
- **THEN** data SHALL be stored in a Go slice rather than memory-mapped file
- **AND** no `mmap` system call is made

#### Scenario: No file operations occur
- **WHEN** `InMemory` is `true`
- **THEN** no `fdatasync` or `fsync` operations are executed
- **AND** no `flock` file locking is performed
- **AND** no `truncate` operations occur for file growth

### Requirement: Backward Compatibility
The `InMemory` option SHALL be orthogonal to existing disk-based mode. Existing code using `bbolt.Open(path, perm, nil)` SHALL continue to work unchanged.

#### Scenario: Disk mode unchanged
- **WHEN** `InMemory` is `false` or unset
- **THEN** bbolt SHALL behave exactly as before with mmap-based disk storage

#### Scenario: Existing API calls work
- **WHEN** user calls `bbolt.Open("/path/to/db", 0600, nil)`
- **THEN** the database file is created and mmap is used as before
- **AND** all sync, lock, and growth operations function normally

### Requirement: Transaction Semantics Preserved
All transaction types (read-only, read-write, batch) SHALL behave identically in in-memory mode.

#### Scenario: Read transaction in memory mode
- **WHEN** a read-only transaction is opened in `InMemory` mode
- **THEN** the transaction can read all committed data from the in-memory store

#### Scenario: Write transaction in memory mode
- **WHEN** a read-write transaction is opened in `InMemory` mode
- **THEN** writes are immediately visible to subsequent read transactions
- **AND** data is stored in the in-memory Go slice

#### Scenario: Batch operations in memory mode
- **WHEN** `DB.Batch()` is called in `InMemory` mode
- **THEN** the batched operations are applied atomically
- **AND** all usual batch semantics are preserved

### Requirement: Cursor Operations in Memory Mode
Cursors SHALL function identically in in-memory mode, traversing the in-memory data structure.

#### Scenario: Cursor traversal in memory mode
- **WHEN** a cursor is created from a read transaction in `InMemory` mode
- **THEN** `Cursor.First()`, `Cursor.Last()`, `Cursor.Next()`, `Cursor.Prev()` work correctly
- **AND** `Cursor.Seek()` returns the correct key-value pair

### Requirement: No File Path Dependency
In in-memory mode, the path parameter to `Open()` SHALL be ignored.

#### Scenario: Path ignored in in-memory mode
- **WHEN** `bbolt.Open("/ignored/path", 0600, &bbolt.Options{InMemory: true})` is called
- **THEN** the path is ignored and no file is created at that location
- **AND** the database opens successfully with an empty in-memory store
