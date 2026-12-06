package models

import (
	"strings"

	"ownblog/utils"
)

// 入参结构统一放 models 包。
// 为什么不在 controllers 里：models 的函数要用它，放 controllers 会形成循环依赖。

// ListPostsQuery 是 POST /posts/list 的 body。
type ListPostsQuery struct {
	utils.PageQuery
	Sort       []utils.SortItem `json:"sort"`
	CategoryID *int64           `json:"categoryId"`
	Tag        string           `json:"tag"`
	Keyword    string           `json:"q"`
	Status     *int16           `json:"status"`
}

// Normalize 修正默认值与越界值。
func (q *ListPostsQuery) Normalize() {
	q.PageQuery.Normalize()
	q.Keyword = strings.TrimSpace(q.Keyword)
	if len(q.Keyword) > 60 {
		q.Keyword = q.Keyword[:60]
	}
	q.Tag = strings.TrimSpace(q.Tag)
}

// Validate 返回第一条错误说明，空字符串表示通过。
func (q *ListPostsQuery) Validate() string {
	if q.Status != nil && (*q.Status < 0 || *q.Status > 2) {
		return "status 只能是 0、1、2"
	}
	return ""
}

// DetailQuery 是 POST /posts/detail 的 body。
type DetailQuery struct {
	IDOrSlug string `json:"idOrSlug"`
}

// Validate 校验 idOrSlug。
func (q *DetailQuery) Validate() string {
	q.IDOrSlug = strings.TrimSpace(q.IDOrSlug)
	if q.IDOrSlug == "" {
		return "idOrSlug 不能为空"
	}
	if len(q.IDOrSlug) > 160 {
		return "idOrSlug 过长"
	}
	return ""
}

// LoginRequest 是 POST /sessions/create 的 body。
type LoginRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

// Validate 登录入参校验。密码不剪空格（空格可以是密码的一部分）。
func (q *LoginRequest) Validate() string {
	q.Account = strings.TrimSpace(q.Account)
	if q.Account == "" || q.Password == "" {
		return "账号和密码都不能为空"
	}
	if len(q.Password) > 72 {
		// bcrypt 只取前 72 字节，超长会被静默截断，必须显式拒绝
		return "密码过长"
	}
	return ""
}

// TokenPair 是登录成功的出参。
type TokenPair struct {
	AccessToken  string     `json:"accessToken"`
	RefreshToken string     `json:"refreshToken"`
	ExpiresIn    int        `json:"expiresIn"`
	User         PublicUser `json:"user"`
	Permissions  []string   `json:"permissions"`
}

// RegisterRequest 是 POST /users/create 的 body。
// 验证码字段必须前置：没通过验证码不写任何数据。
type RegisterRequest struct {
	Username      string `json:"username"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	Nickname      string `json:"nickname"`
	CaptchaID     string `json:"captchaId"`
	CaptchaAnswer string `json:"captchaAnswer"`
}

// 保留字：不拦住的话，以后有人注册 admin 冒充管理员。
var reservedUsernames = map[string]struct{}{
	"admin": {}, "administrator": {}, "root": {}, "system": {},
	"support": {}, "ownblog": {}, "official": {},
}

// 常见弱密码，内置一小份即可，不引外部字典。
var weakPasswords = map[string]struct{}{
	"12345678": {}, "123456789": {}, "1234567890": {}, "password": {},
	"password1": {}, "qwerty123": {}, "11111111": {}, "abc12345": {},
	"a1234567": {}, "admin123": {}, "iloveyou": {}, "88888888": {},
}

// Validate 返回第一条错误说明，空字符串表示通过。
func (q *RegisterRequest) Validate() string {
	q.Username = strings.TrimSpace(q.Username)
	q.Email = strings.TrimSpace(strings.ToLower(q.Email))
	q.Nickname = strings.TrimSpace(q.Nickname)

	if q.CaptchaID == "" || q.CaptchaAnswer == "" {
		return "请先完成图形验证码"
	}
	if len(q.Username) < 3 || len(q.Username) > 20 {
		return "用户名长度需在 3–20 个字符之间"
	}
	for _, r := range q.Username {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-'
		if !ok {
			return "用户名只能用字母、数字、下划线和短横线"
		}
	}
	if _, bad := reservedUsernames[strings.ToLower(q.Username)]; bad {
		return "该用户名不可用"
	}

	if len(q.Email) < 5 || len(q.Email) > 120 {
		return "邮箱长度不正确"
	}
	at := strings.Index(q.Email, "@")
	if at <= 0 || at == len(q.Email)-1 || !strings.Contains(q.Email[at+1:], ".") {
		return "邮箱格式不正确"
	}

	if len(q.Password) < 8 {
		return "密码至少 8 位"
	}
	if len(q.Password) > 72 {
		// bcrypt 只取前 72 字节，超长会被静默截断，必须显式拒绝
		return "密码过长"
	}
	var hasLetter, hasDigit bool
	for _, r := range q.Password {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "密码需同时包含字母和数字"
	}
	if _, weak := weakPasswords[strings.ToLower(q.Password)]; weak {
		return "密码过于简单，请换一个"
	}

	if len(q.Nickname) > 40 {
		return "昵称最多 40 个字符"
	}
	return ""
}

// Empty 用于不接受任何参数的接口，统一 ShouldBindJSON 到空对象。
type Empty struct{}
