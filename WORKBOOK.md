# 一批课程图片，怎样确认可以交给编辑

本练习承接六节讲义。先完成每阶段的练习，再核对参考解释。所有图片由课程生成器创建；下面的数字是这组夹具的预期结果，记录时填写你自己的实际输出。

## 从哪一节开始

需要复习 channel 关闭责任时，从第 2 节练起；要核对 worker 数和单项资源限制时，从第 3 节练起；排查取消后程序仍在运行时，从第 4 节练起。跳过前面的内容，也要完成最后一轮整批操作。创建 module、函数或切片还不熟悉时，先学习 Go 基础课程。

| 阶段 | 本节完成后要交付 | 自查问题 |
| --- | --- | --- |
| 1：契约 | 一张错误处理表，列出损坏、超大、重复、目录不可读、报告已存在五类输入 | 哪些保留在报告，哪些让整批失败？ |
| 2：所有权 | producer、jobs、worker、results 四个节点的图，标明关闭方和阻塞点 | 谁能关闭 jobs？谁等全部 worker 退出？ |
| 3：容量 | workers=1/2 的两份报告及比较结果，一次 max-files 拒绝记录 | 限制了 worker 数量，为什么内存仍可能耗尽？ |
| 4：取消 | 指定取消测试的终端记录和先后事件说明 | 为什么 started 信号比固定 Sleep 可靠？ |
| 5：发布 | 旧报告 SHA-256 或原始字节的前后比较 | 先 Stat 再 WriteFile 时，报告在什么时候可能被覆盖？ |
| 6：迁移 | 新输入的逐项诊断表、自己的测试改动及其结果、限制说明 | 你能解释每个计数的分母和下一步动作吗？ |

## 先用确定的输入完成第一轮

进入包含 go.mod 的目录，按 PLATFORM_COMMANDS.md 中对应 shell 的命令生成临时目录；以下复用其中的 assets、report、work 变量。先通过 go test 和 go vet，再生成素材。每轮生成使用新目标目录，生成器会拒绝已存在的目录。

Windows PowerShell：

```powershell
go run . -input $assets -report $report -workers 2 -max-files 10000 -max-bytes 10485760
if ($LASTEXITCODE -ne 0) { throw '首次审计失败，请查看 stderr' }
$saved = Get-Content -Raw $report | ConvertFrom-Json
$saved.summary
$saved.assets | Select-Object path, duplicate_of, issues
$original = (Get-FileHash -Algorithm SHA256 $report).Hash

go run . -input $assets -report $report -workers 1 -max-files 10000 -max-bytes 10485760
if ($LASTEXITCODE -eq 0) { throw '已有报告被接受，应当拒绝' }
if ((Get-FileHash -Algorithm SHA256 $report).Hash -ne $original) { throw '旧报告已被改变' }

$limited = Join-Path $work 'limited.json'
go run . -input $assets -report $limited -workers 2 -max-files 1 -max-bytes 10485760
if ($LASTEXITCODE -eq 0 -or (Test-Path $limited)) { throw '超限没有在发布前被拒绝' }

$serial = Join-Path $work 'serial.json'
go run . -input $assets -report $serial -workers 1 -max-files 10000 -max-bytes 10485760
if ($LASTEXITCODE -ne 0) { throw '串行审计失败' }
if ((Get-Content -Raw $report) -ne (Get-Content -Raw $serial)) { throw '并发数改变了报告内容' }
```

macOS zsh / Linux bash：

```bash
go run . -input "$assets" -report "$report" -workers 2 -max-files 10000 -max-bytes 10485760
cat "$report"
cp "$report" "$work/original-report.json"

if go run . -input "$assets" -report "$report" -workers 1 -max-files 10000 -max-bytes 10485760; then
  printf '%s\n' '错误：已有报告应当拒绝'
else
  cmp "$report" "$work/original-report.json"
fi

if go run . -input "$assets" -report "$work/limited.json" -workers 2 -max-files 1 -max-bytes 10485760; then
  printf '%s\n' '错误：图片数量超限应当拒绝'
  exit 1
else
  test ! -e "$work/limited.json" && printf '%s\n' '已拒绝且未发布报告'
fi

go run . -input "$assets" -report "$work/serial.json" -workers 1 -max-files 10000 -max-bytes 10485760
cmp "$report" "$work/serial.json"
```

首次成功摘要应为 scanned=3、valid=2、invalid=1、duplicates=1。损坏 JPEG 仍算 scanned；重复 PNG 仍算 valid，所以不是把四个数字相加得到总数。Go 测试的普通 PASS 输出不会展示这四个计数，CLI 才打印摘要。`go run` 在程序失败时还可能打印 `exit status 1`；它是工具包装输出，不是第二个业务错误。

