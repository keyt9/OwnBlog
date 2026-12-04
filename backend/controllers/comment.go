package controllers

import (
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
		utils.FailDetail(c, utils.ErrInvalidParam, "postId 不能为空")
		return
	}

	items, err := models.ListComments(c.Request.Context(), req.PostID, utils.UID(c))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"items": items})
}

// CommentCreate 处理 POST /api/v1/comments/create（需登录）。
func CommentCreate(c *gin.Context) {
	var req models.CreateCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	if msg := req.Validate(); msg != "" {
		utils.FailDetail(c, utils.ErrInvalidParam, msg)
		return
	}

	uid := utils.UID(c)
	// 站长自己发的直接过审，否则每写一条都要自己去后台点一次
	item, err := models.CreateComment(c.Request.Context(), &req, uid, models.IsSuperAdmin(c.Request.Context(), uid))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.Created(c, gin.H{"id": item.ID, "status": item.Status}, "")
}

// AdminCommentList 处理 POST /api/v1/admin/comments/list。
func AdminCommentList(c *gin.Context) {
	var req struct {
		Status  *int16 `json:"status"`
		Page    int    `json:"page"`
		PerPage int    `json:"perPage"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage <= 0 || req.PerPage > 100 {
		req.PerPage = 20
	}

	items, total, err := models.AdminListComments(c.Request.Context(), req.Status, req.Page, req.PerPage)
	if err != nil {
		utils.Fail(c, err)
		return
	}

	pages := int((total + int64(req.PerPage) - 1) / int64(req.PerPage))
	utils.OK(c, gin.H{
		"items": items,
		"pagination": gin.H{
			"page": req.Page, "perPage": req.PerPage,
			"total": total, "totalPages": pages, "hasNext": req.Page < pages,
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
		utils.FailDetail(c, utils.ErrInvalidParam, "id 不能为空")
		return
	}
	if err := models.ModerateComment(c.Request.Context(), req.ID, status); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"id": req.ID, "status": status})
}

// AdminCommentDelete 软删评论。
func AdminCommentDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		utils.FailDetail(c, utils.ErrInvalidParam, "id 不能为空")
		return
	}
	if err := models.DeleteComment(c.Request.Context(), req.ID); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.NoContent(c)
}
