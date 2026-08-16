# focus-timer

focus-timer 是一个番茄钟工作会话统计 CLI：读取会话日志 CSV，输出每日专注、
连续打卡、任务占比与中断率的文本报告。

## 用法

```
focus-timer -log <csv> [-task <name>] [-top <N>]
```

- `-log`：会话日志 CSV 路径（必需）。列：`date,start_min,duration_min,task,interrupted`，
  `date` 格式 `YYYY-MM-DD`，`interrupted` 取 0/1。允许 UTF-8 BOM。
- `-task`：只统计指定任务（可选，缺省统计全部）。
- `-top`：报告中展示的任务数（可选，缺省 3，`<=0` 时同样按 3 处理）。

退出码：`2` 缺少 `-log`；`1` 文件不存在或解析失败；`0` 成功。

## 示例

```
$ focus-timer -log example/sessions.csv -top 2
sessions: 11
total focus minutes: 350
longest streak: 5 days
interrupt rate: 36.4%
top tasks:
1. coding        125 min  4 sessions  25.0% interrupted
2. reading       100 min  3 sessions  33.3% interrupted
```

运行测试：

```
go test ./...
```
