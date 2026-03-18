package handleradmin

import (
	announcementpb "MyBlogProject/gen/api/admin/announcement"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
)

type AnnouncementHandler struct {
	announcementpb.UnimplementedAnnouncementServiceServer
	Srv       srvadmin.AnnouncementService
	Validator *validator.Validate
}

func (ah *AnnouncementHandler) CreateAnnouncement(ctx context.Context, req *announcementpb.CreateAnnouncementRequest) (*announcementpb.AnnouncementResult, error) {
	dto := dtoadmin.CreateAnnouncementDTO{
		AnnouncementTitle:   req.AnnouncementTitle,
		AnnouncementContext: req.AnnouncementContext,
	}

	if err := ah.Validator.Struct(dto); err != nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	// ===== 关键：限制只能有一条公告 =====
	// 约定系统里只有一条公告，id 固定从 1 开始
	const onlyId int64 = 1
	old, err := ah.Srv.FindAnnouncementById(ctx, onlyId)

	if old != nil {
		// 已经有公告了，不允许再创建
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "公告已存在，请使用修改接口",
			Data: nil,
		}, nil
	}

	now := time.Now()
	title := dto.AnnouncementTitle
	contextStr := dto.AnnouncementContext

	announcementModel := &modeladmin.Announcement{
		AnnouncementTitle:       &title,
		AnnouncementContext:     &contextStr,
		AnnouncementUpdatedTime: &now,
	}

	out, err := ah.Srv.CreateAnnouncement(ctx, announcementModel)
	if err != nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &announcementpb.AnnouncementResult{
		Code: 200,
		Msg:  "success",
		Data: &announcementpb.Announcement{
			AnnouncementId:          out.AnnouncementId,
			AnnouncementTitle:       derefString(out.AnnouncementTitle),
			AnnouncementContext:     derefString(out.AnnouncementContext),
			AnnouncementUpdatedTime: toTimestamp(out.AnnouncementUpdatedTime),
		},
	}
	return resp, nil
}

func (ah *AnnouncementHandler) UpdateAnnouncement(ctx context.Context, req *announcementpb.UpdateAnnouncementRequest) (*announcementpb.AnnouncementResult, error) {
	dto := dtoadmin.UpdateAnnouncementDTO{
		AnnouncementId:      req.AnnouncementId,
		AnnouncementTitle:   req.AnnouncementTitle,
		AnnouncementContext: req.AnnouncementContext,
	}

	if err := ah.Validator.Struct(dto); err != nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	now := time.Now()

	title := dto.AnnouncementTitle
	contextStr := dto.AnnouncementContext

	announcementModel := &modeladmin.Announcement{
		AnnouncementId:          dto.AnnouncementId,
		AnnouncementTitle:       &title,
		AnnouncementContext:     &contextStr,
		AnnouncementUpdatedTime: &now,
	}

	out, err := ah.Srv.UpdateAnnouncement(ctx, announcementModel)
	if err != nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &announcementpb.AnnouncementResult{
		Code: 200,
		Msg:  "success",
		Data: &announcementpb.Announcement{
			AnnouncementId:          out.AnnouncementId,
			AnnouncementTitle:       derefString(out.AnnouncementTitle),
			AnnouncementContext:     derefString(out.AnnouncementContext),
			AnnouncementUpdatedTime: toTimestamp(out.AnnouncementUpdatedTime),
		},
	}
	return resp, nil
}
func (ah *AnnouncementHandler) FindAnnouncementById(ctx context.Context, req *announcementpb.FindAnnouncementByIdRequest) (*announcementpb.AnnouncementResult, error) {
	const onlyId int64 = 1
	req.AnnouncementId = onlyId
	out, err := ah.Srv.FindAnnouncementById(ctx, req.AnnouncementId)
	if err != nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &announcementpb.AnnouncementResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "公告不存在",
			Data: nil,
		}, nil
	}

	resp := &announcementpb.AnnouncementResult{
		Code: 200,
		Msg:  "success",
		Data: &announcementpb.Announcement{
			AnnouncementId:          out.AnnouncementId,
			AnnouncementTitle:       derefString(out.AnnouncementTitle),
			AnnouncementContext:     derefString(out.AnnouncementContext),
			AnnouncementUpdatedTime: toTimestamp(out.AnnouncementUpdatedTime),
		},
	}
	return resp, nil
}
func NewAnnouncementHandler(srv srvadmin.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{
		Srv:       srv,
		Validator: validator.New(),
	}
}
