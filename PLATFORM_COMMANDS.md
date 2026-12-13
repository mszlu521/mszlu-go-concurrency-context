# 跨平台运行命令

需要 Go 1.23.1 或更新版本；项目仅使用 Go 标准库。Windows 使用 PowerShell，macOS 使用 zsh，Linux 使用 bash。Go 测试和 vet 命令相同，样例目录与临时路径按 shell 区分。作者在 Windows/amd64、Go 1.25.7 上验证过；macOS/Linux 命令按对应 shell 语法编写，尚未在这些主机实测。

## 测试和静态检查

在包含 `go.mod` 的目录执行：

```text
go version
go test -count=1 ./...
go vet ./...
```

测试只创建合成图片和临时数据，不连接数据库、网络或外部服务。`go test -race -count=1 ./...` 可额外检查测试路径中的数据竞争；它需要当前平台提供 Go race detector 工具链。

## 生成合成素材并审计

fixturegen 的目标目录与报告文件均为 create-only。每次运行都使用全新目录，不覆盖已有素材或报告。

Windows PowerShell：

```powershell
$work = Join-Path ([IO.Path]::GetTempPath()) ('go-media-audit-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $work | Out-Null
$assets = Join-Path $work 'assets'
$report = Join-Path $work 'report.json'
go run ./cmd/fixturegen -out $assets
go run . -input $assets -report $report -workers 4 -max-files 10000 -max-bytes 10485760
Get-Content $report
```

macOS zsh / Linux bash：

```bash
work="$(mktemp -d)"
assets="$work/assets"
report="$work/report.json"
go run ./cmd/fixturegen -out "$assets"
go run . -input "$assets" -report "$report" -workers 4 -max-files 10000 -max-bytes 10485760
cat "$report"
```

预期扫描 3 个合成文件：2 个有效 PNG、1 个损坏 JPEG；两个 PNG 字节完全相同，因此摘要应包含一个重复项。损坏素材是单项诊断，批次仍应完成。若输出目录或报告已存在，程序拒绝覆盖。再次练习时使用新的目录和报告路径。报告通过同目录临时文件和硬链接 create-only 发布，目标文件系统必须支持硬链接。

Ctrl+C 发出协作取消请求；正在执行的单次本地文件读取无法被强制中断。该练习不接 CMS、不上传对象存储、不执行视觉相似判断，也不代表真实素材吞吐量或生产服务验收。
