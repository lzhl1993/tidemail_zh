package i18n

import "testing"

func TestT(t *testing.T) {
	cases := map[string]string{
		"Inbox":     "收件箱",
		"Settings":  "设置",
		"Outbox":    "发件箱",
		"Archive":   "归档",
		"Accounts":  "账户",
	}
	for in, want := range cases {
		if got := T(in); got != want {
			t.Errorf("T(%q) = %q, want %q", in, got, want)
		}
	}
	if got := T("Some Unregistered Log Line"); got != "Some Unregistered Log Line" {
		t.Errorf("unknown string should pass through, got %q", got)
	}
}

func TestTranslateWords(t *testing.T) {
	cases := map[string]string{
		"Inbox":          "收件箱",
		"Work/Projects":  "Work/Projects", // no known words, unchanged
		"Inbox/Sent":     "收件箱/已发送",
		"Trash (hidden)": "废纸篓（已隐藏）",
	}
	for in, want := range cases {
		if got := TranslateWords(in); got != want {
			t.Errorf("TranslateWords(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnabledOff(t *testing.T) {
	Enabled = false
	defer func() { Enabled = true }()
	if got := T("Inbox"); got != "Inbox" {
		t.Errorf("with Enabled=false, T should return input, got %q", got)
	}
}
