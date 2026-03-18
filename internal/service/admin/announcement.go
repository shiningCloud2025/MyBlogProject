package srvadmin

import (
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	"context"
)

type AnnouncementService interface {
	CreateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error)
	UpdateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error)
	FindAnnouncementById(ctx context.Context, id int64) (*modeladmin.Announcement, error)
}

type announcementService struct {
	repo repoadmin.AnnouncementRepository
}

func (announcementService *announcementService) CreateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error) {
	return announcementService.repo.CreateAnnouncement(ctx, announcement)
}

func (announcementService *announcementService) UpdateAnnouncement(ctx context.Context, announcement *modeladmin.Announcement) (*modeladmin.Announcement, error) {
	return announcementService.repo.UpdateAnnouncement(ctx, announcement)
}

func (announcementService *announcementService) FindAnnouncementById(ctx context.Context, id int64) (*modeladmin.Announcement, error) {
	return announcementService.repo.FindAnnouncementById(ctx, id)
}

func NewAnnouncementService(repo repoadmin.AnnouncementRepository) AnnouncementService {
	return &announcementService{repo: repo}
}
