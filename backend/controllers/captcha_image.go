package controllers

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/big"
	"strings"

	"ownblog/global"
)

const (
	captchaCharset = "23456789" // 去掉 0/1：与 O/I/l 混淆，少一半"看不清"的投诉
	captchaLength  = 4
	captchaWidth   = 130
	captchaHeight  = 54
)

// digitSegments 是 7 段数码管的段组合，只为 2–9 准备。
// 不用字体库：省一个 x/image 依赖，绘制代码也就几十行。
var digitSegments = map[rune]string{
	'2': "abged",
	'3': "abgcd",
	'4': "fgbc",
	'5': "afgcd",
	'6': "afgecd",
	'7': "abc",
	'8': "abcdefg",
	'9': "abcdfg",
}

// generateCaptcha 生成验证码文本与 data URI 图片。
// 返回的 text 只应写进 Redis，绝不能出现在响应体里。
func generateCaptcha() (text string, imageBase64 string, err error) {
	text, err = randomCaptchaText()
	if err != nil {
		return "", "", err
	}

	img := image.NewRGBA(image.Rect(0, 0, captchaWidth, captchaHeight))
	// 浅灰背景：纯白容易被 OCR 二值化
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{245, 245, 245, 255}}, image.Point{}, draw.Src)

	// 噪点：浅灰，别和字符抢视觉
	for i := 0; i < 20; i++ {
		img.Set(randInt(captchaWidth), randInt(captchaHeight), randomLight())
	}

	// 干扰线：只画一条浅灰，太深太密人眼也认不出
	drawLine(img,
		randInt(captchaWidth), randInt(captchaHeight),
		randInt(captchaWidth), randInt(captchaHeight), randomLight())

	const cellWidth = 32
	for i, ch := range text {
		x := i*cellWidth + 3
		y := 4 + randInt(4) - 2 // 轻微上下抖动
		drawDigit(img, x, y, ch, randomDark())
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", "", err
	}
	return text, "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// verifyCaptcha 校验并消费验证码。错、过期、已用过都返回 false。
// 用 GETDEL 原子取删：同一个 id 并发提交两次，只有一个能拿到答案。
// 校验失败时 key 已被删除，同一个 id 不能重试第二次——否则 4 位字符能被暴力枚举。
func verifyCaptcha(ctx context.Context, id, answer string) bool {
	if id == "" || answer == "" || global.RDB == nil {
		return false
	}
	stored, err := global.RDB.GetDel(ctx, "captcha:"+id).Result()
	if err != nil {
		return false
	}
	return strings.EqualFold(stored, strings.TrimSpace(answer))
}

func randomCaptchaText() (string, error) {
	out := make([]byte, captchaLength)
	max := big.NewInt(int64(len(captchaCharset)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = captchaCharset[n.Int64()]
	}
	return string(out), nil
}

func drawDigit(img *image.RGBA, x, y int, ch rune, col color.RGBA) {
	// 每格 26 宽 46 高，段按 7 段数码管排布；线段 4px 粗，保证小屏也看得清
	segs := map[byte][4]int{
		'a': {x + 8, y + 2, 16, 4},
		'b': {x + 24, y + 6, 4, 15},
		'c': {x + 24, y + 23, 4, 15},
		'd': {x + 8, y + 42, 16, 4},
		'e': {x + 4, y + 23, 4, 15},
		'f': {x + 4, y + 6, 4, 15},
		'g': {x + 8, y + 20, 16, 4},
	}
	for _, name := range digitSegments[ch] {
		if s, ok := segs[byte(name)]; ok {
			fillRect(img, s[0], s[1], s[2], s[3], col)
		}
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, col color.RGBA) {
	b := img.Bounds()
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			px, py := x+dx, y+dy
			if px >= b.Min.X && px < b.Max.X && py >= b.Min.Y && py < b.Max.Y {
				img.Set(px, py, col)
			}
		}
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, col color.RGBA) {
	dx, dy := x1-x0, y1-y0
	steps := abs(dx)
	if abs(dy) > steps {
		steps = abs(dy)
	}
	if steps == 0 {
		img.Set(x0, y0, col)
		return
	}
	for i := 0; i <= steps; i++ {
		x := x0 + dx*i/steps
		y := y0 + dy*i/steps
		img.Set(x, y, col)
		if i+1 <= steps { // 线粗一点
			img.Set(x+1, y, col)
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func randInt(n int) int {
	if n <= 0 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

func randomDark() color.RGBA {
	return color.RGBA{
		R: uint8(randInt(110)),
		G: uint8(randInt(110)),
		B: uint8(randInt(110)),
		A: 255,
	}
}

// randomLight 画干扰线与噪点用，避免和字符在灰度上撞色。
func randomLight() color.RGBA {
	return color.RGBA{
		R: uint8(150 + randInt(80)),
		G: uint8(150 + randInt(80)),
		B: uint8(150 + randInt(80)),
		A: 255,
	}
}
