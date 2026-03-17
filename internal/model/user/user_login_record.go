package modeluser

import "time"

type UserLoginRecord struct {
	UserLoginRecordId                 int64      `gorm:"primaryKey;autoIncrement:true;column:userLoginRecord_id"        json:"userLoginRecordId"`
	UserLoginRecordUserId             int64      `gorm:"column:userLoginRecord_userId"                                  json:"userLoginRecordUserId"`
	UserLoginRecordLoginTime          *time.Time `gorm:"column:userLoginRecord_loginTime;autoCreateTime"               json:"userLoginRecordLoginTime"`
	UserLoginRecordLoginIpAddress     *string    `gorm:"column:userLoginRecord_loginIpAddress"          json:"userLoginRecordLoginIpAddress"`
	UserLoginRecordLoginActualAddress *string    `gorm:"column:userLoginRecord_loginActualAddress"      json:"userLoginRecordLoginActualAddress"`
}

func (UserLoginRecord) TableName() string {
	return "myblog_userLoginRecord"
}
