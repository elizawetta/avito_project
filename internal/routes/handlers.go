package routes

import (
	"avito_project/internal/models"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"net/http"
	"slices"
	"time"
)

func AddTeamHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var team models.Team
		var cnt int64

		if err := c.ShouldBindJSON(&team); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		db.Model(&models.Team{}).Where("team_name = ?", team.TeamName).Count(&cnt)
		if cnt > 0 {
			c.JSON(
				http.StatusBadRequest,
				models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.TEAMEXISTS,
						Message: "team_name already exists",
					},
				})
			return
		}

		if err := db.Create(&team).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		for _, m := range team.Members {
			user := models.User{
				UserId:   m.UserID,
				Username: m.Username,
				IsActive: m.IsActive,
				TeamName: team.TeamName,
			}
			if err := db.Save(&user).Error; err != nil {
				c.JSON(http.StatusInternalServerError, models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.NOCANDIDATE,
						Message: "не удалось создать пользователя",
					}})
				return
			}
		}
		c.JSON(http.StatusCreated, gin.H{
			"message": "Команда создана",
			"team":    team,
		})
	}
}

func GetTeamHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		teamName := c.Query("team_name")
		if teamName == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "team_name query parameter is required",
			})
			return
		}
		err := db.Where("team_name = ?", teamName).First(&models.Team{}).Error
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "resource not found",
				},
			})
			return
		}
		var ans []struct {
			UserId   string `json:"user_id"`
			Username string `json:"username"`
			IsActive bool   `json:"is_active"`
		}
		err = db.
			Table("team_members").
			Select("user_id, username, is_active").
			Where("team_name = ?", teamName).
			Scan(&ans).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(
					http.StatusNotFound,
					models.ErrorResponse{
						Error: models.ErrorDetail{
							Code:    models.NOTFOUND,
							Message: "resource not found",
						},
					})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"team_name": teamName,
			"members":   ans,
		})
	}
}

func UserSetIsActiveHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.RequestUserStatus
		var user models.User
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.First(&user, "user_id = ?", req.UserID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.NOTFOUND,
						Message: "resource not found",
					},
				})
				return
			}
			c.JSON(
				http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userIdJSON := fmt.Sprintf(`["%s"]`, req.UserID)
		var cnt int64
		db.Model(&models.PullRequest{}).Where(
			"status = ? and assigned_reviewers @> ?",
			models.PullRequestStatusOPEN, userIdJSON).
			Count(&cnt)
		if cnt > 0 && *req.IsActive == false {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.PREXISTS,
					Message: "нельзя деактивировать, у пользователя есть активные pr",
				},
			})
			return
		}

		user.IsActive = *req.IsActive
		if err := db.Save(&user).Error; err != nil {
			c.JSON(
				http.StatusInternalServerError,
				gin.H{
					"error": err.Error(),
				})
			return
		}

		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func CreatePullRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		createdAt := time.Now()
		var req models.CreatePullRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(
				http.StatusBadRequest,
				gin.H{
					"error": err.Error(),
				})
			return
		}
		var user models.User
		if err := db.First(&user, "user_id = ?", req.AuthorId).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.NOTFOUND,
						Message: "resource not found",
					},
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var reviewers []string
		err := db.Model(&models.User{}).
			Select("user_id").
			Where("team_name = ? and user_id != ? and is_active = true",
				user.TeamName, req.AuthorId).
			Order("RANDOM()").
			Limit(2).
			Find(&reviewers).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "ошибка при получении пользователей",
				},
			})
			return
		}
		var cnt int64
		err = db.Model(&models.PullRequest{}).
			Where("pull_request_id = ?", req.PullRequestId).
			Count(&cnt).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if cnt > 0 {
			c.JSON(http.StatusConflict,
				models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.PREXISTS,
						Message: "PR id already exists",
					},
				})
			return
		}

		jsonReviewers, err := json.Marshal(reviewers)
		pr := models.PullRequest{
			AssignedReviewers: datatypes.JSON(jsonReviewers),
			AuthorId:          req.AuthorId,
			CreatedAt:         &createdAt,
			MergedAt:          nil,
			PullRequestId:     req.PullRequestId,
			PullRequestName:   req.PullRequestName,
			Status:            models.PullRequestStatusOPEN,
		}
		err = db.Create(&pr).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"pr": pr,
		})
	}
}

func MergePullRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		mergedAt := time.Now()
		var req struct {
			PullRequestId string `json:"pull_request_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var pr models.PullRequest
		if err := db.First(&pr, "pull_request_id = ?", req.PullRequestId).Error; err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "resource not found",
				},
			})
			return
		}
		if pr.Status == models.PullRequestStatusOPEN {
			pr.Status = models.PullRequestStatusMERGED
			pr.MergedAt = &mergedAt
			db.Save(&pr)
		}
		c.JSON(http.StatusOK, gin.H{
			"pr": pr,
		})

	}
}

func ReassignPullRequestHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.PullRequestReassign
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var pr models.PullRequest
		var user models.User
		err2 := db.First(&user, "user_id = ?", req.OldReviewerId).Error
		err1 := db.First(&pr, "pull_request_id = ?", req.PullRequestId).Error
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "resource not found",
				},
			})
			return
		}

		if pr.Status == models.PullRequestStatusMERGED {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.PRMERGED,
					Message: "cannot reassign on merged PR",
				},
			})
			return
		}

		var assigned []string
		_ = json.Unmarshal(pr.AssignedReviewers, &assigned)
		var reviewers []string
		_ = json.Unmarshal(pr.AssignedReviewers, &reviewers)

		found := slices.Contains(reviewers, user.UserId)

		if !found {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "resource not found",
				},
			})
			return
		}
		db.Model(&models.User{}).
			Where("team_name = ? AND is_active = true AND user_id NOT IN ?",
				user.TeamName, append(assigned, pr.AuthorId)).
			Order("RANDOM()").
			Limit(1).
			Pluck("user_id", &reviewers)
		if len(reviewers) == 0 {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOCANDIDATE,
					Message: "некого назначить",
				},
			})
			return
		}

		if assigned[0] == req.OldReviewerId {
			assigned[0] = reviewers[0]
		} else if assigned[1] == req.OldReviewerId {
			assigned[1] = reviewers[0]
		}
		AssignedReviewers, _ := json.Marshal(assigned)
		pr.AssignedReviewers = AssignedReviewers
		c.JSON(http.StatusOK, gin.H{
			"pr": pr,
		})
	}
}

func GetUsersReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Query("user_id")
		if userId == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "user_id query parameter is required",
			})
			return
		}
		if err := db.First(&models.User{}, "user_id = ?", userId).Error; err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTFOUND,
					Message: "resource not found",
				},
			})
			return
		}
		var pr []models.PullRequest
		userIdJSON := fmt.Sprintf(`["%s"]`, userId)
		db.Where("assigned_reviewers @> ?", userIdJSON).Find(&pr)
		if len(pr) == 0 {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: models.ErrorDetail{
					Code:    models.NOTASSIGNED,
					Message: "user is not assigned reviewers",
				},
			})
			return
		}
		var prs []models.PullRequestShort
		for _, i := range pr {
			prs = append(prs, models.PullRequestShort{
				PullRequestId:   i.PullRequestId,
				AuthorId:        i.AuthorId,
				PullRequestName: i.PullRequestName,
				Status:          i.Status,
			})
		}
		c.JSON(http.StatusOK,
			gin.H{
				"user_id":       userId,
				"pull_requests": prs,
			})
	}
}

func GetStatistics(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var userCount, prCount, teamsCount int64
		var openPRCount, mergedPRCount int64
		var activeUserCount, deactivatedUserCount int64
		db.Model(&models.PullRequest{}).Where("status = ?", models.PullRequestStatusOPEN).Count(&openPRCount)
		db.Model(&models.PullRequest{}).Where("status = ?", models.PullRequestStatusMERGED).Count(&mergedPRCount)
		db.Model(&models.Team{}).Count(&teamsCount)
		db.Model(&models.User{}).Where("is_active = ?", true).Count(&activeUserCount)
		db.Model(&models.User{}).Where("is_active = ?", false).Count(&deactivatedUserCount)
		prCount = openPRCount + mergedPRCount
		userCount = activeUserCount + deactivatedUserCount

		var prs []models.PullRequest
		db.Find(&prs)
		assignments := make(map[string]int)
		for _, pr := range prs {
			var reviewers []string
			_ = json.Unmarshal(pr.AssignedReviewers, &reviewers)
			for _, reviewer := range reviewers {
				assignments[reviewer]++
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"user_count":                      userCount,
			"active_user_count":               activeUserCount,
			"deactivated_user_count":          deactivatedUserCount,
			"teams_count":                     teamsCount,
			"open_pr_count":                   openPRCount,
			"merged_pr_count":                 mergedPRCount,
			"pr_count":                        prCount,
			"количество pr для пользователей": assignments,
		})
	}
}

func DeactivateUsersAndReassignPRs(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.DeactivateUsersRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		var users []models.User
		db.Where("team_name = ?", req.TeamName).Find(&users)

		// все ли id принадлежат команде
		seen := make(map[string]bool)
		for _, v := range users {
			seen[v.UserId] = true
		}
		for _, v := range req.UserIDs {
			if !seen[v] {
				c.JSON(http.StatusBadRequest, models.ErrorResponse{
					Error: models.ErrorDetail{
						Code:    models.NOTFOUND,
						Message: "user not found",
					},
				})
				return
			}
		}

		// найти всех пользователей, которых можно будет переназначить
		var activeUsers []models.User
		db.Where("team_name = ? AND user_id NOT IN ? AND is_active = ?",
			req.TeamName, req.UserIDs, true).
			Find(&activeUsers)

		var prs []models.PullRequest
		query := `
			SELECT *
			FROM pull_requests
			WHERE status = ? AND EXISTS (
				SELECT 1
				FROM jsonb_array_elements_text(assigned_reviewers) AS reviewer
				WHERE reviewer = ANY(?) 
			)
		`
		db.Raw(query, models.PullRequestStatusOPEN, pq.Array(req.UserIDs)).Scan(&prs)
		for i := range prs {
			pr := &prs[i]
			var assignedReviewersForPR []string // назначенные на данный pr
			_ = json.Unmarshal(pr.AssignedReviewers, &assignedReviewersForPR)
			// если есть назначенные, но их не на кого заменить
			if len(assignedReviewersForPR) > 0 {
				if len(activeUsers) == 0 || (len(activeUsers) == 1 && activeUsers[0].UserId == pr.AuthorId) {
					c.JSON(http.StatusBadRequest, models.ErrorResponse{
						Error: models.ErrorDetail{
							Code:    models.NOCANDIDATE,
							Message: "no user for pull request",
						},
					})
					return
				}
			}
			// если назначен только 1
			var reviewerID []string
			if len(assignedReviewersForPR) == 1 {
				reviewerID = []string{activeUsers[0].UserId}
				if activeUsers[0].UserId == pr.AuthorId {
					reviewerID = []string{activeUsers[1].UserId}
				}
			} else if len(assignedReviewersForPR) == 2 { // если назначено два
				// смотрим, кто из двух есть в списке на деактивацию
				_, ok1 := seen[assignedReviewersForPR[0]]
				_, ok2 := seen[assignedReviewersForPR[1]]
				if ok1 && ok2 {
					// если оба на деактивацию, то берем 1 или 2(если возможно)
					for _, r := range activeUsers {
						if len(reviewerID) == 2 {
							break
						}
						if r.UserId != pr.AuthorId {
							reviewerID = append(reviewerID, r.UserId)
						}
					}
				} else if !ok1 { // если на деактивацию только второй
					reviewerID = []string{assignedReviewersForPR[0]}
					for _, r := range activeUsers {
						if r.UserId != assignedReviewersForPR[0] && r.UserId != pr.AuthorId {
							reviewerID = append(reviewerID, r.UserId)
							break
						}
					}
				} else if !ok2 { // если на деактивацию только первый
					reviewerID = []string{assignedReviewersForPR[1]}
					for _, r := range activeUsers {
						if r.UserId != assignedReviewersForPR[1] && r.UserId != pr.AuthorId {
							reviewerID = append(reviewerID, r.UserId)
							break
						}
					}
				}
				jsonData, _ := json.Marshal(reviewerID)
				pr.AssignedReviewers = jsonData

			}
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.User{}).
				Where("user_id IN ?", req.UserIDs).
				Update("is_active", false).Error; err != nil {
				return err // если ошибка, транзакция откатится
			}

			for _, pr := range prs {
				if err := tx.Model(&pr).Update(
					"assigned_reviewers", pr.AssignedReviewers).Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"pull_requests": prs,
			"users":         users,
		})

	}
}
