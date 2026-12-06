package controllers

import (
	"net/http"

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
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	q.Normalize()

	// 前台接口只允许看已发布；后台接口会用 status 显式指定
	if utils.UserID(c) == 0 && q.Status == nil {
		published := models.PostPublished
		q.Status = &published
	}

	items, total, err := models.ListPosts(c.Request.Context(), &q)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":      items,
		"pagination": q.Build(total, len(items)),
	})
}

// PostDetail 处理 POST /api/v1/posts/detail。登不登录都能调，登录会多返回 liked。
func PostDetail(c *gin.Context) {
	var q models.DetailQuery
	if err := c.ShouldBindJSON(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := q.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	detail, err := models.GetPostDetail(c.Request.Context(), q.IDOrSlug, utils.UserID(c))
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	models.TouchView(c.Request.Context(), detail.ID)
	c.JSON(http.StatusOK, detail)
}

// CategoryList 处理 POST /api/v1/categories/list。
func CategoryList(c *gin.Context) {
	rows, err := models.ListCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

// TagList 处理 POST /api/v1/tags/list。
func TagList(c *gin.Context) {
	rows, err := models.ListTags(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows})
}

// SiteDetail 处理 POST /api/v1/site/detail。返回站点配置与是否开放注册。
func SiteDetail(c *gin.Context) {
	ctx := c.Request.Context()
	site := models.GetSetting(ctx, "site_info")
	flags := models.GetSetting(ctx, "feature_flags")
	c.JSON(http.StatusOK, gin.H{"site": rawJSON(site), "features": rawJSON(flags)})
}
