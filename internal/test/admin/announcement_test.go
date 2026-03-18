package handeradmin

import (
	announcementpb "MyBlogProject/gen/api/admin/announcement"
	handleradmin "MyBlogProject/internal/handler/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"MyBlogProject/internal/test"
	"MyBlogProject/pkg/mysql"
	"context"
	"testing"

	"github.com/go-playground/validator/v10"
)

func newAnnouncementHandlerForTest(t *testing.T) *handleradmin.AnnouncementHandler {
	t.Helper()

	cfg := test.Load(t)

	if err := mysql.InitMySQL(&cfg.MySQL); err != nil {
		t.Fatalf("InitMySQL 失败: %v", err)
	}
	db := mysql.GetMySQL()

	announcementRepo := repoadmin.NewAnnouncementRepository(db)
	announcementService := srvadmin.NewAnnouncementService(announcementRepo)

	return &handleradmin.AnnouncementHandler{
		// NewAnnouncementHandler 里面也是这么干的，这里直接手动写一份
		Srv:       announcementService,
		Validator: validator.New(),
	}
}

func TestUpdateAnnouncement(t *testing.T) {
	h := newAnnouncementHandlerForTest(t)

	req := &announcementpb.UpdateAnnouncementRequest{
		AnnouncementId:      1,
		AnnouncementTitle:   "我的博客平台公告(单元测试版)",
		AnnouncementContext: "欢迎来到我的博客平台",
	}

	resp, err := h.UpdateAnnouncement(context.Background(), req)
	if err != nil {
		t.Fatalf("UpdateAnnouncement 返回 error: %v", err)
	}
	println(resp.Msg)
}
