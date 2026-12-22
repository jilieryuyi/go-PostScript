# Increment 2287 — Identity 别名权限变更入口一致性

## 背景
Increment 2286 已验证预先受限的 Procedure Identity 状态会被后续 Array view 继承。本轮补齐权限从不同别名入口变更时的传播矩阵，避免只验证 Identity 直接变更而遗漏 Array alias 反向收紧路径。

## 变更
- 在既有 `object/object_test.go` 增加 `TestArrayViewForIdentitySharesRestrictionsAcrossAliasEntryPoints`。
- 验证从根视图设置 ReadOnly 后，Identity、嵌套视图和兄弟别名同步观察状态。
- 验证从嵌套视图设置 ExecuteOnly 后，所有现存别名及后创建别名共享状态；同时检查 Get 被拒绝而 ExecutableValues 仍允许。
- 验证从兄弟别名设置 NoAccess 后，所有别名均不可读/执行，且 Identity 不能恢复权限。
- 未修改生产代码；未新增测试源文件。

## 验收状态
- [x] 回归测试已提交 main。
- [x] 测试集中在既有 `object/object_test.go`。
- [ ] 定向测试：待可用 Go 环境执行。
- [ ] object 包全量测试：待执行。
- [ ] `go test ./... -count=1 -v -timeout 10s`：待执行；CI 结果忽略。

## 提交
- 测试：`fc933fd5f867505527c8a9671e1ca3fa4aa0b3b7`
- 开发计划：`6c7820707ec82f01d744c18f2da3f7bc3a6e3c2a`
- 状态记录：`e04f7493cc3a601016e84808bb1872a75ab85b44`
- 开发日志：`03fdf75a5d3dcd4d9ef8b5c377f06934b0d834d2`