`max-files=1` 的拒绝不会扫描完所有图片，也不产出部分报告；需要继续时，核对输入目录和资源预算，再调整数量上限。保留问题图片，报告才能显示需要处理的素材。每个新报告名只用一次。

## 用事件复现取消

三个系统都运行：

```text
go test ./internal/batch -run '^TestMapCancellationReturnsAndStopsCooperatingTasks$' -count=1 -v
go test ./internal/mediaaudit -run '^TestRunReadsAcrossDirectoryBatchesAndAcceptsExactLimit$' -count=1 -v
```

第一个测试应依次观察到：回调进入、发出 started、测试收到信号、调用 cancel、回调收到 Done、Map 返回。第二个测试包含 257 个被忽略的文本文件和一张 PNG，可核对首批之后的目录项是否仍会读取，以及恰好达到图片上限时是否接受。

取消测试通过事件 channel 等待回调进入，再发出 cancel。Sleep 只会延长等待时间，不能表示回调已经启动。文件读取或解码运行期间，任务会在当前本地调用返回后检查取消状态；报告只在完整扫描结束后发布。

## 换一批输入：为编辑写交接单

在新的临时工作目录重新生成三个合成文件，再加入自己的测试输入：

1. 把 course-card-a.png 原样复制成 holiday-copy.PNG。直接复制文件字节，重新截图或编码会改变摘要，无法验证重复识别。
2. 加入 notes.txt，解释为什么报告忽略它。
3. 将 course-card-copy.png 截断为原长度的一半，保留后缀。保留截断前文件在输入目录以外，便于复核和恢复。
4. 先写出每个文件的预期诊断，再运行 CLI 核对。运行前确认新增文件、截断文件和忽略文件都在预期目录中。

Windows 截断操作（仅对本次合成文件）：

```powershell
Copy-Item (Join-Path $assets 'course-card-a.png') (Join-Path $assets 'holiday-copy.PNG')
Set-Content -Path (Join-Path $assets 'notes.txt') -Value 'synthetic practice only'
$target = Join-Path $assets 'course-card-copy.png'
$bytes = [IO.File]::ReadAllBytes($target)
[IO.File]::WriteAllBytes($target, [byte[]]$bytes[0..([int][Math]::Floor($bytes.Length / 2) - 1)])
```

macOS / Linux：

```bash
cp "$assets/course-card-a.png" "$assets/holiday-copy.PNG"
printf '%s\n' 'synthetic practice only' > "$assets/notes.txt"
size=$(wc -c < "$assets/course-card-copy.png")
dd if="$assets/course-card-copy.png" of="$work/truncated.png" bs=1 count=$((size / 2)) 2>/dev/null
mv "$work/truncated.png" "$assets/course-card-copy.png"
```

这轮预期 scanned=4、valid=2、invalid=2、duplicates=1。用一个新的报告文件名运行。交接单说明：原始 PNG 与 holiday-copy.PNG 字节相同；截断 PNG 需要重新取得完整文件；corrupt.jpg 需要回到来源处理；notes.txt 不在检查范围；工具既不审核图片版权，也不判断宣传文字是否真实。

## 对照参考解释

- 损坏、超大文件是 Asset.Issues，批次继续；字节重复是 Duplicate，属于 valid；目录读取失败和发布失败返回整批 error。把损坏图作为 Map 回调 error 会提前结束其他文件检查，编辑就拿不到完整清单。
- producer 唯一发送且关闭 jobs；worker 只接收。每个结果索引只交给一个 worker，调用方等 WaitGroup 完成才读取；重复摘要在所有 worker 完成后串行归并。
- workers 限制同时运行的检查数；max-files 限制路径与结果数量；max-bytes 限制压缩文件读入量；maxPixels 限制解码尺寸。被忽略的目录项仍会占用枚举时间。
- 两个 goroutine 可能同时读到“报告不存在”，随后都写入同一路径。课程用同目录临时文件完成编码、Sync、Close，再硬链接发布；目标已存在时链接创建失败。对象存储或网络盘需使用各自支持的 create-only 发布方式。
- 取消是协作请求。没有先等 started 的测试可能只测到“调用前已取消”；Sleep 不证明 worker 已进入指定状态。停止等待与业务动作已撤销也不是同一回事。

## 完成检查

过关时，任务契约能区分单项图片问题与整批错误；任务图能标明 jobs 的发送方、关闭方和等待位置；测试能证明 worker 上限、取消事件和结果顺序；两轮合成素材报告能正确显示诊断与重复来源；已有报告保持原样。另一个工程师查看你的记录，应能复现相同输入并得到相同结论。

完成并发与报告练习后，若还没掌握 Gin、HTTP 和数据库，可先学习 Go Gin/GORM 任务 API；已经能处理 HTTP 与数据库事务，可以进入 Go 库存订单项目。把本地图片检查放入服务时，还需单独设计身份、持久任务、重试和副作用边界。