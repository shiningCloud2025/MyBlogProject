package repoadmin

import (
	"context"

	modeladmin "MyBlogProject/internal/model/admin"

	"gorm.io/gorm"
)

type AnnouncementRepository interface {
	CreateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error)
	UpdateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error)
	FindAnnouncementById(ctx context.Context, id int64) (*modeladmin.Announcement, error)
}

type announcementRepo struct {
	db *gorm.DB
}

func (announcementRepo *announcementRepo) CreateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error) {
	if err := announcementRepo.db.WithContext(ctx).Create(announcement).Error; err != nil {
		return nil, err
	}
	return announcement, nil
}

func (announcementRepo *announcementRepo) UpdateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error) {
	// 仅仅修改要传的,所以用updates
	if err := announcementRepo.db.WithContext(ctx).Model(announcement).Updates(announcement).Error; err != nil {
		return nil, err
	}
	return announcement, nil
}

func (announcementRepo *announcementRepo) FindAnnouncementById(ctx context.Context, id int64) (*modeladmin.Announcement, error) {
	var announcement modeladmin.Announcement
	if err := announcementRepo.db.WithContext(ctx).First(&announcement, id).Error; err != nil {
		return nil, err
	}
	return &announcement, nil
}

func NewAnnouncementRepository(db *gorm.DB) AnnouncementRepository {
	return &announcementRepo{db: db}
}
