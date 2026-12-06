package utils

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"
)

func TestNewCaptchaShape(t *testing.T) {
	text, img, err := NewCaptcha()
	if err != nil {
		t.Fatalf("生成验证码失败: %v", err)
	}
	if len(text) != captchaLength {
		t.Fatalf("验证码长度应为 %d，实际 %d", captchaLength, len(text))
	}
	for _, ch := range text {
		if !strings.ContainsRune(captchaCharset, ch) {
			t.Fatalf("字符 %q 不在字符集 %q 内", ch, captchaCharset)
		}
	}

	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(img, prefix) {
		t.Fatalf("图片应为 data URI，实际前缀 %q", img[:min(len(img), 30)])
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(img, prefix))
	if err != nil {
		t.Fatalf("base64 解码失败: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatalf("产物不是合法 PNG: %v", err)
	}
}

func TestVerifyCaptchaRejectsEmptyInput(t *testing.T) {
	if VerifyCaptcha(context.Background(), "", "1234") {
		t.Fatal("空 captchaId 不应通过")
	}
	if VerifyCaptcha(context.Background(), "some-id", "") {
		t.Fatal("空答案不应通过")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
