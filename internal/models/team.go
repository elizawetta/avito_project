package models

type TeamMember struct {
	UserID   string `gorm:"primaryKey" json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
	TeamName string `json:"team_name"`
}

type Team struct {
	TeamName string       `gorm:"primaryKey" json:"team_name"`
	Members  []TeamMember `gorm:"foreignKey:TeamName;references:TeamName" json:"members"`
}

type DeactivateUsersRequest struct {
	TeamName string   `json:"team_name" binding:"required"`
	UserIDs  []string `json:"user_ids" binding:"required"`
}
