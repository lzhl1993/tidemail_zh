package i18n

// hintWords maps the short English action words used in key-hint strips (the
// trailing "move  select  tags ..." text) to Chinese. They are matched on word
// boundaries inside a hint line so punctuation and spacing are preserved.
var hintWords = [][2]string{
	{"toggle/sync", "切换/同步"},
	{"expand/collapse", "展开/折叠"},
	{"select", "选择"},
	{"copy", "复制"},
	{"reply", "回复"},
	{"all", "全部"},
	{"fwd", "转发"},
	{"headers", "邮件头"},
	{"source", "源码"},
	{"links", "链接"},
	{"images", "图片"},
	{"find", "查找"},
	{"back", "返回"},
	{"move", "移动"},
	{"sync", "同步"},
	{"new", "新建"},
	{"rename", "重命名"},
	{"delete", "删除"},
	{"hide", "隐藏"},
	{"tags", "标签"},
	{"read", "已读"},
	{"star", "星标"},
	{"archive", "归档"},
	{"line", "行"},
	{"decrypt", "解密"},
	{"history", "历史"},
	{"complete", "补全"},
	{"finish", "完成"},
	{"exit", "退出"},
	{"edit", "编辑"},
	{"open Outbox", "打开发件箱"},
	{"search servers", "搜索服务器"},
	{"accounts", "账户"},
	{"settings", "设置"},
	{"search", "搜索"},
	{"help", "帮助"},
	{"command", "命令"},
}

// THint translates the action words inside a key-hint strip, leaving the
// key names and spacing untouched.
func THint(s string) string {
	if !Enabled || s == "" {
		return s
	}
	out := s
	for _, kv := range hintWords {
		out = replaceWord(out, kv[0], kv[1])
	}
	return out
}
