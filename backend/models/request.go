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

// Empty 用于不接受任何参数的接口，统一 ShouldBindJSON 到空对象。
type Empty struct{}
