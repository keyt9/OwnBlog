package models

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// 渲染器全局一份。goldmark 的实例可并发使用，不要每次请求都新建。
//
// 刻意不开 WithUnsafe：即使正文是站长自己写的，也不允许原始 HTML 直出。
// 一旦哪天开了多作者或投稿，这就是存储型 XSS 的入口。
var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Table, extension.Strikethrough, extension.TaskList),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(html.WithHardWraps()),
)

// RenderMarkdown 把 Markdown 渲染成 HTML。
func RenderMarkdown(src string) (string, error) {
	if strings.TrimSpace(src) == "" {
		return "", nil
	}
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

var (
	codeFence   = regexp.MustCompile("(?s)```.*?```")
	inlineCode  = regexp.MustCompile("`[^`]*`")
	imageSyntax = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	linkSyntax  = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdSymbols   = regexp.MustCompile("[#>*_~`\\-|]+")
	spaceRun    = regexp.MustCompile(`\s+`)
)

// PlainText 去掉 Markdown 语法，用于生成摘要与估算字数。
func PlainText(src string) string {
	s := codeFence.ReplaceAllString(src, " ")
	s = imageSyntax.ReplaceAllString(s, " ")
	s = linkSyntax.ReplaceAllString(s, "$1")
	s = inlineCode.ReplaceAllString(s, " ")
	s = mdSymbols.ReplaceAllString(s, " ")
	return strings.TrimSpace(spaceRun.ReplaceAllString(s, " "))
}

// WordCount 统计字数：中文按字、英文按词。
// 中文阅读速度按 400 字/分钟估，英文按 220 词/分钟。
func WordCount(text string) int {
	var cjk, other int
	inWord := false
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			cjk++
			inWord = false
		case unicode.IsSpace(r) || unicode.IsPunct(r):
			inWord = false
		default:
			if !inWord {
				other++
				inWord = true
			}
		}
	}
	return cjk + other
}

// ReadingTime 估阅读时长（分钟），最少 1 分钟。
func ReadingTime(text string) int {
	n := WordCount(text)
	if n == 0 {
		return 1
	}
	minutes := (n + 399) / 400
	if minutes < 1 {
		minutes = 1
	}
	return minutes
}

// MakeSummary 生成摘要：优先用作者填的，没填就截正文前 N 个字符。
func MakeSummary(given, text string, limit int) string {
	given = strings.TrimSpace(given)
	if given != "" {
		return given
	}
	if limit <= 0 {
		limit = 120
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}

// TruncateRunes 按字符截断，避免把中文截成半个字。
func TruncateRunes(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit])
}
