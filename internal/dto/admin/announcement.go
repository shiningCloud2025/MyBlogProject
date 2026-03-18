package dtoadmin

type CreateAnnouncementDTO struct {
	AnnouncementTitle   string `validate:"required,min=1"` // 标题
	AnnouncementContext string `validate:"required,min=1"` // 内容
}

// 修改公告 DTO
type UpdateAnnouncementDTO struct {
	AnnouncementId      int64  `validate:"required,gt=0"`
	AnnouncementTitle   string `validate:"required,min=1"`
	AnnouncementContext string `validate:"required,min=1"`
}
