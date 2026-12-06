package utils

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"ownblog/global"
)

// AuditLog 往 audit_logs 写一条后台操作审计。只增不改。
//
// 放在 utils 而不是某个 controller：删除类接口分散在 post / comment / taxonomy / showcase
// 多个 controller 里，需要一个公共出口；同时 IP / UA 只有 gin.Context 里有，model hook 拿不到。
//
// 这里用 raw INSERT 而不是 models 里的结构体，是为了避免 utils ↔ models 循环依赖
// （models 已经 import utils）。写入失败只记日志，绝不影响主流程。
func AuditLog(c *gin.Context, action, targetType string, targetID int64, detail any) {
	if global.DB == nil || c == nil {
		return
	}

	var detailArg any
	if detail != nil {
		if b, err := json.Marshal(detail); err == nil {
			detailArg = string(b)
		}
	}

	// actor_id 允许为空（如注册审计），未登录时传 NULL
	var actorArg any
	if userID := UserID(c); userID > 0 {
		actorArg = userID
	}

	ua := c.GetHeader("User-Agent")
	if len(ua) > 300 { // 列宽 VARCHAR(300)，超长会写失败
		ua = ua[:300]
	}

	if err := global.DB.WithContext(c.Request.Context()).Exec(
		`INSERT INTO audit_logs (actor_id, action, target_type, target_id, detail, ip, ua)
		 VALUES (?, ?, ?, ?, ?::jsonb, ?, ?)`,
		actorArg, action, targetType, targetID, detailArg, c.ClientIP(), ua,
	).Error; err != nil {
		if global.LOG != nil {
			global.LOG.Warn("写审计日志失败", zap.String("action", action), zap.Error(err))
		}
	}
}
