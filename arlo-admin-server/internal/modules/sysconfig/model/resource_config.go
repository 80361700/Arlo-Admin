package model

import "time"

// SysResourceConfig 资源配置（文件存储 / 短信），独立于 sys_config
type SysResourceConfig struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Kind      string    `gorm:"uniqueIndex;size:32;not null" json:"kind"` // storage | sms
	Content   string    `gorm:"type:text;not null" json:"content"`        // JSON
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (SysResourceConfig) TableName() string { return "sys_resource_config" }
