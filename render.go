package main

import (
	"fmt"
	"strings"
)

const (
	captionLimit     = 1024 // Telegram 媒体 caption 上限（按可见字符的 UTF-16 code unit 计）
	messageTextLimit = 4000 // 普通消息留出余量，低于 Telegram 的 4096

	minOriginalTextLimit = 16 // 译文之后剩余空间太小时不再输出原文折叠块

	// 标注行前的自定义 emoji；不可用时客户端显示其后的普通 emoji。
	translationEmojiID = "5454065032298009119"
	translationEmoji   = "🌐"
)

var (
	htmlTextEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	htmlAttrEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
)

func renderPostCaption(post *Post) string {
	return renderPostHTML(post, captionLimit)
}

// renderPostCaptionPart 生成一组媒体的 caption。媒体超过一组时作者行下方带 (part/total)；
// 第一组是完整内容，后续组只保留作者、编号与 Source；单组时不显示编号。
func renderPostCaptionPart(post *Post, part, total int) string {
	if post == nil {
		return ""
	}
	if total <= 1 || part < 1 || part > total {
		return renderPostCaption(post)
	}
	header := fmt.Sprintf("(%d/%d)", part, total)
	if part > 1 {
		authorLine, _ := renderAuthorLine(post)
		return authorLine + "\n" + header + "\n\n" + renderSourceLine(post)
	}
	return renderPostHTMLHeader(post, captionLimit, header)
}

// renderPostHTML 生成帖子信息。有译文时以译文为正文、原文放进可折叠引用。
// visibleLimit 按可见字符（UTF-16 code unit）计算，作者行与 Source 始终保留。
func renderPostHTML(post *Post, visibleLimit int) string {
	return renderPostHTMLHeader(post, visibleLimit, "")
}

// renderPostHTMLHeader 在作者行下方插入 header 行（媒体分页编号），为空时不插入。
func renderPostHTMLHeader(post *Post, visibleLimit int, header string) string {
	if post == nil {
		return ""
	}

	authorLine, authorVisible := renderAuthorLine(post)
	sourceLine := renderSourceLine(post)

	body := strings.TrimSpace(post.Text)
	if tr := post.Translation; tr != nil {
		if translated := strings.TrimSpace(tr.Text); translated != "" && translated != body {
			return renderTranslatedPost(post, authorLine, sourceLine, authorVisible, header, translated, body, visibleLimit)
		}
	}
	return renderPlainPost(authorLine, sourceLine, authorVisible, header, body, visibleLimit)
}

func renderAuthorLine(post *Post) (line, visible string) {
	handle := strings.TrimSpace(post.AuthorHandle)
	name := strings.TrimSpace(post.AuthorName)
	if name == "" {
		name = handle
	}
	if name == "" {
		name = "原帖作者"
	}

	authorURL := post.CanonicalURL
	visible = name
	if handle != "" {
		authorURL = "https://x.com/" + handle
		visible = name + "(@" + handle + ")"
	}
	line = `<a href="` + escapeHTMLAttr(authorURL) + `">` + escapeHTMLText(visible) + `</a>:`
	return line, visible
}

func renderSourceLine(post *Post) string {
	return `<a href="` + escapeHTMLAttr(post.CanonicalURL) + `">Source</a>`
}

// headerLead 返回 header 行的 HTML 前缀及其可见长度（含 header 前的换行）。
func headerLead(header string) (lead string, visible int) {
	if header == "" {
		return "", 0
	}
	return "\n" + header, utf16Len(header) + 1
}

// renderPlainPost 是原始格式：作者行、正文、Source，超长时只截断正文。
func renderPlainPost(authorLine, sourceLine, authorVisible, header, body string, visibleLimit int) string {
	lead, leadVisible := headerLead(header)
	if body == "" {
		return authorLine + lead + "\n\n" + sourceLine
	}

	// 作者行、冒号、两处空行、header 行与 Source 的可见长度。
	fixed := utf16Len(authorVisible) + 1 + 4 + utf16Len("Source") + leadVisible
	budget := visibleLimit - fixed
	if budget <= 1 {
		return authorLine + lead + "\n\n" + sourceLine
	}
	if utf16Len(body) > budget {
		body = truncateUTF16(body, budget-1) + "…"
	}
	return authorLine + lead + "\n\n" + escapeHTMLText(body) + "\n\n" + sourceLine
}

