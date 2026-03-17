package modeladmin

import "time"

type Ad struct {
	AdId        int64      `gorm:"primaryKey;autoIncrement:true;column:ad_id" json:"adId"`
	AdTitle     *string    `gorm:"column:ad_title" json:"adTitle"`
	AdPicture   *string    `gorm:"column:ad_picture" json:"adPicture"`
	AdLink      *string    `gorm:"column:ad_link" json:"adLink"`
	AdStartTime *time.Time `gorm:"column:ad_startTime" json:"adStartTime"`
	AdEndTime   *time.Time `gorm:"column:ad_endTime" json:"adEndTime"`
	Deleted     *int8      `gorm:"column:deleted" json:"deleted"`
}

func (Ad) TableName() string {
	return "myblog_ad"
}
