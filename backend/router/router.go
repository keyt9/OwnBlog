package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"ownblog/controllers"
	"ownblog/global"
	"ownblog/middlewares"
)

// 路由级限流规则：集中放这里，handler 里不写 if。
// 没配的路由由 GlobalLimit 兜底（单 IP 300/分）。
var limitRules = map[string]middlewares.LimitRule{
	"/api/v1/captcha/create":   {Bucket: 20, Per: time.Hour},   // 验证码接口自己也会生成 PNG + 写 Redis
	"/api/v1/users/create":     {Bucket: 3, Per: time.Hour},    // 注册：真人一小时内不会注册 4 个号
	"/api/v1/sessions/create":  {Bucket: 5, Per: time.Minute},  // 登录：bcrypt 250ms/次，必须卡死
	"/api/v1/sessions/refresh": {Bucket: 30, Per: time.Minute}, // 刷新：前端 401 时自动触发，留足余量
}

// Setup 注册所有路由。
// 全站统一 POST + JSON body：方法不承载语义，动作写在路径末段。
func Setup() *gin.Engine {
	if global.CONF.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.RedirectTrailingSlash = false
	r.MaxMultipartMemory = 8 << 20 // 8MB，上传走磁盘缓冲而不是全塞内存

	// 中间件顺序有讲究：
	// Recovery 最外层兜 panic；RequestID 要早于日志；CORS 早于限流（预检不吃配额）；
	// GlobalLimit 在认证之前——未认证的洪水要最先挡掉，省掉后面的 bcrypt 与 DB。
	r.Use(
		middlewares.Recovery(),
		middlewares.RequestID(),
		middlewares.AccessLog(),
		middlewares.CORS(),
		middlewares.GlobalLimit(),
	)

	// 探针：Docker/K8s 只发 GET，属于全 POST 的合法例外
	r.GET("/healthz", controllers.Health)
	r.GET("/readyz", controllers.Ready)

	v1 := r.Group("/api/v1", middlewares.RouteLimit(limitRules))
	{
		// —— 站点 ——
		v1.POST("/site/detail", controllers.SiteDetail)
		v1.POST("/categories/list", controllers.CategoryList)
		v1.POST("/tags/list", controllers.TagList)

		// —— 展示内容（公开）——
		v1.POST("/skills/list", controllers.SkillList)
		v1.POST("/projects/list", controllers.ProjectList)
		v1.POST("/projects/detail", controllers.ProjectDetail)
		v1.POST("/interests/list", controllers.InterestList)

		// —— 认证 ——
		v1.POST("/captcha/create", controllers.CaptchaCreate)
		v1.POST("/users/create", controllers.Register)
		v1.POST("/sessions/create", controllers.SessionCreate)
		v1.POST("/sessions/refresh", controllers.RefreshToken)

		// —— 文章（公开，带 token 时多返回 liked）——
		posts := v1.Group("/posts", middlewares.OptionalAuthentication())
		{
			posts.POST("/list", controllers.PostList)
			posts.POST("/detail", controllers.PostDetail)
		}

		// —— 评论（公开读、登录写）——
		v1.POST("/comments/list", middlewares.OptionalAuthentication(), controllers.CommentList)

		// —— 当前用户 ——
		me := v1.Group("/users", middlewares.RequireAuthentication())
		{
			me.POST("/profile", controllers.Profile)
		}

		// 发评论要登录（未登录不能匿名评论）
		v1.POST("/comments/create", middlewares.RequireAuthentication(), controllers.CommentCreate)

		// —— 后台（需要权限码）——
		admin := v1.Group("/admin", middlewares.RequireAuthentication())
		{
			// 文章：读 / 写 / 发布 / 删除 各挂自己的权限码
			posts := admin.Group("/posts")
			{
				posts.POST("/list", middlewares.RequirePerm("post:read"), controllers.AdminPostList)
				posts.POST("/detail", middlewares.RequirePerm("post:read"), controllers.AdminPostDetail)
				posts.POST("/create", middlewares.RequirePerm("post:create"), controllers.AdminPostCreate)
				posts.POST("/update", middlewares.RequirePerm("post:update"), controllers.AdminPostUpdate)
				posts.POST("/publish", middlewares.RequirePerm("post:publish"), controllers.AdminPostPublish)
				posts.POST("/unpublish", middlewares.RequirePerm("post:publish"), controllers.AdminPostUnpublish)
				posts.POST("/delete", middlewares.RequirePerm("post:delete"), controllers.AdminPostDelete)
			}

			comments := admin.Group("/comments", middlewares.RequirePerm("comment:moderate"))
			{
				comments.POST("/list", controllers.AdminCommentList)
				comments.POST("/approve", controllers.AdminCommentApprove)
				comments.POST("/hide", controllers.AdminCommentHide)
				comments.POST("/delete", controllers.AdminCommentDelete)
			}

			// 分类与标签：能改文章的人就能维护它们
			taxonomy := admin.Group("", middlewares.RequirePerm("post:update"))
			{
				taxonomy.POST("/categories/create", controllers.AdminCategoryCreate)
				taxonomy.POST("/categories/update", controllers.AdminCategoryUpdate)
				taxonomy.POST("/categories/delete", controllers.AdminCategoryDelete)
				taxonomy.POST("/tags/create", controllers.AdminTagCreate)
				taxonomy.POST("/tags/update", controllers.AdminTagUpdate)
				taxonomy.POST("/tags/delete", controllers.AdminTagDelete)
			}

			files := admin.Group("/files", middlewares.RequirePerm("file:upload"))
			{
				files.POST("/create", controllers.FileCreate)
			}
		}
	}

	return r
}
