// api/router.go
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sintaro/FlowGrid/backend/api/handler"
)

// SetupRouter はAuthHandlerとTaskHandlerを受け取り、ルーターをセットアップします
func SetupRouter(authHandler *handler.AuthHandler, taskHandler *handler.TaskHandler, projectHandler *handler.ProjectHandler) *gin.Engine {
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	// ヘルスチェックエンドポイント
	r.GET("/health", healthCheck)

	// ルーティング設定
	// ハンドラーのメソッドを呼び出す形に修正
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	authRequired := r.Group("/")
	authRequired.Use(authHandler.Authenticate)
	{
		authRequired.GET("/profile", authHandler.Profile)
		authRequired.POST("/logout", authHandler.Logout)

		// タスク関連のルート
		authRequired.GET("/tasks", taskHandler.GetAllTasksGroupedByStatus)
		authRequired.GET("/tasks/filter", taskHandler.GetTasksByStatus)

		// プロジェクト進捗率関連のルート
		authRequired.GET("/projects/progress", projectHandler.GetAllProjectsProgress)
		authRequired.GET("/projects/:id/progress", projectHandler.GetProjectProgress)
		authRequired.GET("/sprints/:id/progress", projectHandler.GetSprintProgress)
	}

	return r
}

// healthCheck はヘルスチェックエンドポイントのハンドラー
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Server is running",
	})
}
