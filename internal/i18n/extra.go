package i18n

// This file holds the longer prose translations used by the settings hints,
// compose/reading chrome and the help page. Keeping them separate from the
// short UI labels in translations.go makes them easier to review and extend.

func init() {
	for k, v := range extraTranslations {
		translations[k] = v
	}
}

var extraTranslations = map[string]string{
	// ----- Settings field hints (fieldHintEN) -----
	"Auto shows embedded images where supported; Off uses text placeholders. Remote images stay blocked until i.": "自动在支持的地方显示内嵌图片；关闭则用文字占位。远程图片在按 i 前仍会被拦截。",
	"leave blank to use the system default browser":                                                               "留空则使用系统默认浏览器",
	"where saving attachments and logs starts; blank = your system Downloads folder":                              "保存附件和日志的起始目录；留空 = 系统下载文件夹",
	"larger bodies need more memory; default is 10 MiB":                                                           "正文越大越耗内存；默认 10 MiB",
	"max columns for article text; 0 = no limit (e.g. 80, 100)":                                                   "正文最大列宽；0 = 不限制（如 80、100）",
	"1–10 total tries, including the first; 1 disables retries; retries wait 1 minute":                            "总尝试次数 1–10（含首次）；1 表示不重试；重试间隔 1 分钟",
	"grace period to take back a send with ctrl+z; 0 = send immediately":                                          "可用 ctrl+z 撤回发送的宽限时间；0 = 立即发送",
	"Contacting provider...": "正在连接服务商…",
	"Connection OK.":         "连接正常。",
	"Checks the current draft with the live provider.":                                               "用当前服务商实时检查草稿。",
	"Only the active provider key is used.":                                                          "仅使用当前启用的服务商密钥。",
	"Local Ollama endpoint.":                                                                         "本地 Ollama 地址。",
	"← → or space to pick model":                                                                     "← → 或空格选择模型",
	"Directory for exported markdown summaries.":                                                     "导出 markdown 摘要的目录。",
	"leave blank to use the built-in palette for this theme":                                         "留空则使用该主题的内置配色",
	"comfortable adds vertical spacing in lists; compact fits more rows on small terminals":          "舒适模式在列表增加纵向间距；紧凑模式在小终端容纳更多行",
	"square or round corners for the pane borders":                                                   "面板边框使用直角或圆角",
	"enable ctrl+n / ctrl+p to select links in article content; o opens selected link":               "启用 ctrl+n / ctrl+p 在正文中选择链接；o 打开所选链接",
	"strip bare URLs from the article body text":                                                     "从正文中移除裸露的网址",
	"highlight the current readable line in the content pane":                                        "在内容面板高亮当前阅读行",
	"show a single friendly note about supporting TideMail after about a week of use; never repeats": "使用约一周后显示一次支持 TideMail 的友好提示；不会重复",
	"← → step through themes; T opens the picker, grouped by family with search":                     "← → 逐一切换主题；T 打开选择器（按系列分组，可搜索）",
	"theme match-system uses while the desktop is in light mode":                                     "桌面为浅色模式时 match-system 使用的主题",
	"theme match-system uses while the desktop is in dark mode":                                      "桌面为深色模式时 match-system 使用的主题",
	"show pane titles and shortcuts above content; when off, both move to the status line":           "在内容上方显示面板标题和快捷键；关闭后二者移到状态栏",
	"show a message's tags below its date and sender in the content pane":                            "在内容面板中于日期和发件人下方显示邮件标签",
	"show the Needs You view in the sidebar; when off, only the row is hidden":                       "在侧栏显示待你处理视图；关闭后仅隐藏该行",
	"show the Waiting on Them view in the sidebar; when off, only the row is hidden":                 "在侧栏显示等待对方视图；关闭后仅隐藏该行",
	"draw a soft drop shadow behind modal overlays":                                                  "在弹层背后绘制柔和投影",
	"let your terminal's background opacity show through the theme background (kitty, Ghostty and others with opacity set); off keeps the background solid": "让终端背景透明度透过主题背景（kitty、Ghostty 等已设置透明度的终端）；关闭则背景保持不透明",
	"← → to compare Pills (Square/Round/None), Compact, Plain, Glyph Pills (Round), and Tag icons; Round and Tag icons need a Nerd Font":                    "← → 对比 胶囊（方形/圆形/无）、紧凑、朴素、字形胶囊（圆形）与标签图标；圆形和标签图标需 Nerd 字体",
	"show the sender's name in a column before the subject in the message list":                                                                             "在邮件列表的主题前以一列显示发件人名称",
	"group related replies into one optional conversation row":                                                                                              "将相关回复归组为一条可选的会话行",
	"show new mail from background sync; one-message Linux notifications add Mark Read, Delete, and Read actions":                                           "显示后台同步的新邮件；单条 Linux 通知附带\"标为已读、删除、阅读\"操作",
	"click to select folders, messages, and links; turns off the terminal's native click-drag text selection while on":                                      "点击选择文件夹、邮件和链接；开启时会关闭终端原生的拖选文字功能",
	"enter or c copies the command": "回车或 c 复制命令",

	// ----- Toggle state words -----
	"on":  "开",
	"off": "关",

	// ----- Settings row labels -----
	"Theme":              "主题",
	"Dates":              "日期格式",
	"Layout density":     "布局密度",
	"Pane corners":       "面板边角",
	"Tag style":          "标签样式",
	"Images":             "图片",
	"← Back to sections": "← 返回分区列表",
	"Provider":           "服务商",

	// ----- Picker option values -----
	"Comfortable": "舒适",
	"Square":      "直角",
	"Round":       "圆角",
	"Relative":    "相对",
	"Absolute":    "绝对",
	"None":        "无",
	"Auto":        "自动",
	"Off":         "关",

	// ----- Soft-panel footer hint descriptions -----
	"sections":      "分区",
	"section":       "分区",
	"save":          "保存",
	"save settings": "保存设置",
	"cancel":        "取消",
	"discard":       "放弃",
	"change":        "更改",
	"field":         "字段",
	"next":          "下一个",
	"edit":          "编辑",
	"select":        "选择",
	"copy":          "复制",
	"copy link":     "复制链接",
	"action":        "操作",

	// ----- Compose field labels & hints -----
	"To":            "收件人",
	"CC":            "抄送",
	"BCC":           "密送",
	"Subject":       "主题",
	"From":          "发件人",
	"attachments":   "附件",
	"send":          "发送",
	"commands":      "命令",
	"sender":        "发件人",
	"templates":     "模板",
	"spell":         "拼写",
	"grammar":       "语法",
	"find":          "查找",
	"replace":       "替换",
	"hide replace":  "隐藏替换",
	"accept":        "接受",
	"normal":        "普通",
	"choose sender": "选择发件人",
	"pick sender":   "选择发件人",
	"cut":           "剪切",
	"put":           "粘贴",
	"yank":          "复制",
	"undo":          "撤销",
	"fields":        "字段",
	"prev":          "上一个",
	"remove":        "移除",
	"run":           "运行",

	// ----- Compose placeholders / extra hints -----
	"cc (optional)":  "抄送（可选）",
	"bcc (optional)": "密送（可选）",
	"maximize":       "最大化",
	"restore":        "还原",

	// ----- Reading / content pane headers -----
	"Date":                       "日期",
	"Reply-To":                   "回复至",
	"Message-ID":                 "邮件ID",
	"Draft":                      "草稿",
	"Saved: ":                    "已保存：",
	"  To:   (no recipient yet)": "  收件人：（尚无收件人）",
	"Attachments":                "附件",

	// ----- Inline settings action hints -----
	"view, add, or remove words you taught spell check":         `查看、添加或移除你教给拼写检查的词`,
	"launch updated Tidemail":                                   `启动更新后的 TideMail`,
	"unset colors follow the theme":                             `未设置的颜色跟随主题`,
	"rename discovered tags and choose their colors by account": `重命名发现的标签并按账户选择其颜色`,
	"review errors and status messages":                         `查看错误和状态消息`,

	// ----- Inline field hints (addFieldHint literals) -----
	"Plain theme: using text placeholders.":                                                                 `朴素主题：使用文字占位符。`,
	"Terminal: inline images supported.":                                                                    `终端：支持内联图片。`,
	"Terminal: inline images unsupported; using text placeholders.":                                         `终端：不支持内联图片；使用文字占位符。`,
	"Wraps compose text between words instead of mid-word. Display only; your message text is not changed.": `按词而不是词中断行显示撰写文字。仅影响显示，不改变邮件正文。`,
	"Reply and Reply All start with the caret in the message body, above the quote, instead of on the first header field. Forward still starts at To.":   `回复和全部回复从正文中引用之上开始，而不是首个邮件头字段。转发仍从 To 开始。`,
	"Saves your drafts to the account's Drafts folder, so Gmail and your other devices show them. Drafts set to PGP sign or encrypt are never uploaded.": `将草稿保存到账户的草稿箱，使 Gmail 和其他设备可见。设为 PGP 签名或加密的草稿永不上传。`,
	"Shows an optional Regex toggle in compose Find. Searches stay literal until you enable it in the search bar.":                                       `在撰写查找中显示可选的正则开关。未在搜索栏启用前按字面搜索。`,

	// ----- Update / plugin / support / about status text -----
	"Tag colors":           `标签颜色`,
	"Tag names and colors": `标签名称与颜色`,
	"Check now":            `立即检查`,
	"View Logs":            `查看日志`,
	"Status":               `状态`,
	"not checked yet":      `尚未检查`,
	"No changelog is bundled with this build.": `此版本未包含更新日志。`,
	"No plugins installed.":                    `未安装插件。`,
	"Applies to the interactive tidemail cli menu and wizard only. Scripted commands, --json, and agent runs ignore these.": `仅适用于交互式 tidemail cli 菜单和向导。脚本命令、--json 和代理运行会忽略这些。`,
	"Support Tidemail":                           `支持 TideMail`,
	"Tidemail is free and open source.":          `TideMail 免费且开源。`,
	"If it makes email a little better for you,": `如果它让你的邮件体验好了一点点，`,
	"you can support continued development.":     `你可以支持它的持续开发。`,
	"Thank you for supporting Tidemail -allie":   `感谢你支持 TideMail -allie`,
	"Copy link":                       `复制链接`,
	"Buy me a coffee":                 `请我喝杯咖啡`,
	"Thanks for taking a look -allie": `感谢你的试用 -allie`,
	"Thanks -allie":                   `感谢 -allie`,
	"your mail, your rules":           `你的邮件，你的规则`,

	// ----- Update status labels -----
	"checking for Tidemail updates...": `正在检查 TideMail 更新…`,
	"Tidemail update dismissed":        `已忽略 TideMail 更新`,
	"Tidemail update available":        `有可用的 TideMail 更新`,
	"downloading Tidemail update...":   `正在下载 TideMail 更新…`,
	"installing Tidemail update...":    `正在安装 TideMail 更新…`,
	"Tidemail update installed":        `TideMail 更新已安装`,
	"admin permission required":        `需要管理员权限`,
	"update failed":                    `更新失败`,
}
