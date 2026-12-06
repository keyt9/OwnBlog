package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// AdminCategoryCreate 处理 POST /api/v1/admin/categories/create。
func AdminCategoryCreate(c *gin.Context) {
	var req models.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	row, err := models.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusCreated, row)
}

// AdminCategoryUpdate 处理 POST /api/v1/admin/categories/update。
func AdminCategoryUpdate(c *gin.Context) {
	var req models.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if err := models.UpdateCategory(c.Request.Context(), &req); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": req.ID})
}

// AdminCategoryDelete 处理 POST /api/v1/admin/categories/delete。
func AdminCategoryDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}
	if err := models.DeleteCategory(c.Request.Context(), req.ID); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	utils.AuditLog(c, "category.delete", "category", req.ID, nil)
	c.Status(http.StatusNoContent)
}

// AdminTagCreate 处理 POST /api/v1/admin/tags/create。
func AdminTagCreate(c *gin.Context) {
	var req models.TagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	row, err := models.CreateTag(c.Request.Context(), &req)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusCreated, row)
}

// AdminTagUpdate 处理 POST /api/v1/admin/tags/update。
func AdminTagUpdate(c *gin.Context) {
	var req models.TagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if err := models.UpdateTag(c.Request.Context(), &req); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": req.ID})
}

// AdminTagDelete 处理 POST /api/v1/admin/tags/delete。
func AdminTagDelete(c *gin.Context) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id 不能为空"})
		return
	}
	if err := models.DeleteTag(c.Request.Context(), req.ID); err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	utils.AuditLog(c, "tag.delete", "tag", req.ID, nil)
	c.Status(http.StatusNoContent)
}
