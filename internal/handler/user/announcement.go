package handleruser

import (
	userannouncementpb "MyBlogProject/gen/api/user/announcement"
	"MyBlogProject/internal/errs"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"

	"github.com/go-playground/validator/v10"
)

type AnnouncementHandler struct {
	userannouncementpb.UnimplementedAnnouncementServiceServer
	srv       srvadmin.AnnouncementService
	validator *validator.Validate
}

func (h *AnnouncementHandler) FindAnnouncementById(ctx context.Context, req *userannouncementpb.FindAnnouncementByIdRequest) (*userannouncementpb.AnnouncementResult, error) {
	const onlyId int64 = 1
	req.AnnouncementId = onlyId

	out, err := h.srv.FindAnnouncementById(ctx, req.AnnouncementId)
	if err != nil {
		return &userannouncementpb.AnnouncementResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &userannouncementpb.AnnouncementResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "公告不存在",
			Data: nil,
		}, nil
	}

	return &userannouncementpb.AnnouncementResult{
		Code: 200,
		Msg:  "success",
		Data: &userannouncementpb.Announcement{
			AnnouncementId:          out.AnnouncementId,
			AnnouncementTitle:       derefString(out.AnnouncementTitle),
			AnnouncementContext:     derefString(out.AnnouncementContext),
			AnnouncementUpdatedTime: toTimestamp(out.AnnouncementUpdatedTime),
		},
	}, nil
}

func NewUserAnnouncementHandler(srv srvadmin.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
