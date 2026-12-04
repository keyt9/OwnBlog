package controllers

import (
	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// AdminCategoryCreate 处理 POST /api/v1/admin/categories/create。
func AdminCategoryCreate(c *gin.Context) {
	var req models.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	row, err := models.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.Created(c, row, "")
}

// AdminCategoryUpdate 处理 POST /api/v1/admin/categories/update。
func AdminCategoryUpdate(c *gin.Context) {
	var req models.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	if err := models.UpdateCategory(c.Request.Context(), &req); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"id": req.ID})
}

// AdminCategoryDelete 处理 POST /api/v1/admin/categories/delete。
func AdminCategoryDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		utils.FailDetail(c, utils.ErrInvalidParam, "id 不能为空")
		return
	}
	if err := models.DeleteCategory(c.Request.Context(), req.ID); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.NoContent(c)
}

// AdminTagCreate 处理 POST /api/v1/admin/tags/create。
func AdminTagCreate(c *gin.Context) {
	var req models.TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	row, err := models.CreateTag(c.Request.Context(), &req)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.Created(c, row, "")
}

// AdminTagUpdate 处理 POST /api/v1/admin/tags/update。
func AdminTagUpdate(c *gin.Context) {
	var req models.TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailDetail(c, utils.ErrInvalidParam, "请求体不是合法 JSON")
		return
	}
	if err := models.UpdateTag(c.Request.Context(), &req); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"id": req.ID})
}

// AdminTagDelete 处理 POST /api/v1/admin/tags/delete。
func AdminTagDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		utils.FailDetail(c, utils.ErrInvalidParam, "id 不能为空")
		return
	}
	if err := models.DeleteTag(c.Request.Context(), req.ID); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.NoContent(c)
}
