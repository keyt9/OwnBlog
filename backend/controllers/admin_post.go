package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// AdminPostList 处理 POST /api/v1/admin/posts/list。
// 与前台列表的区别：能看草稿、能按任意 status 过滤，且必须带 post:read。
func AdminPostList(c *gin.Context) {
	var q models.ListPostsQuery
	if err := c.ShouldBindJSON(&q); err != nil {
		q = models.ListPostsQuery{}
	}
	if msg := q.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	q.Normalize()
	// 后台默认带总数，否则翻页看不到总数
	q.WithTotal = true

	items, total, err := models.ListPosts(c.Request.Context(), &q)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "pagination": q.Build(total, len(items))})
}

// AdminPostDetail 处理 POST /api/v1/admin/posts/detail，返回编辑所需的完整字段。
func AdminPostDetail(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}

	data, err := models.GetPostForEdit(c.Request.Context(), req.ID)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, data)
}

// AdminPostCreate 处理 POST /api/v1/admin/posts/create。
func AdminPostCreate(c *gin.Context) {
	var req models.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := req.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	p, err := models.CreatePost(c.Request.Context(), &req, utils.UserID(c))
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.Header("Location", "/posts/"+p.Slug)
	c.JSON(http.StatusCreated, gin.H{"id": p.ID, "slug": p.Slug, "status": p.Status})
}

// AdminPostUpdate 处理 POST /api/v1/admin/posts/update（整表覆盖）。
func AdminPostUpdate(c *gin.Context) {
	var req models.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := req.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	userID := utils.UserID(c)
	canAny := models.IsSuperAdmin(c.Request.Context(), userID)

	p, err := models.UpdatePost(c.Request.Context(), &req, userID, canAny)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": p.ID, "slug": p.Slug, "status": p.Status})
}

// AdminPostPublish 处理 POST /api/v1/admin/posts/publish。
// 全 POST 的好处：发布是独立路由，能单独挂 post:publish，不用在 handler 里猜意图。
func AdminPostPublish(c *gin.Context) {
	setPostStatus(c, models.PostPublished)
}

// AdminPostUnpublish 处理 POST /api/v1/admin/posts/unpublish（转草稿）。
func AdminPostUnpublish(c *gin.Context) {
	setPostStatus(c, models.PostDraft)
}

func setPostStatus(c *gin.Context, status int16) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}

	userID := utils.UserID(c)
	if err := models.SetPostStatus(c.Request.Context(), req.ID, status, userID,
		models.IsSuperAdmin(c.Request.Context(), userID)); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": req.ID, "status": status})
}

// AdminPostDelete 处理 POST /api/v1/admin/posts/delete（软删进回收站）。
func AdminPostDelete(c *gin.Context) {
	var req struct {
		ID  int64   `json:"id"`
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}

	ids := req.IDs
	if req.ID > 0 {
		ids = append(ids, req.ID)
	}
	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 或 ids 不能为空"})
		return
	}
	if len(ids) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "单次最多删 50 篇"})
		return
	}

	userID := utils.UserID(c)
	canAny := models.IsSuperAdmin(c.Request.Context(), userID)
	for _, id := range ids {
		if err := models.DeletePost(c.Request.Context(), id, userID, canAny); err != nil {
			status, msg := utils.ErrorStatus(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
		utils.AuditLog(c, "post.delete", "post", id, nil)
	}
	c.Status(http.StatusNoContent)
}
