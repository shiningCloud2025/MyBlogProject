package modeluser

import "time"

type User struct {
	UserId                 int64      `gorm:"primaryKey;autoIncrement:true;column:user_id" json:"userId"`
	UserAccount            *string    `gorm:"column:user_account"     json:"userAccount"`
	UserName               *string    `gorm:"column:user_name"                  json:"userName"`
	UserEmail              *string    `gorm:"column:user_email"                 json:"userEmail"`
	UserPhone              *string    `gorm:"column:user_phone"                 json:"userPhone"`
	UserPassword           *string    `gorm:"column:user_password"              json:"userPassword"`
	UserImg                *string    `gorm:"column:user_img"                   json:"userImg"`
	UserIsActive           *int8      `gorm:"column:user_isActive;default:0"    json:"userIsActive"`
	UserLoginIpAddress     *string    `gorm:"column:user_loginIpAddress"        json:"userLoginIpAddress"`
	UserLoginActualAddress *string    `gorm:"column:user_loginActualAddress"    json:"userLoginActualAddress"`
	UserLoginTime          *time.Time `gorm:"column:user_loginTime"             json:"userLoginTime"`
	UserCreatedTime        *time.Time `gorm:"column:user_createdTime;autoCreateTime"      json:"userCreatedTime"`
}

func (User) TableName() string {
	return "myblog_user"
}
