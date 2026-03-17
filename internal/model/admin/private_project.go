package modeladmin

import "time"

type PrivateProject struct {
	PrivateProjectId          int64      `gorm:"primaryKey;autoIncrement:true;column:privateProject_id" json:"privateProjectId"`
	PrivateProjectName        *string    `gorm:"column:privateProject_name" json:"privateProjectName"`
	PrivateProjectImg         *string    `gorm:"column:privateProject_img" json:"privateProjectImg"`
	PrivateProjectIntroduce   *string    `gorm:"column:privateProject_introduce" json:"privateProjectIntroduce"`
	PrivateProjectLink        *string    `gorm:"column:privateProject_link" json:"privateProjectLink"`
	PrivateProjectGithub      *string    `gorm:"column:privateProject_github" json:"privateProjectGithub"`
	PrivateProjectIsShow      *int8      `gorm:"column:privateProject_isShow" json:"privateProjectIsShow"`
	PrivateProjectIsFinished  *int8      `gorm:"column:privateProject_isFinished" json:"privateProjectIsFinished"`
	Deleted                   *int8      `gorm:"column:deleted" json:"deleted"`
	PrivateProjectCreatedTime *time.Time `gorm:"column:privateProject_createdTime;autoCreateTime" json:"privateProjectCreatedTime"`
}

func (PrivateProject) TableName() string {
	return "myblog_privateProject"
}