// renderTranslatedPost 以译文为正文，原文放进可折叠引用；超长时优先截断原文。
func renderTranslatedPost(post *Post, authorLine, sourceLine, authorVisible, header, translated, original string, visibleLimit int) string {
	label := translationLabelHTML(post.Translation)
	lead, leadVisible := headerLead(header)

	// 作者行、冒号、标注行、header 行与 Source 的可见长度；每处空行占 2 个字符。
	base := utf16Len(authorVisible) + 1 + translationLabelVisibleLen(post.Translation) + utf16Len("Source") + leadVisible
	transBudget := visibleLimit - base - 6 // 三处空行：作者行 / 标注 / 译文 / Source
	if transBudget <= 1 {
		return renderPlainPost(authorLine, sourceLine, authorVisible, header, original, visibleLimit)
	}

	translatedOnly := authorLine + lead + "\n\n" + label + "\n\n" +
		escapeHTMLText(translated) + "\n\n" + sourceLine
	if utf16Len(translated) > transBudget {
		translated = truncateUTF16(translated, transBudget-1) + "…"
		return authorLine + lead + "\n\n" + label + "\n\n" +
			escapeHTMLText(translated) + "\n\n" + sourceLine
	}

	fullBudget := visibleLimit - base - 8 // 四处空行：多出原文折叠块
	remaining := fullBudget - utf16Len(translated)
	if original == "" || remaining < minOriginalTextLimit {
		return translatedOnly
	}
	if utf16Len(original) > remaining {
		original = truncateUTF16(original, remaining-1) + "…"
	}
	return authorLine + lead + "\n\n" + label + "\n\n" +
		escapeHTMLText(translated) + "\n\n" +
		"<blockquote expandable>" + escapeHTMLText(original) + "</blockquote>\n\n" + sourceLine
}

var languageNamesZH = map[string]string{
	"en": "英语",
	"zh": "中文",
	"ja": "日语",
	"ko": "韩语",
	"fr": "法语",
	"de": "德语",
	"es": "西班牙语",
	"ru": "俄语",
	"pt": "葡萄牙语",
	"it": "意大利语",
	"ar": "阿拉伯语",
	"hi": "印地语",
	"th": "泰语",
	"vi": "越南语",
	"id": "印尼语",
	"tr": "土耳其语",
	"nl": "荷兰语",
	"pl": "波兰语",
	"uk": "乌克兰语",
}

// formatTranslationLabel 返回标注行的纯文本部分（不含 emoji 与 markup）。
func formatTranslationLabel(tr *Translation) string {
	return "翻译自" + languageNameZH(tr.SourceLang, tr.SourceLangEN)
}

func translationLabelHTML(tr *Translation) string {
	return `<tg-emoji emoji-id="` + translationEmojiID + `">` + translationEmoji + `</tg-emoji> ` +
		`<i>` + escapeHTMLText(formatTranslationLabel(tr)) + `</i>`
}

// translationLabelVisibleLen 按 Telegram 的可见长度计算标注行：emoji + 空格 + 文本。
func translationLabelVisibleLen(tr *Translation) int {
	return utf16Len(translationEmoji) + 1 + utf16Len(formatTranslationLabel(tr))
}

func languageNameZH(sourceLang, sourceLangEN string) string {
	code := strings.ToLower(strings.TrimSpace(sourceLang))
	if name, ok := languageNamesZH[code]; ok {
		return name
	}
	if i := strings.IndexByte(code, '-'); i > 0 {
		if name, ok := languageNamesZH[code[:i]]; ok {
			return name
		}
	}
	if en := strings.TrimSpace(sourceLangEN); en != "" {
		return en
	}
	if code != "" {
		return code
	}
	return "原文"
}

func escapeHTMLText(s string) string {
	return htmlTextEscaper.Replace(s)
}

func escapeHTMLAttr(s string) string {
	return htmlAttrEscaper.Replace(s)
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// truncateUTF16 在 rune 边界截断，使结果不超过 max 个 UTF-16 code unit。
func truncateUTF16(s string, max int) string {
	if max <= 0 {
		return ""
	}
	used := 0
	for i, r := range s {
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		if used+units > max {
			return s[:i]
		}
		used += units
	}
	return s
}
