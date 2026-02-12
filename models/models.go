package models

import (
	"time"

	"gorm.io/gorm"
)

// Member 会员信息（支持软删除）
type Member struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Gender    string         `json:"gender" gorm:"default:'男'"`
	Age       int            `json:"age" gorm:"default:0"`
	Phone     string         `json:"phone" gorm:"default:''"`
	Balance   float64        `json:"balance" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// Transaction 交易流水（支持软删除）
type Transaction struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	MemberID  uint           `json:"member_id" gorm:"index"`
	Amount    float64        `json:"amount"`
	Type      string         `json:"type"` // recharge=充值, deduction=扣费
	Remark    string         `json:"remark"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// SystemSetting 系统设置
type SystemSetting struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	Phone            string    `json:"phone"`
	Email            string    `json:"email"`
	DefaultDeduction float64   `json:"default_deduction" gorm:"default:30"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// SystemLog 系统日志
type SystemLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
