# AGENTS.md

## 项目概览

- `types/` 前置类型声明。
- `routertest/` 提供对 Router 及其相关类型的测试。
- `header/` 定义了一些报头名称。
- `examples/` 提供几种示例。

## 常用命令

在仓库根目录执行：

- 格式化：`gofmt -w <修改的 Go 文件>`
- 静态检查：`go vet -v ./...`
- 全量测试：`go test -v ./...`
- 覆盖率测试：`go test -coverprofile=coverage.txt -covermode=atomic ./...`
- 针对某个包测试：`go test ./handlers/...`
- 针对某个测试运行：`go test ./... -run TestName`
- 查看竞态：`go test -race ./...`

项目 CI 同时覆盖 Linux、macOS 和 Windows，且使用 Go 1.27。

## 修改约束

- 优先做小而完整的修改，不要顺带重构无关代码。
- 修改公开 API、日志格式或行为时，同步更新根目录 `README.md` 和相关 GoDoc 中的引用。
- 保持向后兼容；除非任务明确要求破坏性变更，不要改动已有导出符号的签名或语义。
- 新增或修改代码前先阅读相邻实现和已有测试，复用仓库现有模式和第三方断言库。
- 所有导出的类型、函数、常量和字段应保留清晰的 GoDoc；新包应包含相应包注释。
- 修改已有源文件时，记得同时修改文件头中 SPDX-FileCopyrightText 中的年份信息；
- 新建 Go 文件需使用以下文件头，其中的 `<year>` 需要改为当前的年份：

```go
// SPDX-FileCopyrightText: <year> caixw
//
// SPDX-License-Identifier: MIT
```

- 保存时使用 `gofmt` 对内容进行格式化；文本文件使用 UTF-8 和 LF 换行。
- 不提交临时文件、覆盖率产物、二进制文件或本地环境配置。

## 测试规范

- 测试与实现放在同一包目录中。
- 测试使用现有的 `github.com/issue9/assert/v6` 风格。
- 为行为修复或新功能增加聚焦测试，覆盖正常流程和边界流程。
- 修改格式化、序列化或字段拼接逻辑时，精确断言完整输出，避免只检查子串。
- 修改位置、行号或调用栈逻辑时，注意测试中依赖的源行号会随新增或删除行变化。
- 完成修改后至少运行相关包测试；涉及核心并发、分发、采样或平台输出时运行 `go test -race ./...`。
