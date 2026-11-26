package file

import (
	"arlo-admin/internal/modules/file/handler"
	"arlo-admin/internal/modules/file/repository"
	"arlo-admin/internal/modules/file/service"
	casbinpkg "arlo-admin/pkg/casbin"
	"arlo-admin/pkg/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册文件管理模块路由
func RegisterRoutes(r *gin.RouterGroup, enforcer *casbinpkg.Enforcer) {
	repo := repository.NewFileRepository()
	svc := service.NewFileService(repo)
	h := handler.NewFileHandler(svc)

	// 管理操作：需要 JWT + Casbin 权限校验
	adminGroup := r.Group("/file")
	adminGroup.Use(middleware.JWTAuth(), middleware.CasbinAuth(enforcer))
	{
		adminGroup.POST("/upload", h.Upload)
		adminGroup.GET("/list", h.List)
		adminGroup.PUT("/:id/public", h.SetPublic)
		adminGroup.DELETE("/:id", h.Delete)
	}

	// 统一访问：/file/{accessKey}；公开免登，私有需 Authorization: Bearer
	r.GET("/file/:accessKey", h.Serve)
}
