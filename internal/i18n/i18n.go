// Package i18n provides a lightweight translation layer for TideMail's
// user-facing strings. It maps English source strings to Simplified Chinese
// translations at render time, so the rest of the codebase can keep using
// plain English literals while the UI is displayed in Chinese.
//
// The translation is intentionally a flat lookup table: callers wrap a string
// with T("English") and get the Chinese text back (or the original string when
// no translation is registered). This keeps the change surface small and lets
// English-only strings (log lines, format specifiers, tests) pass through
// untouched.
package i18n

import "strings"

// Enabled controls whether T actually translates. It defaults to true so the
// Chinese build displays Chinese out of the box. Set it to false to get the
// original English strings back (useful for debugging).
var Enabled = true

// T returns the Chinese translation of s when one is registered, otherwise s.
func T(s string) string {
	if !Enabled {
		return s
	}
	if v, ok := translations[s]; ok {
		return v
	}
	return s
}

// TF is like T but applies the translation to a format template before
// formatting. Use it for strings that contain %-verbs, e.g.
// TF("%d selected", n).
func TF(format string, args ...any) string {
	return sprintf(T(format), args...)
}

// Has reports whether s has a registered translation.
func Has(s string) bool {
	_, ok := translations[s]
	return ok
}

// TranslateWords replaces whole-word occurrences of known English terms inside
// s with their Chinese equivalents. It is used for paths, breadcrumbs and other
// compound labels where the individual words are stable ("Work/Projects/Alpha")
// but the whole string is not in the table. Longer keys are tried first so
// multi-word terms win over their sub-words. Common status suffixes such as
// " (hidden)" are translated too.
func TranslateWords(s string) string {
	if !Enabled || s == "" {
		return s
	}
	out := s
	for _, suf := range suffixTranslations {
		out = strings.ReplaceAll(out, suf[0], suf[1])
	}
	for _, kv := range wordOrder {
		out = replaceWord(out, kv[0], kv[1])
	}
	return out
}

var suffixTranslations = [][2]string{
	{" (hidden)", "（已隐藏）"},
	{" (in Unified)", "（在统一收件箱内）"},
}

func replaceWord(s, from, to string) string {
	if from == "" || !strings.Contains(s, from) {
		return s
	}
	var b strings.Builder
	i := 0
	for {
		idx := strings.Index(s[i:], from)
		if idx < 0 {
			b.WriteString(s[i:])
			break
		}
		start := i + idx
		end := start + len(from)
		// Only replace when the term sits on word boundaries so "Inbox"
		// inside "Inboxes" is left alone.
		leftOK := start == 0 || !isWordByte(s[start-1])
		rightOK := end == len(s) || !isWordByte(s[end])
		if leftOK && rightOK {
			b.WriteString(s[i:start])
			b.WriteString(to)
		} else {
			b.WriteString(s[i:end])
		}
		i = end
	}
	return b.String()
}

func isWordByte(c byte) bool {
	return c == '_' ||
		(c >= '0' && c <= '9') ||
		(c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z')
}

// wordOrder lists single-word/term translations, longest first so compound
// terms replace before their components. Built once at init from termWords.
var wordOrder [][2]string

func init() {
	wordOrder = make([][2]string, 0, len(termWords))
	for k, v := range termWords {
		wordOrder = append(wordOrder, [2]string{k, v})
	}
	// Sort by descending key length.
	for i := 1; i < len(wordOrder); i++ {
		for j := i; j > 0 && len(wordOrder[j-1][0]) < len(wordOrder[j][0]); j-- {
			wordOrder[j-1], wordOrder[j] = wordOrder[j], wordOrder[j-1]
		}
	}
}
