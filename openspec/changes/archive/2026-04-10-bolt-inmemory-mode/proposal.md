# Proposal: bbolt In-Memory Mode

## Summary

为 bbolt 添加一个纯内存（In-Memory Only）运行模式。在这种模式下，数据库的所有数据仅存储在内存中，不创建、不写入任何文件。适用于不需要持久化、追求极致内存性能的用例。

## Motivation

当前 bbolt 是一个基于 mmap 的磁盘数据库，即使使用 `NoSync`、`NoGrowSync` 等优化选项，数据最终仍会写入磁盘。对于以下场景，磁盘持久化是不必要的：

- **临时缓存**：作为进程内缓存使用，进程退出即丢弃
- **测试环境**：单元测试、集成测试中不想产生临时文件
- **高性能内存数据库**：数据量可完全放入内存，追求最低延迟
- **只读数据集**：内存中存放静态参考数据，无需持久化

现有的 `NoSync` 等选项可以减少 I/O，但无法消除文件操作（文件创建、mmap、文件增长）。

## Goals

1. 新增 `InMemory bool` 选项，启用后：
   - 不创建任何文件（path 参数被忽略）
   - 不使用 mmap，直接使用 Go slice 存储数据
   - 不执行任何 fdatasync/fsync 操作
   - 不执行 flock 文件锁
   - 不执行 truncate 文件增长
2. 对现有磁盘模式**零影响**，两个模式完全正交
3. API 保持向后兼容：`Open()` 调用方式不变
4. 事务语义保持不变：read/write transactions, batch, cursor 等行为一致

## Non-Goals

- 不实现进程间共享（已有 flock 机制，但 in-memory 天然单进程）
- 不实现崩溃恢复（in-memory 模式本来就不保证持久化）
- 不实现数据导出/导入（已有 `Tx.WriteTo()` 可用于此目的）

## Alternatives Considered

### 方案 A：在现有 `Open()` 上扩展 `Options.InMemory`

```go
db, err := bbolt.Open("", 0600, &bbolt.Options{InMemory: true})
```

**优点**：单一入口，API 简洁
**缺点**：path 参数语义不清（被忽略但仍需传递）

### 方案 B：新增 `OpenInMemory()` 构造函数

```go
db, err := bbolt.OpenInMemory()
```

**优点**：语义清晰，参数无歧义
**缺点**：多一个 API，增加维护成本

### 方案 C：使用特殊路径标识

```go
db, err := bbolt.Open(":memory:", 0600, nil)
```

类似 SQLite 的 `:memory:`。**问题**：需要修改 path 判断逻辑，侵入性强。

**选择**：采用 **方案 A**，因为：
1. 对现有用户影响最小（只需加一个 flag）
2. 实现简单，无需新增 API
3. bbolt 已有 `ReadOnly`、`NoSync` 等 flag 的先例

## Impact

- **兼容性**：向后兼容，现有代码无需修改
- **性能**：写操作更快（无磁盘 I/O），但重启后数据丢失
- **测试**：测试用例可以完全不依赖临时文件
- **代码复杂度**：需要通过 flag 区分两条数据路径（磁盘 vs 内存）
