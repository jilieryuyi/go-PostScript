# Increment 2296 — 空的嵌套 Procedure Identity Array view 权限域

## 目标
补齐零长度边界下 Identity-backed Array view 的访问状态继承覆盖。普通 Array 切片仍保持独立访问快照；Procedure Identity view 的任意后代（包括空区间）必须继续共享 Identity 访问状态。

## 实施
- 在现有 `object/object_test.go` 增加一个分组测试，不新增测试文件。
- 从 Identity-backed root 创建零长度 child 和 grandchild，验证从最深层收紧到 NoAccess 会传播到 Identity 与所有祖先视图。
- 在相同 backing storage 上创建 standalone Array 及对应空视图，验证其访问状态与 Identity 域隔离。
- 从 standalone 空孙视图收紧权限，反向验证不影响 Identity 域。
- 保留共享 backing storage 与访问状态域相互独立的语义。

## 状态
- [x] 回归测试已提交 main：`ad06beffc83de155535382a8008f862122fd5a24`。
- [ ] 定向测试：`go test ./object -run TestEmptyNestedIdentityArrayViewsRetainSharedAccessScope -count=1 -v`，待本地执行。
- [ ] Object 包全量测试及 `go test ./... -count=1 -v -timeout 10s`，待本地执行。
- [x] 未新增测试文件；复用 `object/object_test.go`。
- [x] 忽略 CI 结果。
- 状态：测试代码已提交；当前执行环境没有仓库工作区，未运行 Go 测试，不宣称通过。
