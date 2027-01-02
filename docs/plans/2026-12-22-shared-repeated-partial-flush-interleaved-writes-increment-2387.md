# Increment 2387 — 连续部分 Flush 失败与交错追加写入保持顺序

## 背景

既有共享 endpoint 测试覆盖一次部分 Flush 失败后追加新数据，再成功重试；但没有覆盖连续多次部分 Flush 失败、每次失败后均追加数据的组合。

## 实施

- 复用 `sharedFlushAppendStream`，初始 staged 数据为 `old`。
- 首次 Flush 发布 `o` 并失败，追加 `!` 后 staged 为 `ld!`。
- 第二次 Flush 发布 `l` 并失败，追加 `?` 后 staged 为 `d!?`。
- 最终成功 Flush，验证底层读取历史严格为 `old!?`，无重复发布或顺序错乱。
- 验证最终 Flush EOF 稳定且文件仍开放。
- 仅修改既有 `object/object_test.go`，未修改生产代码、未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`9dca3a18931c65d35b0a4c36e094edd528564095`。
- 计划提交：`1d5f80824a8e4a865e4a8de7c5b3f95762b78b40`。