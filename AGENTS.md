# Hush 仓库约定

## 部署

用户说「部署」时，依次完成本地 Git 提交、编译 Windows x64 单文件程序、通过 SSH 发布到用户服务器。

1. 核对本次改动和 `internal/product/product.go` 中的版本。每个公开版本使用唯一且递增的三段数字版本号。运行 `go generate ./cmd/hush` 同步 Windows 版本资源，测试通过后将本次改动和资源一起提交。
2. 在仓库根目录运行 `go run ./cmd/build`，生成 `build/Hush.exe` 并按开发约定清理本地配置。若 Hush 正在运行，先正常关闭，保留未保存文件的确认流程。
3. 在根目录运行 `pwsh -File ./scripts/publish.ps1`。脚本使用本机 SSH 配置中的 `codexport-server`，上传并校验程序，最后发布版本清单并通过 HTTPS 核验。连接配置参见 `E:\Code\Tools\SSH文件上传.md`。

公开下载目录为 `/opt/codexport/downloads`，清单为 `Hush-latest.json`，程序文件名为 `Hush-<版本>-windows-x64.exe`。

## UI 设计

只保留有助于理解、判断和操作的文案。优先用布局、层级和间距表达关系，保留必要的反馈、错误提示和安全警告。
