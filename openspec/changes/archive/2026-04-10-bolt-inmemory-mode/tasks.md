# Tasks: bbolt In-Memory Mode Implementation

## Task Checklist

- [x] **T1**: Add `InMemory` field to `Options` struct
- [x] **T2**: Add `inMemory` field to `DB` struct
- [x] **T3**: Implement `writeAtInMemory` method on `DB`
- [x] **T4**: Modify `Open()` to support in-memory initialization
- [x] **T5**: Implement in-memory meta page initialization
- [x] **T6**: Modify `Tx.Commit()` to skip fdatasync in in-memory mode
- [x] **T7**: Modify `DB.grow()` for in-memory slice expansion
- [x] **T8**: Modify `DB.Close()` for in-memory cleanup
- [x] **T9**: Conditionally skip mmap/munmap in in-memory mode
- [x] **T10**: Add basic in-memory open/read/write tests
- [x] **T11**: Add in-memory Batch test
- [x] **T12**: Add in-memory Cursor test
- [x] **T13**: Add in-memory nested Bucket test
- [x] **T14**: Add in-memory large data / grow test
- [x] **T15**: Run all tests with race detector

## Implementation Notes

### Bug Fix: Stale Meta Page Pointers (2026-04-10)

The `db.meta()` function was returning cached pointers `db.meta0` and `db.meta1` that were set during `openInMemory()`. After `grow()` reallocates `db.data` to a larger buffer, these cached pointers become stale (pointing to the old buffer).

**Fix**: Modified `db.meta()` to always read meta pages directly from `db.data` via `db.page(0).Meta()` and `db.page(1).Meta()` instead of using cached pointers. This ensures meta pages are always read from the current `db.data` buffer.

## Prerequisites

- Go 1.21+
- bbolt local clone, all existing tests pass
- Familiar with bbolt architecture (see `db.go`, `tx.go`, `bolt_unix.go`)

---

## T1: Add `InMemory` field to `Options` struct

**File**: `db.go`

In the `Options` struct, add:
```go
// InMemory enables pure in-memory mode. When true:
// - No file is created or opened
// - Data is stored in a Go byte slice instead of mmap
// - No fdatasync/fsync operations occur
// - No file locking (flock) is performed
InMemory bool
```

**Verify**: Compilation passes.

---

## T2: Add `inMemory` field to `DB` struct

**File**: `db.go`

In the `DB` struct, add:
```go
// inMemory indicates whether this DB is running in in-memory mode.
inMemory bool
```

**Verify**: Compilation passes.

---

## T3: Implement `writeAtInMemory` method on `DB`

**File**: `db.go`

```go
// writeAtInMemory writes b to the in-memory data slice at offset off.
// This replaces file.WriteAt in in-memory mode.
func (db *DB) writeAtInMemory(b []byte, off int64) (n int, err error) {
    required := int(off) + len(b)
    if required > db.datasz {
        // Grow in pageSize increments
        newSize := ((required / db.pageSize) + 1) * db.pageSize
        newData := make([]byte, newSize)
        copy(newData, db.data)
        db.data = newData
        db.datasz = newSize
    }
    copy(db.data[off:], b)
    return len(b), nil
}
```

**Verify**: Compile and optionally write a unit test verifying slice expansion logic.

---

## T4: Modify `Open()` to support in-memory initialization

**File**: `db.go`

In the `Open()` function, after `db` is initialized but before file operations begin, add a branch on `options.InMemory`:

1. Set `db.inMemory = options.InMemory`
2. Set `db.ops.writeAt` to `db.writeAtInMemory` (in-memory) or `db.file.WriteAt` (disk)
3. In-memory: skip `db.openFile()` call
4. In-memory: skip `flock()` call
5. In-memory: skip `db.file.Stat()` existence check
6. In-memory: skip `db.init()` call (implement fresh meta init in T5)
7. In-memory: skip `db.mmap()` call
8. In-memory: skip `db.PreLoadFreelist` and `loadFreelist()`
9. In-memory: skip the `!db.NoFreelistSync && !db.hasSyncedFreelist()` flush logic

The disk path remains unchanged.

**Verify**: `Open("", 0600, &Options{InMemory: true})` returns non-nil db with nil err.

---

## T5: Implement in-memory meta page initialization

**File**: `db.go`

In in-memory mode, after the in-memory data slice is allocated:

1. Allocate `make([]byte, db.pageSize*2)` as `db.data`
2. Set `db.datasz = db.pageSize * 2`
3. Set `db.meta0 = db.page(0).Meta()` and `db.meta1 = db.page(1).Meta()`
4. Initialize both meta pages similarly to `init()`:
   - Set `p->id = 0` and `p->id = 1` for the two pages
   - Set `p->flags = common.MetaPageFlag` for both
   - Set `p->pageSize = db.pageSize`
   - Set `p->version = common.PageMetaVersion`
   - Set `p->txid = 0` for both meta pages
   - Set `p->pgid = 2` (high water mark after meta pages)
   - Set root bucket pointers to `common.PgidNoFreelist` and empty bucket
5. Validate both meta pages (they should be valid for fresh init)

**Verify**: `db.View()` can read an empty root bucket without error.

---

## T6: Modify `Tx.Commit()` to skip fdatasync in in-memory mode

**File**: `tx.go`

In `tx.write()`, add `!tx.db.inMemory` to the fdatasync guard:
```go
if !tx.db.NoSync && !common.IgnoreNoSync && !tx.db.inMemory {
    if err := fdatasync(tx.db); err != nil {
        return err
    }
}
```

In `tx.writeMeta()`, add the same condition around the fdatasync call.

