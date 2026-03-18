package handleradmin

import (
	user_login_recordpb "MyBlogProject/gen/api/admin/userloginrecord"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repouser "MyBlogProject/internal/repo/user"
	srvuser "MyBlogProject/internal/service/user"
	"context"
	"time"

	"github.com/go-playground/validator/v10"
)

type UserLoginRecordHandler struct {
	user_login_recordpb.UnimplementedUserLoginRecordServiceServer
	srv       srvuser.UserLoginRecordService
	validator *validator.Validate
}

func (h *UserLoginRecordHandler) FindUserLoginRecordById(ctx context.Context, req *user_login_recordpb.FindUserLoginRecordByIdRequest) (*user_login_recordpb.UserLoginRecordResult, error) {
	if req.UserLoginRecordId <= 0 {
		return &user_login_recordpb.UserLoginRecordResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "userLoginRecordId 必须大于 0",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindById(ctx, req.UserLoginRecordId)
	if err != nil {
		return &user_login_recordpb.UserLoginRecordResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &user_login_recordpb.UserLoginRecordResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "登录记录不存在",
			Data: nil,
		}, nil
	}

	resp := &user_login_recordpb.UserLoginRecordResult{
		Code: 200,
		Msg:  "success",
		Data: &user_login_recordpb.UserLoginRecord{
			UserLoginRecordId:                 out.UserLoginRecordId,
			UserLoginRecordUserId:             out.UserLoginRecordUserId,
			UserLoginRecordLoginTime:          toTimestamp(out.UserLoginRecordLoginTime),
			UserLoginRecordLoginIpAddress:     derefString(out.UserLoginRecordLoginIpAddress),
			UserLoginRecordLoginActualAddress: derefString(out.UserLoginRecordLoginActualAddress),
		},
	}
	return resp, nil
}

func (h *UserLoginRecordHandler) ListUserLoginRecord(ctx context.Context, req *user_login_recordpb.ListUserLoginRecordRequest) (*user_login_recordpb.ListUserLoginRecordResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	var loginTimePtr *time.Time
	if req.UserLoginRecordLoginTime != nil {
		t := req.UserLoginRecordLoginTime.AsTime()
		loginTimePtr = &t
	}

	repoReq := repouser.ListUserLoginRecordRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		UserLoginRecordUserId:             req.UserLoginRecordUserId,
		UserLoginRecordLoginTime:          loginTimePtr,
		UserLoginRecordLoginActualAddress: req.UserLoginRecordLoginActualAddress,
	}

	pageData, err := h.srv.ListUserLoginRecord(ctx, repoReq)
	if err != nil {
		return &user_login_recordpb.ListUserLoginRecordResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	records := make([]*user_login_recordpb.UserLoginRecord, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		records = append(records, &user_login_recordpb.UserLoginRecord{
			UserLoginRecordId:                 m.UserLoginRecordId,
			UserLoginRecordUserId:             m.UserLoginRecordUserId,
			UserLoginRecordLoginTime:          toTimestamp(m.UserLoginRecordLoginTime),
			UserLoginRecordLoginIpAddress:     derefString(m.UserLoginRecordLoginIpAddress),
			UserLoginRecordLoginActualAddress: derefString(m.UserLoginRecordLoginActualAddress),
		})
	}

	return &user_login_recordpb.ListUserLoginRecordResult{
		Code: 200,
		Msg:  "success",
		Data: &user_login_recordpb.UserLoginRecordPage{
			Data:      records,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewUserLoginRecordHandler(srv srvuser.UserLoginRecordService) *UserLoginRecordHandler {
	return &UserLoginRecordHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
