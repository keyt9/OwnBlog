package controllers

import (
	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// PostList 处理 POST /api/v1/posts/list。
// 全站统一 POST + JSON body：分页、排序、筛选全在 body 里。
func PostList(c *gin.Context) {
	var q models.ListPostsQuery
	if err := c.ShouldBindJSON(&q); err != nil {
		// body 允许为空：空 body 等价于"第一页、默认排序"
		q = models.ListPostsQuery{}
	}
	if msg := q.Validate(); msg != "" {
		utils.FailDetail(c, utils.ErrInvalidParam, msg)
		return
	}
	q.Normalize()

	// 前台接口只允许看已发布；后台接口会用 status 显式指定
	if utils.UID(c) == 0 && q.Status == nil {
		published := models.PostPublished
		q.Status = &published
	}

	items, total, err := models.ListPosts(c.Request.Context(), &q)
	if err != nil {
		utils.Fail(c, err)
		return
	}

	utils.OK(c, gin.H{
		"items":      items,
		"pagination": q.Build(total, len(items)),
	})
}

// PostDetail 处理 POST /api/v1/posts/detail。登不登录都能调，登录会多返回 liked。
func PostDetail(c *gin.Context) {
	var q models.DetailQuery
	if err := c.ShouldBindJSON(&q); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	if msg := q.Validate(); msg != "" {
		utils.FailDetail(c, utils.ErrInvalidParam, msg)
		return
	}

	detail, err := models.GetPostDetail(c.Request.Context(), q.IDOrSlug, utils.UID(c))
	if err != nil {
		utils.Fail(c, err)
		return
	}

	models.TouchView(c.Request.Context(), detail.ID)
	utils.OK(c, detail)
}

// CategoryList 处理 POST /api/v1/categories/list。
func CategoryList(c *gin.Context) {
	rows, err := models.ListCategories(c.Request.Context())
	if err != nil {
		utils.Fail(c, utils.ErrInternal.WithErr(err))
		return
	}
	utils.OK(c, gin.H{"items": rows})
}

// TagList 处理 POST /api/v1/tags/list。
func TagList(c *gin.Context) {
	rows, err := models.ListTags(c.Request.Context())
	if err != nil {
		utils.Fail(c, utils.ErrInternal.WithErr(err))
		return
	}
	utils.OK(c, gin.H{"items": rows})
}

// SiteDetail 处理 POST /api/v1/site/detail。返回站点配置与是否开放注册。
func SiteDetail(c *gin.Context) {
	ctx := c.Request.Context()
	site := models.GetSetting(ctx, "site_info")
	flags := models.GetSetting(ctx, "feature_flags")
	utils.OK(c, gin.H{"site": rawJSON(site), "features": rawJSON(flags)})
}
