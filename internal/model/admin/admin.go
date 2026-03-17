package modeladmin

import "time"

type Admin struct {
	AdminId                 int64      `gorm:"primaryKey;autoIncrement:true;column:admin_id"  json:"adminId"`
	AdminAccount            *string    `gorm:"column:admin_account" json:"adminAccount"`
	AdminName               *string    `gorm:"column:admin_name" json:"adminName"`
	AdminEmail              *string    `gorm:"column:admin_email" json:"adminEmail"`
	AdminPhone              *string    `gorm:"column:admin_phone" json:"adminPhone"`
	AdminPassword           *string    `gorm:"column:admin_password" json:"adminPassword"`
	AdminImg                *string    `gorm:"column:admin_img" json:"adminImg"`
	AdminLoginIpAddress     *string    `gorm:"column:admin_loginIpAddress" json:"adminLoginIpAddress"`
	AdminLoginActualAddress *string    `gorm:"column:admin_loginActualAddress" json:"adminLoginActualAddress"  `
	AdminLoginTime          *time.Time `gorm:"column:admin_loginTime" json:"adminLoginTime"`
	AdminCreatedTime        *time.Time `gorm:"column:admin_createdTime;autoCreateTime" json:"adminCreatedTime"`
}

func (Admin) TableName() string {
	return "myblog_admin"
}
