# Design: bbolt In-Memory Mode

## Overview

通过在 `Options` 中新增 `InMemory bool` 字段，启用后改变 bbolt 的数据存储路径：不再依赖 mmap 到文件，而是使用 Go 原生 slice。核心思想是**用 slice 替代 mmap，用内存分配替代文件操作**。

## Architecture Comparison

### Disk Mode (Current)

```
┌─────────────────────────────────────────────────────────────┐
│                        DB Struct                             │
├─────────────────────────────────────────────────────────────┤
│  file *os.File        ← 磁盘文件句柄                         │
│  data *[MaxMapSize]byte ← mmap 指向磁盘文件                   │
│  ops.writeAt           ← file.WriteAt (写磁盘)              │
│  datasz int            ← mmap 区域大小                       │
│  pageSize int          ← 页大小 (通常 4KB)                   │
│  freelist fl.Interface ← 空闲页链表 (需持久化)                │
│  meta0, meta1          ← 两个 meta 页 (用于 crash recovery) │
└─────────────────────────────────────────────────────────────┘

事务提交路径:
  rebalance() → spill() → commitFreelist() → grow() → write() → fdatasync() → writeMeta() → fdatasync()
       │           │            │              │         │            │              │            │
       ▼           ▼            ▼              ▼         ▼            ▼              ▼            ▼
   B+tree      分配页       写 freelist    Truncate   写脏页到    Sync 到磁盘    写 meta     Sync 到磁盘
   节点操作      页          页到磁盘       文件+sync   磁盘                      页到磁盘     (除非 NoSync)
```

### In-Memory Mode (New)

```
┌─────────────────────────────────────────────────────────────┐
│                        DB Struct                             │
├─────────────────────────────────────────────────────────────┤
│  data []byte           ← 动态增长的 byte slice（替代 mmap）  │
│  ops.writeAt           ← 写入 db.data（内存拷贝，无磁盘）    │
│  datasz int            ← slice 长度                         │
│  pageSize int          ← 页大小                             │
│  freelist fl.Interface ← 空闲页链表（仅内存，无需持久化）     │
│  meta0, meta1          ← 两个 meta 页（仅内存，恢复无关）    │
│  inMemory bool         ← true 表示 in-memory 模式          │
└─────────────────────────────────────────────────────────────┘

事务提交路径:
  rebalance() → spill() → [skip freelist persist] → [grow slice] → write() → [skip fdatasync] → writeMeta() → [skip fdatasync]
```

## Key Changes

### 1. `Options` 新增字段

```go
// db.go
type Options struct {
    // ... existing fields ...

    // InMemory enables pure in-memory mode. When true:
    // - No file is created or opened
    // - Data is stored in a Go byte slice instead of mmap
    // - No fdatasync/fsync operations occur
    // - No file locking (flock) is performed
    // - File growth uses slice append instead of truncate
    InMemory bool
}
```

### 2. `DB` 结构体新增字段

```go
type DB struct {
    // ... existing fields ...

    // inMemory indicates whether this DB is running in in-memory mode.
    // When true, all file operations are bypassed.
    inMemory bool
}
```

### 3. `Open()` 流程变化

```go
// db.go:Open()
func Open(path string, mode os.FileMode, options *Options) (*DB, error) {
    // ... setup code ...

    if options.InMemory {
        // 跳过文件操作
        db.inMemory = true
        db.ops.writeAt = db.writeAtInMemory  // 写入 slice
        db.pageSize = options.PageSize
        if db.pageSize == 0 {
            db.pageSize = common.DefaultPageSize
        }
        // 初始化内存 slice
        db.data = make([]byte, db.pageSize*2)  // 初始两页：meta0 + meta1
        db.datasz = len(db.data)
        db.meta0 = db.page(0).Meta()
        db.meta1 = db.page(1).Meta()
        // 初始化 meta 页
        db.meta0.Validate() // 确保 meta 页有效（in-memory 下新建无需校验）
    } else {
        // 现有磁盘逻辑保持不变
        if db.file, err = db.openFile(path, flag, mode); err != nil {
            return nil, err
        }
        // ... flock, mmap, init 等 ...
    }
}
```

### 4. `writeAt` 替换为内存拷贝

