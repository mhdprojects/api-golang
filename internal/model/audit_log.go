package model

import "time"

type AuditLog struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"index"`            // siapa
	Action    string `gorm:"size:50;not null"` // create/update/delete/login/logout
	Entity    string `gorm:"size:100"`         // model/table (Product, Category, User)
	EntityID  uint   `gorm:"index"`            // ID entitas
	Details   string `gorm:"type:text"`        // opsional: sebelum/sesudah
	IP        string `gorm:"size:45"`          // IPv4/IPv6
	UserAgent string `gorm:"size:255"`
	CreatedAt time.Time
}
