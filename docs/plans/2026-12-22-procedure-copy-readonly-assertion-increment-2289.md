# Increment 2289 — Procedure Object 复制测试 ReadOnly 断言修正

## 问题
`TestProcedureObjectCopiesPreserveIdentityAccessState` 的失败信息指向 ReadOnly copied view 的读取断言。PostScript 权限语义为 ReadOnly 可读、不可写；ExecuteOnly 可执行但不可读；NoAccess 不可访问。

## 修复
- 在既有 `object/object_test.go` 中明确断言 ReadOnly copied view 的 `Get(0)` 成功。
- 将错误检查与返回对象 Kind/Value 检查拆开，失败信息可区分访问错误与数据错误。
- 不修改生产代码，不新增测试源文件。

## 状态
- [x] 断言修复已提交 main：`8379f74e93f8f8b2ad9e11612a866ec39762b375`。
- [ ] 定向测试及全仓测试待用户环境执行；CI 结果忽略。
- 开发计划：`3a793f36036be09dcba4c29505e7911bbdcb61be`
- 状态记录：`d729f898ec30393a1ee2ff950debb49355aaf5b4`
- 开发日志：`1adaab86e0f14ae73eaa61fc2da14b7e18dd285f`