```go
// db.go
func (db *DB) writeAtInMemory(b []byte, off int64) (n int, err error) {
    // 确保 slice 足够长
    required := int(off) + len(b)
    if required > db.datasz {
        // 动态扩展 slice（以 pageSize 为单位）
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

### 5. `Tx.Commit()` 流程变化

在 `tx.go` 的 `Commit()` 中，in-memory 模式下跳过：

- `fdatasync()` 调用（第 568 行附近）
- `writeMeta()` 中的 `fdatasync()`（第 595 行附近）

```go
// tx.go:Commit()
func (tx *Tx) Commit() error {
    // ... rebalance, spill, freelist commit ...

    if !tx.db.NoSync && !common.IgnoreNoSync && !tx.db.inMemory {
        if err := fdatasync(tx.db); err != nil {
            return err
        }
    }

    // ... writeMeta ...
    if err := tx.writeMeta(); err != nil {
        return err
    }

    if !tx.db.NoSync && !common.IgnoreNoSync && !tx.db.inMemory {
        if err := fdatasync(tx.db); err != nil {
            return err
        }
    }
    return nil
}
```

### 6. `DB.grow()` 流程变化

```go
// db.go:grow()
func (db *DB) grow(sz int) error {
    if db.inMemory {
        // 内存模式下：直接扩展 slice
        if sz > db.datasz {
            newData := make([]byte, sz)
            copy(newData, db.data)
            db.data = newData
            db.datasz = sz
        }
        return nil
    }
    // 现有磁盘逻辑保持不变
    // ...
}
```

### 7. `DB.Close()` 流程变化

```go
// db.go:Close()
func (db *DB) Close() error {
    if db.inMemory {
        // 无需 munmap，只需清空 slice
        db.data = nil
        db.datasz = 0
        db.opened = false
        return nil
    }
    // 现有磁盘逻辑 ...
}
```

### 8. `DB.mmap()` 和 `DB.munmap()` 条件化

```go
// db.go:mmap()
func (db *DB) mmap(minsz int) error {
    if db.inMemory {
        return nil // in-memory 模式下无需 mmap
    }
    // 现有 mmap 逻辑 ...
}

// db.go:munmap()
func (db *DB) munmap() error {
    if db.inMemory {
        return nil
    }
    // 现有 munmap 逻辑 ...
}
```

### 9. `flock` 跳过

在 `Open()` 中，跳过文件锁逻辑：

```go
// db.go:Open()
if !options.InMemory {
    if err = flock(db, !db.readOnly, options.Timeout); err != nil {
        return nil, err
    }
}
```

## 文件修改清单

| 文件 | 修改内容 |
|------|---------|
| `db.go` | `Options` 新增 `InMemory`；`DB` 新增 `inMemory`；`Open()` 条件分支；`writeAtInMemory()` 新增；`grow()` / `mmap()` / `munmap()` / `Close()` 增加 in-memory 分支 |
| `tx.go` | `Commit()` 中 `fdatasync` 条件增加 `!db.inMemory` |
| `bolt_unix.go` | `mmap()` / `munmap()` 无需修改（因为 in-memory 模式下不会调用） |
| `bolt_windows.go` | 同上 |
| `db_test.go` | 新增 in-memory 模式测试用例 |
| `tx_test.go` | 可选：in-memory 事务行为测试 |

## 测试策略

### 新增测试用例

```go
// db_test.go
func TestDB_Open_InMemory(t *testing.T) {
    db, err := Open("", 0600, &Options{InMemory: true})
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    // 验证 path 为空或特殊值
    if db.Path() != "" {
        t.Errorf("expected empty path, got %q", db.Path())
    }

    // 基本读写
    err = db.Update(func(tx *Tx) error {
        b, _ := tx.CreateBucket([]byte("test"))
        return b.Put([]byte("key"), []byte("value"))
    })
    if err != nil {
        t.Fatal(err)
    }

    err = db.View(func(tx *Tx) error {
        b := tx.Bucket([]byte("test"))
        v := b.Get([]byte("key"))
        if string(v) != "value" {
            t.Errorf("expected 'value', got %q", string(v))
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

    // 验证文件未被创建
    if _, err := os.Stat(path); !os.IsNotExist(err) {
        t.Errorf("expected no file at %s, got %v", path, err)
    }
}
```

### 现有测试兼容性

所有现有测试应能正常运行，因为 in-memory 模式是**纯新增 flag，不影响默认行为**。

## 边界情况处理

| 场景 | 处理方式 |
|------|---------|
| `InMemory: true` + `ReadOnly: true` | 允许，内存数据库只读模式 |
| `InMemory: true` + `NoSync: true` | 冗余但无害 |
| `InMemory: true` + `path` 非空 | path 被忽略，log 中可注明 |
| 内存不足 | Go runtime panic，非本需求范畴 |
| `DB.Size()` | 返回 `int64(tx.meta.Pgid()) * int64(db.pageSize)`，与磁盘模式一致 |
| 并发读写 | `rwlock` / `metalock` 机制不变 |
| `Batch()` | 行为不变 |
| `Cursor` | 行为不变 |
| `Bucket` 嵌套 | 行为不变 |

## 性能预期

| 操作 | 磁盘模式 | In-Memory 模式 | 改善 |
|------|---------|--------------|------|
| 写入 + Commit | writeAt + fdatasync | 内存拷贝 | ~10-100x |
| 读取 | mmap read | slice read | 相近（mmap 本身很快） |
| 数据库打开 | open + flock + mmap | 仅内存分配 | ~5x |
| 数据库关闭 | munmap + close + 解锁 | 置空 slice | ~5x |