**Verify**: In-memory mode commit completes without any fdatasync call (can be verified via logging or mock).

---

## T7: Modify `DB.grow()` for in-memory slice expansion

**File**: `db.go`

In `DB.grow()`, add an early return for in-memory mode:
```go
func (db *DB) grow(sz int) error {
    if db.inMemory {
        if sz > db.datasz {
            newData := make([]byte, sz)
            copy(newData, db.data)
            db.data = newData
            db.datasz = sz
        }
        return nil
    }
    // existing disk grow logic ...
}
```

**Verify**: Writing large amounts of data causes the in-memory slice to expand correctly.

---

## T8: Modify `DB.Close()` for in-memory cleanup

**File**: `db.go`

In `DB.Close()`, add an early branch:
```go
func (db *DB) Close() error {
    if db.inMemory {
        db.invalidate()
        db.opened = false
        return nil
    }
    // existing close logic ...
}
```

`invalidate()` already exists and clears `dataref`, `data`, `datasz`, `meta0`, `meta1`.

**Verify**: Closing an in-memory database does not panic and leaves no file on disk.

---

## T9: Conditionally skip mmap/munmap in in-memory mode

**File**: `db.go`

Ensure that in in-memory mode:
- `Open()` does not call `db.mmap()`
- `Close()` does not call `db.munmap()`

These should already be handled by the `db.inMemory` checks added in T4 and T8.

**Verify**: No mmap/munmap syscalls occur when using in-memory mode.

---

## T10: Add basic in-memory open/read/write tests

**File**: `db_test.go`

```go
func TestDB_Open_InMemory(t *testing.T) {
    db, err := Open("", 0600, &Options{InMemory: true})
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    // Basic read/write
    err = db.Update(func(tx *Tx) error {
        b, err := tx.CreateBucket([]byte("test"))
        if err != nil {
            return err
        }
        return b.Put([]byte("key"), []byte("value"))
    })
    if err != nil {
        t.Fatal(err)
    }

    err = db.View(func(tx *Tx) error {
        b := tx.Bucket([]byte("test"))
        v := b.Get([]byte("key"))
        if string(v) != "value" {
            return fmt.Errorf("expected 'value', got %q", string(v))
        }
        return nil
    })
    if err != nil {
        t.Fatal(err)
    }
}

func TestDB_InMemory_NoFileCreated(t *testing.T) {
    tmpDir := t.TempDir()
    path := filepath.Join(tmpDir, "should-not-exist.db")

    db, err := Open(path, 0600, &Options{InMemory: true})
    if err != nil {
        t.Fatal(err)
    }
    db.Close()

    if _, err := os.Stat(path); !os.IsNotExist(err) {
        t.Errorf("expected no file at %s, got %v", path, err)
    }
}
```

---

## T11: Add in-memory Batch test

**File**: `db_test.go`

```go
func TestDB_InMemory_Batch(t *testing.T) {
    db, err := Open("", 0600, &Options{InMemory: true})
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    err = db.Batch(func(tx *Tx) error {
        b, err := tx.CreateBucket([]byte("test"))
        if err != nil {
            return err
        }
        return b.Put([]byte("key"), []byte("value"))
    })
    if err != nil {
        t.Fatal(err)
    }

    err = db.View(func(tx *Tx) error {
        b := tx.Bucket([]byte("test"))
        v := b.Get([]byte("key"))
        if string(v) != "value" {
            return fmt.Errorf("expected 'value', got %q", string(v))
        }
        return nil
    })
    if err != nil {
        t.Fatal(err)
    }
}
```

---

## T12: Add in-memory Cursor test

**File**: `db_test.go`

Test cursor traversal through multiple keys in an in-memory bucket.

---

## T13: Add in-memory nested Bucket test

**File**: `db_test.go`

```go
func TestDB_InMemory_NestedBucket(t *testing.T) {
    db, err := Open("", 0600, &Options{InMemory: true})
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    err = db.Update(func(tx *Tx) error {
        b, err := tx.CreateBucket([]byte("parent"))
        if err != nil {
            return err
        }
        nb, err := b.CreateBucket([]byte("child"))
        if err != nil {
            return err
        }
        return nb.Put([]byte("key"), []byte("value"))
    })
    if err != nil {
        t.Fatal(err)
    }

    err = db.View(func(tx *Tx) error {
        b := tx.Bucket([]byte("parent"))
        nb := b.Bucket([]byte("child"))
        v := nb.Get([]byte("key"))
        if string(v) != "value" {
            return fmt.Errorf("expected 'value', got %q", string(v))
        }
        return nil
    })
    if err != nil {
        t.Fatal(err)
    }
}
```

---

## T14: Add in-memory large data / grow test

**File**: `db_test.go`

Write enough data to force the internal slice to grow beyond its initial `pageSize*2` allocation. Verify data integrity after multiple page-size boundary crossings.

---

## T15: Run all tests with race detector

```bash
go test -race ./...
```

Ensure all existing tests pass and no race conditions are introduced.

---

## Task Dependency Graph

```
T1 ─┐
T2 ─┤
T3 ─┴── T4 ── T5 ── T6 ── T7 ── T8 ── T9 ─┬── T10 ─┬── T11 ─┬── T13 ─┬── T15
                                             └────────┘        └────────┘
                                                        └── T12 ────────┘
                                                        └── T14 ────────┘
```

## Acceptance Criteria

1. `go test -race ./...` all tests pass
2. New in-memory tests all pass
3. Disk mode behavior unchanged from before
4. `Open("", 0600, &Options{InMemory: true})` can read and write data normally
5. Confirmed no file is created in in-memory mode
