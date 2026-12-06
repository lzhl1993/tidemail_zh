<p align="center"><img src="images/tidemail-icon.png" alt="TideMail 图标" width="128"></p>

# TideMail（简体中文版）

**为生活在终端里的人打造的邮件客户端。**

[![TideMail on The Terminal Index](https://cli.masoko.net/badge/tidemail.svg)](https://cli.masoko.net/tools/tidemail/)
[![Latest release](https://img.shields.io/github/v/release/allisonhere/tidemail?style=flat-square)](https://github.com/allisonhere/tidemail/releases/latest)
[![License: MIT](https://img.shields.io/github/license/allisonhere/tidemail?style=flat-square)](LICENSE)
[![Stars](https://img.shields.io/github/stars/allisonhere/tidemail?style=flat-square)](https://github.com/allisonhere/tidemail/stargazers)
[![Sponsor on GitHub](https://img.shields.io/badge/GitHub%20Sponsors-support%20TideMail-EA4AAA?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/allisonhere)

TideMail 把账户、邮件列表和阅读面板放在同一屏。它使用 IMAP 与 SMTP，
把缓存保存在本机，把最好的位置留给键盘。

> 本仓库是 [allisonhere/tidemail](https://github.com/allisonhere/tidemail) 的**简体中文汉化分支**，
> 界面已整体本地化为中文。原版发布与文档见上游项目。

![TideMail 演示：浏览统一收件箱、链接目标以及切换主题](docs/demo/demo.gif)

[观看 40 秒介绍视频](https://mylivelab.com/assets/videos/tidemail-intro-web.mp4)

需要完整的设置与快捷键参考？打开
[安装与使用指南](docs/guide.md)。

给 Shell 脚本和 AI 代理使用时，见 [CLI 参考](docs/cli.md)。
![NEW](https://img.shields.io/badge/NEW-DC143C?style=flat-square) TideMail 的无头命令
复用你已配置的账户与持久队列：列出、搜索、读取已缓存邮件，用 Markdown 或附件
起草与发送，并处理发件箱：

```bash
tidemail messages list --unread --json
tidemail messages thread cache:123 --json
tidemail draft create --to me@example.com --subject "Draft" --body-file message.md
tidemail send --to me@example.com --subject "Hello" --body "Hello" --yes
tidemail outbox process --json
tidemail install-skill codex
```

`install-skill` 会为 Codex、Claude、Pi 或 Hermes 打包一个可移植的代理技能，
让 AI 代理能在不直接接触你的 IMAP/SMTP 凭据的情况下读取、起草并发送邮件。
代理能力分级与调用审批步骤把「读取、起草、发送」分开，脚本或代理只获得你授予的
权限。在代理会话中设置 `TIDEMAIL_AGENT=1`，即使命令漏写 `--agent` 也会强制执行这些检查。

需要引导式 CLI 流程时，运行 `tidemail cli` 打开命令菜单，或运行 `tidemail send`
使用逐步撰写器与附件浏览器，带有 Ripple 按键提示、附件浏览、审核步骤与撤销。
[交互式 CLI 帮助](docs/cli.md#interactive-command-menu-and-composer) 涵盖了键盘导航与
便于脚本化的提示控制。**设置 → 命令行** 提供了「发送后退出」「跳过审核」「默认签名」开关。

`send` 除非你授权投递，否则只会保存草稿。`--yes` 会按配置的延迟把邮件排入队列。
客户端或 `outbox process` 负责投递到期的队列邮件。

Android 应用处于内测阶段；你可以
[申请加入内测](https://mylivelab.com/tide/tidemail-android/beta/login.php#apply)。
它在单独的仓库开发，桌面版则从本仓库构建。

![TideMail 在多种终端主题下运行](banner.png)

一个收件箱，24 个系列共 54 个内置主题 —— Catppuccin、Tokyo Night、Rosé Pine、
Gruvbox、Nord、Solarized、纯灰的 [Omarchy Mono](docs/themes.md#omarchy-mono) 系列等等，
以及它们的各种变体（[完整列表](docs/themes.md)）。你也可以把一个 TOML 配色放入
`~/.config/tidemail/themes/` 来添加自己的主题（[方法](docs/themes.md#your-own-themes)）。

![TideMail 在 Omarchy Mono Noir 中：纯灰收件箱、反色选择条与分层标签](screenshots/omarchy-mono/noir-inbox.png)

## 本次汉化与功能修改（本分支新增）

本分支在保留原版全部功能的基础上，做了**整体简体中文本地化**，并调整了两项默认设置。

### 汉化范围

- **主界面**：三面板标题（账户 / 邮件列表 / 内容）、侧栏（统一收件箱、待你处理、
  等待对方、已延后、发件箱）、系统文件夹名（收件箱 / 已发送 / 草稿箱 / 归档 / 废纸篓 / 垃圾邮件）、
  面板顶部操作提示条、底部状态栏。
- **命令面板与右键菜单**：全部条目。
- **撰写界面**：收件人 / 抄送 / 密送 / 主题标签与占位符、发件人、附件、底部操作提示。
- **阅读界面**：邮件头字段（日期 / 发件人 / 收件人 / CC / 回复至 / 邮件 ID）、附件标题、草稿元信息。
- **设置页**：全部分区（显示 / 通用 / 编辑器 / 命令行 / 更新 / 日志 / AI / 插件 / 高级 / 支持 / 关于）、
  分组名、开关项、选择器选项值（舒适 / 紧凑 / 直角 / 圆角 / 相对 / 绝对…）、
  每项的说明文字（hint）、页脚快捷键提示。
- **帮助页（`?`）**：18 个分区标题、约 270 条条目描述、左列伪按键标签全部翻译；
  真实按键与 vim 序列保持原样。
- **各类弹窗 / 浮层页脚**：账户管理、联系人、过滤器、插件、移动 / 跳转 / 文件选择器、
  颜色 / 标签 / 主题、拼写词典、附件保存等的底部按键功能说明。
- **关于 / 支持动画页**：海洋动画（关于）与咖啡动画（支持）的标语、正文、感谢语与按钮。

> 仍保留英文：品牌名 TideMail、URL、真实按键符号、vim 序列，以及正则/命令等技术与
> 代码内容。翻译采用**查表式**（`internal/i18n` 包），未登记的字符串原样保留，
> 因此日志、格式串与测试不受影响。

### 功能修改

- **默认关闭更新检查**：`Updates.CheckOnStartup` 默认 `false`，不再启动时自动检查更新。
- **默认开启鼠标支持**：`Display.MouseSupport` 默认 `true`，新配置默认即可用鼠标
  点击行/面板、双击打开邮件、滚轮滚动、右键菜单（可在 **设置 → 通用 → 鼠标支持** 关闭）。
- **修复中文双宽渲染**：修正了设置分区名按字节切片导致的中文乱码，以及动画画布
  按字符数定位导致的居中错位；现在所有中文按显示宽度正确对齐。

### 构建中文版

```bash
git clone https://github.com/lzhl1993/tidemail_zh
cd tidemail_zh
go build -o tidemail .        # 或直接使用下方发行版
./tidemail
```

预编译的 Windows 版可直接运行 `tidemail-zh.exe`（由本分支 `zh-cn` 构建）。

---

## 亮点

- **无需编辑配置文件，全部在界面内完成。**
- **所有账户一个视图。** 在同一套三面板界面里读取统一收件箱，或打开任意账户、文件夹或标签。
- **从正确的地址发送。** 在撰写界面的「发件人」行选择账户或附加发件地址。
  附加地址共享其账户的 SMTP 设置、草稿箱与签名。
- **从通知直接打开邮件。** 在 Linux 上，点击新邮件通知上的 **阅读** 或点击通知即可在阅读器
  打开该邮件（一批时打开第一封）。在 Hyprland 上，TideMail 还会把终端窗口带到前台。
  已打开的撰写窗口或对话框会保持原状，关闭后再打开该邮件。忽略通知则不作处理。
- **邮件状态保持同步。** 已读状态、星标、归档、移动与删除都通过 IMAP 完成。
  在 Gmail 或其他客户端做的修改会在同步时回到 TideMail。
- **几秒钟的反悔时间。** 按 `Ctrl+Z` 可停止排队中的发送，或撤销待处理的删除、归档、移动。
- **值得信赖的发件箱。** 按 `O` 查看排队中、发送中、失败与已发送的邮件。
  失败的投递在重启后仍保留，可重试或编辑。
- **无需翻找页脚即可退订。** 阅读时按 `Ctrl+U` 使用邮件的退订头或带标注的退订链接。
- **按你的方式撰写。** 更大的响应式撰写窗口（最大 110×48 格）使用纯按键的胶囊提示，
  「发送」以主题的成功色高亮。标准编辑器支持文本选择、系统剪贴板、撤销重做、
  按词移动以及查找/替换（`Ctrl+F`，再按 `Ctrl+R` 显示替换控件）。可通过
  **设置 → 编辑器 → 高级正则搜索** 启用高级正则开关，默认关闭。也可以改用 Vim 动作与命令。
  可选的 AI 工具能总结邮件、校对草稿，并用自然语言生成本地过滤器。可选的离线拼写检查
  （**设置 → 编辑器**，默认关闭，支持 English 或 Español）会为拼错的词加下划线，并用 `F7`
  逐个修正，无需 AI 服务商。`F6` 打开预设回复（六个内置模板，加上
  `~/.config/tidemail/templates` 中任意 `.md` 或 `.txt` 文件），并填入收件人姓名；
  详见 [模板](docs/guide.md#templates)。
- **看到图片，而不只是替代文字。** 在 Ghostty、Kitty 与 Rio 上，HTML 邮件中的图片会在阅读面板内联渲染，
  自动缩放并在后台加载，浏览保持流畅。远程图片需按 `i` 才加载。收据保持列对齐，
  新闻简报卡片保持成组。
- **在每个主题下都清晰可读。** 文本、选择高亮与聚焦面板边框都按类 WCAG 对比度下限检查
  （文本 4.5:1，大文本与边框等 UI 元素 3:1+），覆盖所有内置主题，并由自动化测试强制执行。
- **跟随你的桌面。** 在 [Omarchy](https://omarchy.org) 上，`match-omarchy` 主题会跟随当前桌面主题
  —— 按与内置主题相同的标准做对比度校正 —— 切换时实时重绘。其他环境里，`match-system`
  会在你切换 GNOME（或任意由 portal 支持的桌面）的深色样式时，在你选定的浅色/深色主题间切换。
- **Omarchy Mono。** 三个纯灰主题 —— `omarchy-noir`、`omarchy-graphite` 与 `omarchy-paper` ——
  使用一条反色选择条、以字形与字重而非绿/黄/红表示告警，并为每个标签提供分层默认色。
  你设置的标签颜色会被保留，并以相同亮度的灰色绘制。见 [Omarchy Mono](docs/themes.md#omarchy-mono)。
- **[实验性插件](docs/plugins.md)。** 安装受信任的插件（如 TideMail Smart (JEV)），
  用本地批注、待你处理信号以及可选的 TypeSafe/Jev 分析来分类邮件。
- **通过插件支持 PGP。** 从 **设置 → 插件 → `b`** 安装 `pgp` 插件（它使用你自己的 GnuPG），
  读取加密与签名邮件（`D`），并为你发送的内容签名（`Alt+S`）与加密（`Alt+E`）。
  加密失败则不发送任何内容，每个收件人都需要在你的钥匙串中有公钥（`gpg --locate-keys ADDRESS`）。
  见 [PGP 加密与签名](docs/guide.md#pgp-encryption-and-signing)。
- **脚本化，或交给代理。** ![NEW](https://img.shields.io/badge/NEW-DC143C?style=flat-square)
  `tidemail` CLI 共享客户端的账户与队列：列出、搜索、读取已缓存邮件，并以 JSON 输出起草或发送；
  或运行 `tidemail cli` 使用带附件浏览、审核与撤销的引导式撰写向导。为 Codex、Claude、Pi 与
  Hermes 提供的可移植技能，让代理在你配置的能力与审批范围内发送邮件。见 [CLI 参考](docs/cli.md)。
  用 `tidemail messages attachments cache:ID --out DIR --agent --json` 导出指定邮件的附件；
  独立的 `attachments.read` 能力默认被拒绝。
- **更喜欢鼠标？** 打开 **设置 → 通用 → 鼠标支持**（本汉化版默认开启；原版默认关闭以保留终端原生
  文本选择）。之后即可点击行与面板、双击打开邮件、在任意面板上用滚轮，右键文件夹、账户或邮件
  弹出只含相关动作的菜单。在阅读面板拖动选择文本，按 **Ctrl+C** 复制并保留显示的换行。
  在阅读器上/下方拖动可自动滚动。在对话框（包括撰写）中，点击页脚提示即可执行其按键，
  点击列表行选择（再次点击确认），滚轮滚动列表，并可在设置、账户、联系人与撰写中点击字段。
  底部状态栏的动作提示同样可点击。
- **可选支持，不打扰你。** 打开 **设置 → 支持** 访问或复制 Tidemail 的 GitHub Sponsors 链接；
  **关于** 与 **支持** 是小型动画场景。正常使用时不会出现捐赠提示。

## 安装

Linux 与 macOS 提供 Intel 和 ARM 构建。Windows 构建为实验性；见下方
[Windows](#windows实验性)。

### Arch Linux

TideMail 在 AUR 上以 [`tidemail-bin`](https://aur.archlinux.org/packages/tidemail-bin) 提供，
打包了官方发行二进制、TideMail 图标与桌面项，使 TideMail 出现在应用启动器中
（在默认终端中打开）：

```bash
yay -S tidemail-bin
# 或
paru -S tidemail-bin
```

更新由你的 AUR 助手提供 —— `yay -Syu` 或 `paru -Syu` 会连同其他软件一起更新，
或用 `yay -S tidemail-bin` 只更新它。单纯 `pacman -Syu` 不会更新它：pacman 会跳过并非从
同步仓库安装的软件包。TideMail 会识别出这种情况，并提示你正确的命令，而不会尝试自行替换
属于 root 的二进制。

### Homebrew（Linux 与 macOS）

如果你使用 [Homebrew](https://brew.sh)，用以下命令安装：

```bash
brew install tidemail
```

### Nix

本仓库是一个 flake。无需安装即可运行：

```bash
nix run github:allisonhere/tidemail
```

安装：把该 flake 加为输入并使用 `inputs.tidemail.packages.${system}.default`
（或应用 `inputs.tidemail.overlays.default` 后使用 `pkgs.tidemail`），放进
`environment.systemPackages` 或 `home.packages`。你也可以运行
`nix profile install github:allisonhere/tidemail`。该包包含手册页、桌面项与图标，
并在 Linux 上把 `secret-tool`、`xdg-open`、`notify-send` 追加到 TideMail 的 `PATH` 末尾。
请通过 Nix 更新（`nix flake update` 或 `nix profile upgrade`），而不是应用内更新器。

`nix develop` 会打开一个带 Go、gopls、golangci-lint 与 delve 的 shell 用于开发 TideMail。

### FreeBSD

安装 `tidemail` 包：

```bash
pkg install tidemail
```

或从源码构建并安装：

```bash
cd /usr/ports/mail/tidemail
make install clean
```

### 其他平台

```bash
curl -fsSL https://raw.githubusercontent.com/allisonhere/tidemail/main/install.sh | sh
```

安装器默认写入 `~/.local/bin`，因此不应要求系统密码。若想要不同的可写目标，
在 `sh` 命令上设置 `INSTALL_DIR=/path/to/bin`。如果 `PATH` 中更靠前处有旧版 `tidemail`
仍会优先运行，安装器会尽可能移除它，或打印确切的清理命令。

在 Linux 上，安装器还会把 TideMail 加入应用启动器（`~/.local/share` 下的图标与桌面项），
在默认终端中打开。

安装器还在 `~/.local/share/man/man1` 放置手册页，使 `man tidemail` 可用。
该页内置于程序中：若你用别的方式安装，`tidemail man | man -l -` 可显示它，
`tidemail man > tidemail.1` 可保存供你安装。

你也可以从 [最新发行版](https://github.com/allisonhere/tidemail/releases/latest) 获取压缩包。

### Windows（实验性）

从 [最新发行版](https://github.com/allisonhere/tidemail/releases/latest) 下载
`tidemail-windows-x86_64.zip`（ARM 用 `-aarch64`），解压后在 Windows Terminal 或
PowerShell 中运行 `tidemail.exe`。须知：

- 不支持应用内更新；请手动下载每个新版本。
- 尚不支持系统钥匙串，因此密码与令牌以明文保存在
  `%USERPROFILE%\.config\tidemail\config.toml`。
- Windows 的测试不如 Linux 与 macOS 充分。请报告任何异常行为。

## 一屏三面板

左侧面板放账户与文件夹。右上方面板显示当前邮件列表。阅读面板在其下方，
所以打开邮件永远不会遮住收件箱的其余部分。

![三面板，主题选择器打开](images/tidemail.png)

用 `j` 与 `k` 移动。按 `Tab` 跨面板切换。忘记按键时随时按 `?`。
TideMail 把帮助界面内置于应用中，并支持搜索。

## TideMail 的一天

- 文件夹以树形显示。在左侧面板按 `n` 新建文件夹、`r` 重命名、`d` 删除所选、
  `H` 本地隐藏，`Shift+K` / `Shift+J` 在树中上移或下移：重排、移入展开的文件夹或移出父项；
  `>` 将其嵌套到上方文件夹（即使是空的），`<` 移回。`Enter` 或 `←` / `→` 折叠与展开
  含子文件夹的文件夹。在没有文件夹层级的服务器上，名称保持字面与扁平：`n` 在账户根创建，
  且不可嵌套。
- 停留在文件夹上可静默刷新过期缓存，按 `Enter` 或 `s` 立即获取，或按 `F` 同步所有文件夹。
- 用 `Space` 标记邮件，然后成组归档、移动、删除或更改已读状态。
- 按 `/` 跨账户搜索本地邮件缓存。
- 用 `*` 设置服务器端星标。下次同步会拾取 Gmail 与其他客户端的星标变化。
- 打开邮件按 `r` 回复、`Ctrl+R` 全部回复、`f` 转发，或 `Ctrl+U` 使用其退订头。

`Alt+D` 永久删除所选邮件，跳过废纸篓。它先询问，仅 `y` 确认。在 Gmail 上还会从
所有邮件与每个标签中移除，废纸篓中不留任何内容。确认后同样适用下方六秒撤销窗口。

删除、归档与移动在 TideMail 发送到服务器前等待六秒。`Ctrl+Z` 恢复最近排队的动作。
邮件立即从列表消失，并在切换文件夹、搜索与重载时保持隐藏；状态栏显示倒计时，
随后显示一个进行中的胶囊直到服务器确认。若服务器拒绝或在 90 秒内无响应，邮件带着错误返回。
除非该邮件已被移除，光标留在其邮件上。待处理的已读/未读与破坏性操作会锁定受影响邮件的冲突动作。
在冲突操作期间，邮箱/账户的「全部标为已读」会被阻止：待 TideMail 报告待处理操作后再重试。
带本地缓存错误的已确认删除保持隐藏，后续列表重载会重试缓存清理。

## 用正确的地址撰写

撰写从收件人（To）开始，只有一个发件地址，可直接输入。若有多个账户或附加地址，
则从发件人（From）开始，它充当发件人选择器。附加地址使用其账户的 SMTP 登录、草稿与签名。
回复时从原始 To 或 Cc 头中选择匹配地址；重新打开的草稿保留其选定地址。编辑账户可添加
逗号分隔的 **邮箱别名（Email Alias）**。

撰写正文中单独的 `⁂` 标记发送时会插入选定账户签名及引用文字的位置（默认在引用之前）。
移动它可改变位置，删除它则不带签名发送。草稿会保留它；没有标记的草稿（包括旧草稿）
发送时不添加签名。

收件人、抄送与密送会优先建议已保存的联系人。TideMail 随后补充在你已同步邮件中找到的地址。
你可以在应用内管理联系人，并通过 vCard 文件迁移。

TideMail 在你输入时保存草稿，并在账户服务器草稿箱保留一份，使 Gmail 与其他设备可见。
上传会等你停止输入，关闭草稿时立即上传。设为 PGP 签名或加密的草稿永不上传。
可在 **设置 → 编辑器 → 将草稿同步到服务器**（`sync_drafts = false`）关闭。
发送的邮件默认等待五秒，给 `Ctrl+Z` 重新打开的时间。若想邮件立即发出，把延迟设为 `0`。
失败的发送默认最多总计尝试三次；可在 设置 → 编辑器 修改上限。设为 `1` 可禁用重试。

在撰写面板按 `Alt+M` 可把它最大化到整个终端或恢复紧凑大小。新的撰写与重新打开的草稿
默认紧凑。

标准撰写编辑器支持 Shift 选择、剪贴板快捷键、撤销重做、按词移动与 Home/End。
若更喜欢 `dw`、`dd`、`:w`、`:q` 等命令，可在设置中开启 Vim 模式。
撰写正文在词边界软换行（长词与 URL 回退到按字符换行），而不会在邮件或已保存草稿中加入换行；
可在 设置 → 编辑器 → 按词边界换行 关闭。

## 邮件状态属于服务器

已读状态、星标、归档、移动与删除都通过 IMAP 同步。TideMail 保留本地 SQLite 缓存以提速与搜索，
然后在同步时与服务器核对。默认账户使用 IMAP IDLE，邮件随服务器通知即时到达
（`sync_minutes = 0`）；对需要轮询的服务器仍可设置间隔轮询，`-1` 表示仅手动。
若推送账户的服务器不支持 IDLE，TideMail 会提示，并每五分钟检查一次。

草稿存放在所选发件账户下。已发送邮件使用该账户的 SMTP 设置，并归档到其服务器端已发送文件夹；
Gmail 自身的 SMTP 归档会被检测到，以避免重复。TideMail 能识别常见的已发送、归档与废纸篓
文件夹名，包括 Gmail 标签。「全部标为已读」会更新服务器（含未缓存邮件）。增量同步以有界分页
处理积压，删除过滤器失败时保留本地邮件可用。

草稿保存是串行的；关闭或发送会等待待处理的持久化，保存失败时保持撰写打开。草稿拒绝普通
邮件选择、归档、移动与已读/星标动作。SMTP 提交允许最多十分钟上传，连接/认证设置为 30 秒。

## 搜索、链接与附件

全局搜索匹配已缓存邮件，并在你浏览结果时保持活动。要在 IMAP 服务器上查找未缓存邮件，
按 `/`，输入查询，再按 `Ctrl+G`。完成时状态栏显示 **Server search**。服务器搜索把查询当作
文本，每个文件夹最多获取 25 个匹配。用 `from:`、`to:`、`cc:` 或 `subject:` 把缓存搜索中的词
限定到某个邮件头（`to:` 也涵盖 Cc，对共享收件箱有用），把操作符与自由词和 `#tag` 组合，
含空格的名称用引号。TideMail 记住最近 30 次搜索：空搜索框会列出它们，`↑`/`↓` 打开按已输入
内容过滤的列表，`Tab` 补全，`Ctrl+D` 忘记一条。内容面板可查找打开邮件中的文本、遍历链接、
复制可视选择，并把附件保存到你选择的文件夹。

收据把项目描述、数量与金额对齐显示，包括合并单元格的合计。较窄的阅读面板则显示带标签的记录，
使价格仍与其项目关联。

新闻简报卡片保持成组 —— 每张图片挨着其标题、描述与按钮 —— 相邻卡片之间有细线分隔。

TideMail 把 HTML 邮件渲染为终端文本。在支持 Kitty 图形协议的终端（Ghostty、Kitty、Rio）上，
邮件内嵌的图片（CID 部分、内联 data URI 与 content-location 引用）会作为真实位图在阅读面板内联绘制，
随文档滚动。它们按面板与发件人指定的宽高适配而不拉伸或放大，并在你更改终端字号后重新布局。
图片在你停留在某封邮件上后于后台加载，因此浏览列表保持流畅。出于隐私，远程图片在你按 `i` 前
保持拦截，`i` 会为正在阅读的邮件加载它们；`[display] images = "off"` 到处强制文本占位符。
在不支持图形协议的终端上，每张图片都会变成带标签的文本占位符。

选择 **设置 → 显示 → 阅读 → 图片**（`Auto` 或 `Off`）并按 `Ctrl+S` 保存。更改立即生效；
远程图片仍需 `i` 加载。该设置还会显示是否支持内联图片。

TideMail 从终端环境选择图形模式，并能自动识别 Herdr。若一无所获（例如在另一个终端复用器内），
它会在启动时询问终端是否支持 Kitty 图形并在支持时使用，因此无需任何配置。若在支持图形的终端中
图片仍显示为文本占位符，可用 `TIDEMAIL_IMAGE_PROTOCOL=kitty` 强制指定（`none` 关闭图形），
例如 `TIDEMAIL_IMAGE_PROTOCOL=kitty tidemail`。

**foot 与 WezTerm：目前不支持内联图片。** TideMail 在这些终端使用文本占位符。foot 支持
Sixel 图片，但 TideMail 的渲染器需要 Kitty Unicode 占位符；WezTerm 不支持这些占位符。
邮件文本与附件保存仍可用。

完整邮件头只需 `Ctrl+E`，SPF、DKIM 与 DMARC 结果会以颜色标出。`Ctrl+O` 显示完整邮件源码，可复制。

## Thunderbird / IMAP 标签

按 `e` 修正邮件的分类。分类选项包括 重要（Important）、工作（Work）、个人（Personal）、
待办（To Do）与稍后（Later）。用 `Enter` 选择某项会同时把其 Thunderbird 兼容标签保存到
邮件服务器。已勾选的选项表示已保存；`Space` 切换标签而不移除其他分配。同步后已有的自定义标签
会出现在相同选项中。更改需要连接与服务器支持。AI/JEV 不会自动发布标签。

用 `#tag`（包括 `#"To Do"`）按关键词或名称查找标签。自定义名称与颜色对每个客户端是本地设置；
在 **设置 → 显示 → 标签名称与颜色** 编辑已发现的标签。在 **标签样式** 下选择 **标签图标** 可获得
彩色、类 Thunderbird 的标签字形，禁用图标时显示 `#`。现有外观设置保持不变。标签也会出现在内容面板
日期与发件人下方；用 **设置 → 显示 → 邮件标签** 下的 **在邮件头显示标签** 仅隐藏该行。
见 [用户指南](docs/guide.md#thunderbird--imap-mail-tags)。

会话归组（`g`）现在使用可展开的邮件行：`▸` / `▾` 标记父项，子项在发件人与主题列带淡色树形连接线。
`Enter` 展开/折叠父项；在子项或单封邮件上则打开阅读器。`Right` / `l` 或 `Tab` 打开任意选中邮件
（包括父项）。每行只预览其自身邮件。删除、归档、移动、星标与 `Space` 只影响该邮件；仍支持显式多选。
折叠的会话显示聚合未读状态；`x` 在任一未读时把所有成员标为已读，否则全部标为未读。展开的父项与子项
只显示与切换自身已读状态。把未读邮件标为已读会前进到下一个可见行；标为未读则不会。确认与重载会保留
该下一目标，而折叠的已读动作会保持会话关闭。显式选择逐条切换且不前进。展开状态在同一视图刷新后保留；
被动选择跟随邮件身份。仅未读仍隐藏已读历史。见 [可展开会话](docs/guide.md#expandable-conversations)。

开启 **聚焦行** 时，上/下移动阅读高亮。关闭时，上/下滚动一行。在底部再次按下会选中第一条 LINKS 条目。
方向键随后在条目间移动且不循环；从第一条按上会清除选择，再按上则恢复滚动。无论哪种模式，选中的
LINKS 条目都会保留高亮与箭头。

`o` 或 `Enter` 打开选中的 LINKS 条目，或刻意用键盘聚焦的可见链接。新邮件开始时没有选中链接。
点击 LINKS 条目只会选中而不打开；普通正文点击与滚动从不打开链接。`Ctrl+B` 在浏览器中查看整封邮件。
设置了 设置 → 通用 的 **浏览器命令** 时，这些操作会使用它。

在浏览器中查看（`Ctrl+B`）可从邮件列表或阅读面板触发。它获取原始邮件而不标为已读，并把其 HTML 作为
私有本地 `.html` 文件在浏览器中打开：设置了 设置 → 通用 的 **浏览器命令** 时使用它，否则使用系统默认
（Linux 上为 `xdg-open`）。没有 HTML 的邮件会显示状态消息。链接会保留。远程内容被拦截，因此打开邮件
不会加载追踪像素：远程图片、脚本、框架、样式表与网络字体都会被排除，状态行会报告丢弃了多少远程图片。
立即再按 `Ctrl+B` 可在加载远程图片的情况下重新打开邮件；这会告诉发件人邮件已被打开，因此只在你要求时发生。
内嵌 CID 图片不会被导出。导出写入系统临时目录下按用户区分的私有文件夹，并在一个小时后自动删除
（TideMail 启动时也会清理较早的）。

含终端控制符或 Unicode 行/段分隔符的链接目标会被拒绝，链接标签保持单行。显示的邮件中的裸回车会被移除，
而 CRLF 换行保留。

开启 **可点击链接** 时，阅读器的 **LINKS** 部分使用锚文本或图片描述。`Ctrl+N` / `Alt+N` 与 `Alt+P`
移动可见选择并滚动到可见。第一次「下一个」选中第一条，第一次「上一个」选中最后一条。`o` 或 `Enter`
打开所选目标；在没有文本选择时，在 LINKS 行上按 `Ctrl+C` 复制其完整 URL。邮件动作显示为
`[mailto: 描述]`，使用源邮件的账户打开 TideMail 的撰写界面（统一收件箱中亦然）。若该账户不可用，
则回退到你的默认发件人。收件人、主题与正文可预填；发送时签名会插入 `⁂` 标记处。在你选择发送前不会发出任何内容。
每个条目在括号中显示真实目标主机；若标签所命名的站点与链接实际指向不同，会以 `!` 标记，
因此标签无法隐藏链接去向。HTML 资源与元数据 URL 会被排除在 LINKS 之外，仅包裹隐藏或 1x1 追踪像素的链接也如此。

## 可选 AI 工具

若想要邮件摘要与撰写校对，可连接 OpenAI、Claude、Gemini 或本地 Ollama 服务器。
TideMail 还能把自然语言的邮件规则变成本地过滤器，对每封邮件无需 AI 调用即可运行。

在你配置服务商前，AI 保持关闭。

## 实验性插件

TideMail 可以从 `$XDG_CONFIG_HOME/tidemail/plugins/`（`XDG_CONFIG_HOME` 未设置时为
`~/.config/tidemail/plugins/`）运行外部插件。插件接收邮件元数据，绝不接收正文，并可添加批注，
如 `needs_reply=true` 或 `category=shipping`。TideMail 用这些批注生成标签与诸如 **待你处理** 的视图，
同时保留原始插件输出以供检查。在邮件上按 `e` 可在本地修正其分类；插件重跑不会抹去你的修正。
当 TideMail 自身发现退订选项时，结果卡片可提供 `u`；插件永远拿不到该链接，且 TideMail 在动作前仍会
显示其通常的确认。报告插件（在 **插件（实验性）** 中按 `enter`）可向 TideMail 提出只读问题，如邮件量
或分类总计，并显示答案；它们永远看不到邮件正文，也拿不到数据库访问。插件还可打开 **界面**（TideMail 在
自己的窗口与主题中绘制的列表与表单），或在你一次性批准后把终端交给某个程序；见
[插件界面](docs/plugins/ui.md)。**Theme Studio** 由本仓库构建，用界面来管理你的
[自定义主题](docs/themes.md#theme-studio)。

在 **设置 → 插件** 中直接管理已安装插件。选中一个插件按 `s` 在右侧面板编辑其设置。

安装插件：打开 **设置 → 插件** 按 `b` 浏览官方
[TideMail 插件集合](https://github.com/allisonhere/tidemail-plugins)：`i` 安装、`u` 更新、`x` 移除。
TideMail 先显示权限并校验下载的校验和。你也可以手动把插件二进制与 `plugin.toml` 拷贝进插件目录。
完整用户指南见 [docs/guide.md](docs/guide.md#plugins-experimental)。

若你在编写插件，请从 [插件 API 入门](docs/plugins/getting-started.md) 开始，再看
[开发者工具指南](docs/plugins/developer-tools.md) 了解 `scaffold → build → validate → test` 流程，
并参考 [协议](docs/plugins/protocol.md)、[清单](docs/plugins/manifest.md) 与
[权限](docs/plugins/permissions.md) 参考。报告与只读查询见 [queries](docs/plugins/queries.md) 与
[analytics](docs/plugins/analytics.md)。完整本地示例见 [examples/plugins/example](examples/plugins/example/)
与 [examples/plugins/analytics](examples/plugins/analytics/)。
[PGP 插件](https://github.com/allisonhere/tidemail-plugins/tree/main/plugins/pgp) 展示了
`message_raw` 与 `message_compose` 权限。拥有 `contacts_read` 权限的插件可作为外部地址簿：
在 `[contacts] provider` 中命名它，并在收件人字段按 `Ctrl+T`。

## 值得学习的按键

| 按键 | 动作 |
|---|---|
| `j` / `k` | 下移 / 上移 |
| `PgDn` / `PgUp`、`Shift+J` / `Shift+K` | 在邮件列表与阅读面板中下翻 / 上翻一页 |
| `Ctrl+J` / `Ctrl+K` | 邮件列表有焦点时，把打开的邮件滚动一行 |
| `Tab` / `Shift+Tab` | 在面板或撰写字段间切换 |
| `Up` / `Down`（撰写头） | 在 发件人、收件人、抄送、密送 与 主题 间移动 |
| `Enter` | 展开/折叠会话父项；打开子项、单封邮件、草稿或选择器；立即同步文件夹 |
| `c` | 撰写 |
| `r` / `f` | 从阅读面板回复或转发 |
| `Space` | 选择邮件以批量操作 |
| `a` / `m` / `d` | 归档、移动或删除（移动选择器中 `/` 可模糊筛选文件夹） |
| `Alt+D` | 永久删除，跳过废纸篓（先询问；仅 `y` 确认） |
| `G` | 跳转到文件夹：模糊筛选所有文件夹并跳转 |
| `x` | 折叠：切换会话；展开/单条：切换邮件。标为已读后前进；显式选择逐条切换不前进 |
| `*` | 切换 IMAP 星标 |
| `/` | 搜索已缓存邮件 |
| 邮件搜索中 `Ctrl+G` | 为当前查询搜索邮件服务器 |
| `Ctrl+Z` | 取消仍在延迟中的发送，或撤销排队的邮件操作 |
| `O` | 打开发件箱 |
| `Ctrl+U` | 阅读时退订；撰写时切换发件人 |
| `Alt+F` / `Ctrl+R` | 撰写时附加文件；移除最后一个附件 |
| `Ctrl+D` | 从打开的邮件保存附件（从下载文件夹开始；可在 设置 → 通用 设置） |
| `Ctrl+E` | 显示或隐藏完整邮件头 |
| `Ctrl+O` | 查看邮件源码（`c` 复制） |
| `Ctrl+B` | 在浏览器中查看整封邮件（远程内容被拦截） |
| `i` | 为打开的邮件加载被拦截的远程图片 |
| `M` / `S` / `T` | 账户、设置或主题 |
| 账户表单中 `Ctrl+L` | 查找 Custom 账户的邮件服务器 |
| 账户中 `Space` | 把高亮账户标为 `★ [默认]` —— 新邮件的发件人 |
| 账户中 `Shift+J` / `Shift+K` | 把高亮账户在列表中下移 / 上移 |
| `:` / `Ctrl+P` | 命令面板 |
| `?` | 可搜索帮助 |
| `q` | 退出 |

## 第一个账户

按 `M` 添加账户。在第一行输入地址。对于 **Custom** 账户，移到下一行会从该地址的域名查找
服务器设置。TideMail 尝试 DNS SRV 记录、已知 MX 服务商以及该域名的 HTTPS 自动配置文件。
保存前用 `Ctrl+S` 检查设置；查找不会连接或保存。`Ctrl+L` 重复查找并替换服务器设置。
更改或清空地址会移除其上次查找产生的设置，同时保留你自行编辑的服务器值。

Gmail、Outlook、Yahoo 与 iCloud 内置了服务器设置。Gmail、Yahoo 与 iCloud 需要应用专用密码。
Outlook 可用 OAuth 登录；Gmail 的 OAuth 在 Google 审核待定期间暂不可用（见下）。任何其他
IMAP/SMTP 服务器（包括本地部署的 Microsoft Exchange Server）都使用 **Custom** 加用户名与密码。

TideMail 在 Linux 上把密码、AI 密钥与 OAuth 刷新令牌存于 libsecret，在 macOS 上存于钥匙串。
若 Linux 上缺少 `secret-tool`，或 macOS 上 `security` 无法访问已解锁的钥匙串，TideMail 会回退到
`~/.config/tidemail/config.toml`，因此请保护该文件。

无头邮件命令也会把轮换后的 OAuth 刷新令牌保存到钥匙串；若存储失败，认证会报错。

### 使用 OAuth 的 Gmail

在 TideMail 的 Google 应用等待审核期间，Google OAuth 暂不可用。账户表单与安装器都会提示这一点。
请改用 Google 应用专用密码；已保存的 Gmail OAuth 账户保持不变。

维护者与源码构建开发者：审核与发布清单见
[Google OAuth 注册与发布设置](docs/google-oauth.md)。

### Outlook

服务商 **Outlook** 涵盖 **Outlook.com、Hotmail 与 Microsoft 365 / Exchange Online**。
Microsoft 已取消这些服务的基本认证，因此账户用 OAuth 登录 —— 但无需任何设置：
TideMail 使用 Thunderbird 的共享公共客户端。添加账户，保持 **认证** 行为 *OAuth*，按 `Ctrl+O`，
打开复制的 URL，批准，并把浏览器最终落到的 `https://localhost/?code=…` URL 粘贴进 **代码** 字段。
把 `TIDEMAIL_MS_CLIENT_ID` 设为你自己的 Azure 应用即可改用设备代码流程。M365 工作/学校邮箱
需要管理员启用 IMAP（`Set-CASMailbox -ImapEnabled $true`）。

### 本地部署的 Exchange Server

自托管 Exchange 服务器（2016/2019/SE）**不是** Outlook 服务商 —— 它不使用微软云端登录。
请用 **Custom** 服务商，填入你服务器的 IMAP/SMTP 主机名以及常用用户名和密码；本地 Exchange
仍接受基于 TLS 的基本认证。TideMail 无法连接已禁用基本认证、要求 NTLM 或 Kerberos（GSSAPI）的
本地服务器。

### 共享邮箱（委派访问）

你通过委派访问的 Microsoft 365 共享邮箱（自身无登录）可以在 IMAP 上接受其自身地址，
同时在 SMTP 上需要你自己账户的登录。在账户表单中设置 **SMTP 用户**（或 `config.toml` 中的
`smtp_user`）为你的登录名；它仅覆盖 SMTP 的 `user`，因此 IMAP 仍使用共享地址。普通账户留空即可
—— 会回退到 `user`。

```toml
theme = "lavender-fields-forever"
# 当 theme = "match-system" 时，用以下项跟随桌面浅色/深色设置：
# theme_light = "catppuccin-latte"
# theme_dark = "catppuccin-mocha"
# 新邮件的发件账户，以及启动时聚焦的账户。
# 保存账户 id，因此重命名或重排永远不会移动它。省略则
# TideMail 使用下方第一个账户。可在账户中用 Space 设置。
default_account = "8f43c9e644384bd5a25a27ff0d9c2701"

[display]
send_delay_seconds = 5
send_max_attempts = 3  # 总尝试次数；1 禁用自动重试
compose_vim = true
compose_word_wrap = true  # 撰写文字按词换行（默认）；false 在边缘换行
reply_focus_body = false  # true：回复与全部回复从正文开始而非邮件头
sync_drafts = true  # 把草稿上传到账户草稿箱（默认）；false 仅保存在本机
images = "auto"  # "auto"（内联 + 拦截远程）或 "off"（文本占位符）

[[account]]
id = "8f43c9e644384bd5a25a27ff0d9c2701" # 由 TideMail 生成；请勿复制或编辑
name = "Personal"
imap_host = "imap.example.com"
imap_port = 993
imap_tls = true
smtp_host = "smtp.example.com"
smtp_port = 587
smtp_tls = true
user = "mira@example.com"
from = "Mira Chen <mira@example.com>"  # 可选，但仅有名称不是地址
aliases = "Work <mira@work.example>, mira@another.example" # 额外发件地址
signature = """
Mira
Sent with TideMail"""
sync_minutes = 0  # 通过 IMAP IDLE 推送；N 每 N 分钟轮询，-1 仅手动
```

签名是账户表单中的多行框，因此 `Enter` 会换行，无需记住转义；手动编辑文件也可以，
且 TOML 多行字符串比 `\n` 转义更易读。

若需要格式化签名，在账户表单中设置 **HTML 签名**（或 `signature_html_file = "~/signature.html"`）
指向一个 `.html` 文件。其内容成为邮件 HTML 部分的签名；上方文本签名仍作为纯文本部分。
在该行按 `Alt+F` 浏览文件。只接受不含脚本、框架或表单的 HTML 文件。

`[[account]]` 块的顺序就是账户在各处出现的顺序：侧栏、账户列表以及撰写中的 `Ctrl+U` 发件人选择器；
每个账户的附加地址跟随其默认发件地址。可在此处或 **账户** 中用 `Shift+J`、`Shift+K` 重排。

配置位于 `~/.config/tidemail/config.toml`。TideMail 把 SQLite 缓存放在
`~/.local/share/tidemail/mail.db`，除非 `XDG_DATA_HOME` 指向别处。每个账户生成的 `id` 是其永久内部标识，
因此显示名可安全更改或共享。TideMail 会自动补齐缺失的 ID，并先在配置旁写入一次性 `.pre-account-ids.bak` 副本。
配置格式错误时 TideMail 拒绝启动并打印确切的修复路径，而不会加载可能覆盖真实设置的默认值。

## 构建

TideMail 需要 Go。克隆仓库、构建并运行二进制：

```bash
git clone https://github.com/allisonhere/tidemail
cd tidemail
go build -o tidemail .
./tidemail
```

运行测试：

```bash
go test ./...
```

## 支持 TideMail

TideMail 免费且采用 MIT 许可，由一个人构建与维护。若它为你节省了时间，你可以帮助它持续下去：

- **[在 GitHub 上赞助](https://github.com/sponsors/allisonhere)**，一次性或每月。它用于支付测试账户、
  OAuth 应用审核，以及修复与新功能所投入的时间。
- **给仓库加星** 并告诉一位仍生活在终端里的朋友。传播与金钱同样重要。
- 在 [issues](https://github.com/allisonhere/tidemail/issues) 或
  [discussions](https://github.com/allisonhere/tidemail/discussions) 中 **报告缺陷并分享想法**。

应用中，**设置 → 支持** 有相同链接。使用约一周后会出现一次友好提醒；可在
**设置 → 显示 → 支持提醒**（配置中 `support_reminder = false`）关闭。

## 底层实现

[Bubble Tea](https://github.com/charmbracelet/bubbletea) 运行应用循环。
[Lipgloss](https://github.com/charmbracelet/lipgloss) 负责终端布局与颜色。

你可以把两部分作为独立 Go 库复用：

- [ripple](https://github.com/allisonhere/ripple)，撰写编辑器
- [tideui](https://github.com/allisonhere/tideui)，多面板 TUI 工具包

![TIDE logo](images/TIDE-small.png)

语法检查可在保留可编辑撰写文本的同时用 Esc 取消。语法检查期间按 Ctrl+C 或 Ctrl+Q 会取消并走通常的退出流程。
迟到的语法结果会被忽略；待处理的草稿持久化仍受保护。OAuth 刷新按账户独立运行。畸形的 COPY 确认会触发一次
新连接的源清理尝试而不重复 COPY；若清理失败，TideMail 报告已完成的复制与未确认的移除。

缓存删除与「待你处理」忽略/恢复写入是原子的。失败的「待你处理」撤销会保留历史以便重试。

OAuth 需要加密的 IMAP 与 SMTP 连接（包括 localhost）。启用 IMAP TLS 与 SMTP TLS（STARTTLS），
或使用 465 端口的 SMTP 隐式 TLS。
