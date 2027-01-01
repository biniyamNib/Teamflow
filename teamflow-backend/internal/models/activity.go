package models

import "time"

type Activity struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspaceId"`
	UserID      *string   `json:"userId"`
	UserName    string    `json:"userName"`
	Action      string    `json:"action"`
	Target      string    `json:"target"`
	ProjectID   *string   `json:"projectId"`
	TaskID      *string   `json:"taskId"`
	CreatedAt   time.Time `json:"createdAt"`
}
