package models

import (
	"gorm.io/datatypes"
	"time"
)

const (
	PullRequestStatusMERGED PullRequestStatus = "MERGED"
	PullRequestStatusOPEN   PullRequestStatus = "OPEN"
)

type PullRequest struct {
	AssignedReviewers datatypes.JSON    `json:"assigned_reviewers"`
	AuthorId          string            `json:"author_id"`
	CreatedAt         *time.Time        `json:"createdAt"`
	MergedAt          *time.Time        `json:"mergedAt"`
	PullRequestId     string            `json:"pull_request_id" gorm:"primaryKey"`
	PullRequestName   string            `json:"pull_request_name"`
	Status            PullRequestStatus `json:"status"`
}

type PullRequestStatus string

type PullRequestShort struct {
	AuthorId        string            `json:"author_id"`
	PullRequestId   string            `json:"pull_request_id"`
	PullRequestName string            `json:"pull_request_name"`
	Status          PullRequestStatus `json:"status"`
}

type CreatePullRequest struct {
	PullRequestId   string `json:"pull_request_id" binding:"required"`
	PullRequestName string `json:"pull_request_name" binding:"required"`
	AuthorId        string `json:"author_id" binding:"required"`
}

type PullRequestReassign struct {
	PullRequestId string `json:"pull_request_id" binding:"required"`
	OldReviewerId string `json:"old_reviewer_id" binding:"required"`
}
