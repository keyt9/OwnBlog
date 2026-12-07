package utils

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword 用 bcrypt cost=12 加密。约 250ms/次，所以登录接口必须限流。
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword 校验密码。失败不区分"用户不存在"与"密码错误"，避免枚举账号。
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// Pagination 是列表接口的通用出参。
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"perPage"`
	Total      int64 `json:"total,omitempty"`
	TotalPages int   `json:"totalPages,omitempty"`
	HasNext    bool  `json:"hasNext"`
}

// PageQuery 是列表接口的通用入参，从 body 里打平取。
type PageQuery struct {
	Page      int  `json:"page"`
	PerPage   int  `json:"perPage"`
	WithTotal bool `json:"withTotal"`
}

// Normalize 修正常见越界值：page < 1 按 1，perPage 上限 100（超过截断不报错）。
func (q *PageQuery) Normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage <= 0 {
		q.PerPage = 10
	}
	if q.PerPage > 100 {
		q.PerPage = 100
	}
	if q.Page > 10000 {
		q.Page = 10000
	}
}

// Offset 计算 SQL OFFSET。
func (q *PageQuery) Offset() int { return (q.Page - 1) * q.PerPage }

// Build 组装分页出参。total 为 0 且不要求 withTotal 时，用本页条数反推 hasNext。
func (q *PageQuery) Build(total int64, returned int) Pagination {
	p := Pagination{Page: q.Page, PerPage: q.PerPage}
	if q.WithTotal {
		p.Total = total
		p.TotalPages = int(math.Ceil(float64(total) / float64(q.PerPage)))
		p.HasNext = q.Page < p.TotalPages
		return p
	}
	p.HasNext = returned == q.PerPage
	return p
}

// SlugFromName 把名字转成 URL 友好的 slug：保留 ASCII 字母数字，其余分隔符转连字符。
// 中文没有可靠音译，过滤后为空时用 prefix + 随机后缀兜底。
// withDate 为真时给结果加 UTC 日期前缀（文章用），分类/标签不需要。
func SlugFromName(name, prefix string, withDate bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_' || r == '/':
			b.WriteRune('-')
		}
		if b.Len() >= 30 {
			break
		}
	}
	clean := strings.Trim(b.String(), "-")
	date := ""
	if withDate {
		date = time.Now().UTC().Format("20060102") + "-"
	}
	if clean != "" {
		return date + clean
	}
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return date + prefix + "-" + hex.EncodeToString(buf)
}

// SortItem 是 body 里 sort 数组的一项。
type SortItem struct {
	Field string `json:"field"`
	Order string `json:"order"`
}
