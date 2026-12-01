# tail-f

跟随一组按文件名滚动的日志，始终输出**修改时间最新**的那一个。新文件出现后自动切换，已经删掉的旧文件不会被重新打开。

适合按分钟或按小时切分的日志，例如 `success_202612011704.log`。

`tail -f` 跟随一个你已经点名的文件。`tail-f` 在整个通配符结果里自己挑选最新的文件。

## 安装

macOS 和 Linux（amd64、arm64）用这一条命令即可。脚本会下载对应的预编译文件，核对 SHA-256，然后安装到 `/usr/local/bin`。这个目录不可写时，安装到 `~/.local/bin`。

```bash
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh
```

指定版本或安装目录：

```bash
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh -s -- --version v0.1.1
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh -s -- --prefix "$HOME/.local"
```

已经安装 Go 1.21 或更高版本时，也可以：

```bash
go install github.com/haohuman/tail-f@latest
```

`go install` 会装到 `$(go env GOPATH)/bin`。把这个目录加进 `PATH` 之后即可直接运行。

从源码构建：

```bash
git clone https://github.com/haohuman/tail-f.git
cd tail-f
go build -o tail-f .
```

## 用法

可以不加引号。shell 展开出的多个文件名会被还原成一个模式，文件名里相同的数字段会放宽，之后新建的滚动文件仍会被跟上：

```bash
tail-f success_*.log
tail-f 'success_*.log'
tail-f -n 50 -i 5s /var/log/app/success_*.log
tail-f -from-start 'logs/*.log'
```

当前目录里只有一个文件匹配时，shell 只会传入这一个文件名。这时请给模式加引号，下一个新文件才能自动接上。

按 `Ctrl-C` 结束。

| 选项 | 含义 |
| --- | --- |
| `-n`, `-lines N` | 切到一个文件时，先打印末尾 N 行。默认 `0`，只显示切换之后的新内容 |
| `-i`, `-interval` | 多久检查一次有没有更新的文件，默认 `1s`。例如 `5s`、`500ms` |
| `-from-start` | 切到文件时先输出已有内容，再继续跟随 |
| `-q`, `-quiet` | 不打印切换、等待、截断这些状态行 |
| `-version` | 打印版本 |

状态行写到标准错误，日志正文写到标准输出，因此可以单独把日志转走：

```bash
tail-f -q 'success_*.log' > /tmp/current.log
```

没有匹配文件时会等待，文件稍后出现会自动开始跟随。

## 行为

- 比较的是文件修改时间。时间相同则继续跟随当前文件。
- 只选择普通文件，同名目录会被跳过。
- 默认从文件末尾开始，切换时不重放历史。需要上下文时用 `-n`，需要整文件时用 `-from-start`。
- 文件被截断后从开头重新跟随，并在标准错误打一行 `truncated`。
- 路径被删掉后又建出同名新文件时，会改跟新文件。
- 新内容大约每 200ms 读一次。找下一个文件的频率由 `-i` 决定。

## 开发

```bash
go test ./...
```

## License

[MIT](LICENSE)

---

# tail-f

Follow the newest file matching a glob, and switch when a newer match appears. Deleted files are left behind.

This is for logs rotated by name, such as `success_202612011704.log`.

`tail -f` follows one path you name. `tail-f` chooses the newest match itself.

## Install

On macOS and Linux (amd64 and arm64):

```bash
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh
```

The script downloads the matching binary, verifies its SHA-256 checksum, and installs it to `/usr/local/bin` when that directory is writable. Otherwise it installs to `~/.local/bin`.

Choose a version or directory:

```bash
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh -s -- --version v0.1.1
curl -fsSL https://raw.githubusercontent.com/haohuman/tail-f/main/install.sh | sh -s -- --prefix "$HOME/.local"
```

With Go 1.21 or newer:

```bash
go install github.com/haohuman/tail-f@latest
```

The binary is placed in `$(go env GOPATH)/bin`.

From source:

```bash
git clone https://github.com/haohuman/tail-f.git
cd tail-f
go build -o tail-f .
```

## Usage

Quotes are optional. When the shell expands a glob into several filenames, tail-f folds them back into one pattern and widens the shared numeric portion, so a later rotated file is still followed:

```bash
tail-f success_*.log
tail-f 'success_*.log'
tail-f -n 50 -i 5s /var/log/app/success_*.log
tail-f -from-start 'logs/*.log'
```

If only one file matches, the shell passes that single name. Quote the pattern in that case so the next new file is picked up.

Stop with `Ctrl-C`.

| Option | Meaning |
| --- | --- |
| `-n`, `-lines N` | Print the last N lines when switching. Default `0` prints only lines appended after the switch |
| `-i`, `-interval` | How often to look for a newer file. Default `1s` (`5s`, `500ms`, …) |
| `-from-start` | Print the file's current contents, then follow |
| `-q`, `-quiet` | Hide status lines (switching, waiting, truncation) |
| `-version` | Print the version |

Status goes to stderr and log lines go to stdout:

```bash
tail-f -q 'success_*.log' > /tmp/current.log
```

If nothing matches yet, tail-f waits and starts when a file appears.

## Behavior

- The newest file is the one with the latest modification time. On a tie, the file already being followed stays selected.
- Only regular files are considered.
- Following starts at the end of the file. Use `-n` for context or `-from-start` for the whole file.
- If a file shrinks, it is followed from the beginning and a `truncated` line is written to stderr.
- If the same path is replaced by a new file, tail-f switches to that file.
- New bytes are read about every 200ms. `-i` controls how often a newer filename is chosen.

## Development

```bash
go test ./...
```

## License

[MIT](LICENSE)
