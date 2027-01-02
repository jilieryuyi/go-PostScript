# Increment 2383 — 共享非法 Write count 保留 Pushback 后的 Data-bearing EOF

## 背景

共享 ReadWrite File 的非法 writer count 路径已有测试覆盖普通 pushback 与 EOF，但尚未直接覆盖底层 Reader 返回 data+EOF、File 将 EOF 延迟、随后 UnreadByte，再遭遇非法 Write count 的状态交叉。

## 实施

- 扩展既有 `sharedInvalidCountWithPendingEndpoint` fixture，增加 `eofWithData` 开关，默认行为不变。
- 在现有 object 测试分组中新增子测试，验证非法 Write count 不会清除 pushback 和延迟 data-bearing EOF。
- 验证 pushback 字节仍先被读取，随后交付延迟 EOF；EOF 标记清理且文件保持开放。
- 未修改生产代码，未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`e411dd2a272bebc0b1672773a6b6aff9f49da383`
- 整理：`ab467e481177da14e78552c9a065af75dd0b4ea6`
- 计划提交：15a918318ed5ea13ca6a95f40a38025e04a026b0
