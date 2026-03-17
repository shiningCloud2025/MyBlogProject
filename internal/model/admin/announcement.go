package modeladmin

import "time"

type Announcement struct {
	AnnouncementId          int64      `gorm:"primaryKey;autoIncrement:true;column:announcement_id" json:"announcementId"`
	AnnouncementTitle       *string    `gorm:"column:announcement_title" json:"announcementTitle"`
	AnnouncementContext     *string    `gorm:"column:announcement_context" json:"announcementContext"`
	AnnouncementUpdatedTime *time.Time `gorm:"column:announcement_updatedTime;autoUpdateTime" json:"announcementUpdatedTime"`
}

func (Announcement) TableName() string {
	return "myblog_announcement"
}
