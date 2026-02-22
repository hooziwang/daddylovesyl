# daddylovesyl

终端渐变彩色文字小库。默认输出 `DADDYLOVESYL`，并自动根据终端能力选择 truecolor、256 色或纯文本回退。

## 安装

```bash
go get github.com/hooziwang/daddylovesyl@latest
```

## 用法

```go
package main

import (
    "fmt"
    "os"

    "github.com/hooziwang/daddylovesyl"
)

func main() {
    fmt.Println(daddylovesyl.Render(os.Stdout))
    fmt.Println(daddylovesyl.RenderText(os.Stdout, "HELLO"))
}
```
