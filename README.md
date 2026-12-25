# WezTerm Remote

用浏览器查看和控制主机上已经打开的 WezTerm。Windows 版的网页、图标和服务都在 `wezremote.exe` 中，运行时只需安装 WezTerm。请在运行 WezTerm 的同一用户账户下启动。

本机使用可直接双击 `wezremote.exe`。要用手机连接，请看[局域网使用步骤](#从另一台设备连接)。开发时可查看[项目结构](#项目结构)和[构建与测试](#构建与测试)。

## 从另一台设备连接

1. 主机先打开 WezTerm。如果本机预览正在占用 7681 端口，先在运行服务的标签页按 Ctrl+C。
2. 在可信局域网中，双击 `start-lan.cmd`，或者在项目目录运行 `.\wezremote.exe -lan`。
3. 手机上或另一台电脑上打开启动窗口显示的 `https://局域网地址:7681/`。选与当前网络对应的地址，例如 `https://192.168.1.20:7681/`。127.0.0.1 只能在主机本机访问。
4. 默认使用临时自签证书，浏览器可能提示证书不受信任。输入密钥前，请核对浏览器证书详情中的 SHA-256 指纹与主机显示的指纹。如果无法核对，请改用受信任的证书或下文的 SSH 隧道。
5. 输入启动窗口显示的访问密钥。用完后，在侧栏底部退出。要停止整个服务，请在主机的服务窗口按 Ctrl+C。

**密钥持有者可以在你的电脑上执行命令，查看终端内容。** `-lan` 会监听全部 IPv4 网卡，仅在可信网络使用。请勿将端口直接映射到公网。如果连不上，核对两端的网络、地址、端口和主机防火墙。程序不会自动修改防火墙。

## 本机使用与 SSH 隧道

双击 `wezremote.exe`，或在 PowerShell 中运行以下命令。

```powershell
.\wezremote.exe
```

在主机打开 [http://127.0.0.1:7681/](http://127.0.0.1:7681/)，输入启动窗口中的访问密钥。默认只监听本机回环地址。

如果主机已有可访问的 SSH 服务，可以保留默认模式。在远程电脑上把下方的用户名和主机名换成自己的，建立隧道后，在远程电脑浏览器打开同一个本机地址。

```powershell
ssh -N -L 127.0.0.1:7681:127.0.0.1:7681 user@host
```

## 操作

- 左侧选择窗格。手机上点左上角展开列表。切换只改变网页的控制目标。要让主机也切换焦点，选择更多菜单里的「在主机聚焦窗格」。
- 「发送」或 Enter 将文本送入窗格，再发送回车。「仅输入」或 Alt+Enter 只发送文本。Shift+Enter 可在输入框换行。多行文本在某些 Shell 里粘贴时就可能执行。
- 点击终端输出区可直接输入键盘按键，Shift+Tab 回到输入框。中文输入请使用底部输入框。手机上左右滑动快捷键栏可找到方向键、退格和回车。
- 侧栏的加号可新建标签页。工具栏可左右、上下分屏，也可以刷新、复制输出或全屏。右上角可设置字号、换行、刷新间隔和回看行数。
- 从 WezTerm 交互式启动时，服务所在的窗格会隐藏。目标窗格关闭后，网页停止发送并等待你重新选择。发送结果不确定时，请先检查画面，再决定是否重发。
- 默认每秒通过 [WezTerm get-text](https://wezterm.org/cli/cli/get-text.html) 拉取一次带颜色的文本快照，输入后立即请求刷新。按键与粘贴走 [send-text](https://wezterm.org/cli/cli/send-text.html)。不转发图形、鼠标事件或桌面画面。窗口像素尺寸和远端终端行列数由主机决定。

## 配置

| 选项 | 用途 |
| --- | --- |
| `-port 9000` | 更换监听端口，默认 7681 |
| `-lan` | 在所有 IPv4 网卡上启用 HTTPS |
| `-cert cert.pem -key key.pem` | 使用自己的证书链和私钥。配合 `-lan` 使用时，通过与证书匹配的主机名或 IP 访问 |
| `-wezterm "C:\Program Files\WezTerm\wezterm.exe"` | 手动指定 CLI 路径 |
| `WEZREMOTE_TOKEN` | 可选环境变量。设置后使用该值登录，长度为 20–256 字节。请使用随机密钥，避免把它写进脚本或仓库 |

默认每次启动生成新密钥，临时自签证书也会更换。登录会话保存在服务内存和当前浏览器标签页中，12 小时后失效。重启服务会使全部会话失效。网页只将显示偏好写入本地长期存储。

## 项目结构

```text
.
├── main.go                 命令行入口，声明启动参数
├── go.mod                  Go 模块定义
├── internal/
│   ├── app/                启动配置、监听地址、HTTPS 证书
│   ├── server/             HTTP 接口、登录会话、终端请求处理
│   └── wezterm/            CLI 子进程、窗格解析、操作与参数映射
├── web/
│   ├── embed.go            声明随程序打包的网页资源
│   ├── index.html          页面结构
│   ├── assets/             SVG 图标和插图
│   ├── css/                基础、登录、工作区和响应式样式
│   └── js/                 浏览器原生 ES 模块
├── tests/                  浏览器模块的 Node.js 测试
├── scripts/                PowerShell 构建和检查脚本
├── start-lan.cmd           局域网启动入口
└── wezremote.exe           本地构建产物，已加入 .gitignore
```

Go 测试与对应包放在一起。前端从 [app.mjs](web/js/app.mjs) 加载。修改功能时可从以下位置入手。

| 功能 | 浏览器端 | Go 服务端 |
| --- | --- | --- |
| 登录、退出、会话过期 | [api.mjs](web/js/api.mjs) | [auth.go](internal/server/auth.go) |
| 窗格列表与屏幕刷新 | [panes.mjs](web/js/panes.mjs)、[screen.mjs](web/js/screen.mjs) | [terminal.go](internal/server/terminal.go)、[pane.go](internal/wezterm/pane.go) |
| 发送按键、分屏与新建标签 | [input.mjs](web/js/input.mjs) | [client.go](internal/wezterm/client.go)、[action.go](internal/wezterm/action.go) |
| 字号、换行与刷新频率 | [settings.mjs](web/js/settings.mjs) | 显示偏好由浏览器保存 |

## 构建与测试

使用 Go 1.23 或更高版本即可构建，无需下载第三方 Go 包或安装前端依赖。运行前端测试时另需 Node.js，已用 Node.js 22 验证。网页资源会编译进程序，修改后请重新构建。若旧版正在运行，请先停止它。

```powershell
./scripts/test.ps1         # 检查格式、执行 go vet 和前后端测试
./scripts/build.ps1        # 仅构建，生成根目录的 wezremote.exe
./scripts/build.ps1 -Test  # 全部检查通过后再构建
```

也可以在项目根目录分别执行以下命令。

```powershell
go vet ./...
go test ./...
node --test
go build -buildvcs=false -trimpath -ldflags="-s -w" -o wezremote.exe .
```

测试使用模拟终端，无需开启 WezTerm。新增前端文件时，检查 [embed.go](web/embed.go) 中的资源匹配规则，并将浏览器模块测试放在 `tests/*.test.mjs` 中。

## 排查连接问题

若网页无法连接 WezTerm，先在目标 WezTerm 窗格中运行 `wezterm cli --no-auto-start list --format json`。如果打开了多个 WezTerm 实例，请从目标实例里启动服务。
