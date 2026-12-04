package controllers

import (
	"github.com/gin-gonic/gin"

	"ownblog/models"
	"ownblog/utils"
)

// SkillList 处理 POST /api/v1/skills/list。返回扁平列表，前端按 category 分组。
func SkillList(c *gin.Context) {
	rows, err := models.ListSkills(c.Request.Context())
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"items": rows})
}

// ProjectList 处理 POST /api/v1/projects/list。
func ProjectList(c *gin.Context) {
	var req struct {
		FeaturedOnly bool `json:"featuredOnly"`
	}
	_ = c.ShouldBindJSON(&req)

	rows, err := models.ListProjects(c.Request.Context(), req.FeaturedOnly)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"items": rows})
}

// ProjectDetail 处理 POST /api/v1/projects/detail。
func ProjectDetail(c *gin.Context) {
	var req struct {
		Slug string `json:"slug"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Slug == "" {
		utils.FailDetail(c, utils.ErrInvalidParam, "slug 不能为空")
		return
	}

	p, err := models.GetProject(c.Request.Context(), req.Slug)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, p)
}

// InterestList 处理 POST /api/v1/interests/list。
func InterestList(c *gin.Context) {
	var req struct {
		Category string `json:"category"`
	}
	_ = c.ShouldBindJSON(&req)

	rows, err := models.ListInterests(c.Request.Context(), req.Category)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, gin.H{"items": rows})
}
