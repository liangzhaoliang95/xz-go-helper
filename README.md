# xz-go-helper

xz-go-helper 是一个 Go 工具库。仓库内的包共用一个模块和版本，`support/` 提供时间、存储、文档、媒体处理等工具。

## 安装

`master` 分支需要 Go 1.27.5 或更高版本。在你的 Go 项目中安装要用的包。

```bash
go get github.com/liangzhaoliang95/xz-go-helper/support/time_util@v0.1.0
```

```go
package main

import (
    "fmt"
    "time"

    "github.com/liangzhaoliang95/xz-go-helper/support/time_util"
)

func main() {
    fmt.Println(time_util.GetTimeStr(time.Now().UnixMilli()))
}
```

## 运行依赖

- `support/ffmpeg_tool` 的转码功能依赖 FFmpeg。
- `support/docx` 的 Markdown 转 Word 功能依赖 Pandoc，PDF 转图片功能依赖 Ghostscript。
- `support/pay_tool` 使用 `NewPayClient(Config)` 创建支付宝客户端。由调用方提供应用 ID、应用私钥、支付宝公钥、通知 URL 和订单标题。启用接口内容加密时填写 `AESKey`。

## 许可证

本项目原创代码采用 [Apache License 2.0](LICENSE)。第三方代码和资源遵循各自的许可条款。
