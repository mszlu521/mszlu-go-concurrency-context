# Go 并发与上下文课程项目

程序读取本地一层目录中的 PNG/JPEG，检查解码、尺寸与 SHA-256，识别字节完全相同的文件，并生成 JSON 清单。测试图片由程序生成，便于每次得到相同结果。

环境：Go 1.23.1+，仅使用标准库。实际验证环境为 Windows/amd64、Go 1.25.7；macOS/Linux 的 zsh/bash 命令见 [PLATFORM_COMMANDS.md](PLATFORM_COMMANDS.md)，未在对应主机运行。

按节学习请使用 [WORKBOOK.md](WORKBOOK.md)：包含六阶段提交物、旧报告保护与超限演练、迁移输入、参考解释和 20 分验收规则。

```powershell
go test -count=1 ./...
go vet ./...
go run ./cmd/fixturegen -out ./fixtures/assets
go run . -input ./fixtures/assets -report ./report.json -workers 4 -max-files 10000 -max-bytes 10485760
```

fixturegen 仅在目标目录不存在时写入三条明确标记的合成记录：两张重复 PNG 与一个损坏 JPEG。完整项目命令链可在全新检出中复现。报告目标文件也必须不存在。成功时 stdout 输出 `scanned`、`valid`、`invalid`、`duplicates` 四个计数，完整逐文件原因写入 JSON。损坏或超限文件属于素材级问题，会保留在报告并继续检查其他文件；目录不可读、参数错误、报告不能写入属于整批失败。Ctrl+C 会请求协作取消，已在进行中的单次本地文件读取不会被强制中断。

报告先写入同目录临时文件，再用同卷硬链接 create-only 发布；目标已存在时拒绝覆盖。该操作要求文件系统支持硬链接。确认后可手工删除旧报告再重跑。输入仅扫描一层目录，子目录忽略；只认 PNG/JPEG 扩展名，文件内容仍要由解码器验证。SHA-256 是重复字节检测，不等于视觉相似判断。

程序只处理本地文件并在进程内执行任务；图片上传、内容审核、跨进程任务和对象存储操作由调用它的业务系统负责。单图最大 16 megapixels、文件最大 1 GiB、worker 数 1..16；默认文件上限 10 MiB、worker 4、受支持图片数 10000，`-max-files` 可在 1..100000 间调整。目录按 256 项分批读取，避免一次性把目录项全部载入内存；路径及结果仍与允许的文件数量成正比，因此该参数是容量上限而非零内存保证。完整解码的内存消耗随像素数和 worker 数增加，部署到内存受限环境应进一步下调参数。`workers` 限制同时运行的检查回调数，不是吞吐保证。可运行 `go test -race -count=1 ./...` 检查测试路径中的数据竞争。
