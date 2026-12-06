package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// CommentList 处理 POST /api/v1/comments/list（公开）。
// 未登录也能看；登录后能看到自己待审的那条（带「审核中」标记）。
func CommentList(c *gin.Context) {
	var req struct {
		PostID int64 `json:"postId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.PostID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "postId 不能为空"})
		return
	}

	items, err := models.ListComments(c.Request.Context(), req.PostID, utils.UserID(c))
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// CommentCreate 处理 POST /api/v1/comments/create（需登录）。
func CommentCreate(c *gin.Context) {
	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := req.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	userID := utils.UserID(c)
	// 站长自己发的直接过审，否则每写一条都要自己去后台点一次
	item, err := models.CreateComment(c.Request.Context(), &req, userID, models.IsSuperAdmin(c.Request.Context(), userID))
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": item.ID, "status": item.Status})
}

// AdminCommentList 处理 POST /api/v1/admin/comments/list。
func AdminCommentList(c *gin.Context) {
	var req struct {
		Status  *int16 `json:"status"`
		Page    int    `json:"page"`
		PerPage int    `json:"perPage"`
	}
	// 可选 body：缺省或非法时按默认值走，不报错
	_ = c.ShouldBindJSON(&req)
	// 保持原有默认值：perPage 非法时为 20（PageQuery.Normalize 默认是 10，行为不同，这里不套用）
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage <= 0 || req.PerPage > 100 {
		req.PerPage = 20
	}

	items, total, err := models.AdminListComments(c.Request.Context(), req.Status, req.Page, req.PerPage)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	// 复用 PageQuery.Build 算 totalPages / hasNext，但显式拼 pagination 保持原有字段（total=0 时也返回）
	q := utils.PageQuery{Page: req.Page, PerPage: req.PerPage, WithTotal: true}
	p := q.Build(total, len(items))
	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"pagination": gin.H{
			"page": req.Page, "perPage": req.PerPage,
			"total": total, "totalPages": p.TotalPages, "hasNext": p.HasNext,
		},
	})
}

// AdminCommentApprove / Hide / Delete 审核三连。
func AdminCommentApprove(c *gin.Context) { moderate(c, models.CommentNormal) }
func AdminCommentHide(c *gin.Context)    { moderate(c, models.CommentHidden) }

func moderate(c *gin.Context, status int16) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}
	if err := models.ModerateComment(c.Request.Context(), req.ID, status); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": req.ID, "status": status})
}

// AdminCommentDelete 软删评论。
func AdminCommentDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}
	if err := models.DeleteComment(c.Request.Context(), req.ID); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	utils.AuditLog(c, "comment.delete", "comment", req.ID, nil)
	c.Status(http.StatusNoContent)
}
