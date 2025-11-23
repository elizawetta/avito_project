package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) *gin.Engine {
	r.POST("/team/add", AddTeamHandler(db))

	r.GET("team/get", GetTeamHandler(db))

	r.POST("users/setIsActive", UserSetIsActiveHandler(db))

	r.POST("pullRequest/create", CreatePullRequestHandler(db))

	r.POST("pullRequest/merge", MergePullRequestHandler(db))

	r.POST("pullRequest/reassign", ReassignPullRequestHandler(db))

	r.POST("team/deactivate_users", DeactivateUsersAndReassignPRs(db))

	r.GET("users/getReview", GetUsersReview(db))

	r.GET("statistic/", GetStatistics(db))
	return r
}
