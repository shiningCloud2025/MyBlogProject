package handleruser

import (
	userprivatepb "MyBlogProject/gen/api/user/privateproject"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"context"

	"github.com/go-playground/validator/v10"
)

type PrivateProjectHandler struct {
	userprivatepb.UnimplementedPrivateProjectServiceServer
	srv       srvadmin.PrivateProjectService
	validator *validator.Validate
}

func (h *PrivateProjectHandler) FindPrivateProjectById(ctx context.Context, req *userprivatepb.FindPrivateProjectByIdRequest) (*userprivatepb.PrivateProjectResult, error) {
	if req.PrivateProjectId <= 0 {
		return &userprivatepb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "privateProjectId 必须大于 0",
			Data: nil,
		}, nil
	}

	out, err := h.srv.FindPrivateProjectById(ctx, req.PrivateProjectId)
	if err != nil {
		return &userprivatepb.PrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if out == nil {
		return &userprivatepb.PrivateProjectResult{
			Code: int32(errs.ParamError.Code),
			Msg:  "私有项目不存在",
			Data: nil,
		}, nil
	}

	return &userprivatepb.PrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &userprivatepb.PrivateProject{
			PrivateProjectId:          out.PrivateProjectId,
			PrivateProjectName:        derefString(out.PrivateProjectName),
			PrivateProjectImg:         derefString(out.PrivateProjectImg),
			PrivateProjectIntroduce:   derefString(out.PrivateProjectIntroduce),
			PrivateProjectLink:        derefString(out.PrivateProjectLink),
			PrivateProjectGithub:      derefString(out.PrivateProjectGithub),
			PrivateProjectIsFinished:  int32(*out.PrivateProjectIsFinished),
			PrivateProjectCreatedTime: toTimestamp(out.PrivateProjectCreatedTime),
		},
	}, nil
}
func (h *PrivateProjectHandler) ListPrivateProject(ctx context.Context, req *userprivatepb.ListPrivateProjectRequest) (*userprivatepb.ListPrivateProjectResult, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	// 固定只查展示中的项目
	isShow := int8(1)
	var isFinished int8
	if req.PrivateProjectIsFinished == -1 {
		// 不过滤完成状态
		isFinished = -1
	} else {
		isFinished = int8(req.PrivateProjectIsFinished)
	}

	repoReq := &repoadmin.ListPrivateProjectRequest{
		CommonPageRequest: modeladmin.CommonPageRequest{
			Page:     int(page),
			PageSize: int(pageSize),
		},
		PrivateProjectName:       req.PrivateProjectName,
		PrivateProjectIsFinished: isFinished,
		PrivateProjectIsShow:     isShow,
	}

	pageData, err := h.srv.ListPrivateProject(ctx, repoReq)
	if err != nil {
		return &userprivatepb.ListPrivateProjectResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	list := make([]*userprivatepb.PrivateProject, 0, len(pageData.Data))
	for _, m := range pageData.Data {
		list = append(list, &userprivatepb.PrivateProject{
			PrivateProjectId:          m.PrivateProjectId,
			PrivateProjectName:        derefString(m.PrivateProjectName),
			PrivateProjectImg:         derefString(m.PrivateProjectImg),
			PrivateProjectIntroduce:   derefString(m.PrivateProjectIntroduce),
			PrivateProjectLink:        derefString(m.PrivateProjectLink),
			PrivateProjectGithub:      derefString(m.PrivateProjectGithub),
			PrivateProjectIsFinished:  int32(*m.PrivateProjectIsFinished),
			PrivateProjectCreatedTime: toTimestamp(m.PrivateProjectCreatedTime),
		})
	}

	return &userprivatepb.ListPrivateProjectResult{
		Code: 200,
		Msg:  "success",
		Data: &userprivatepb.PrivateProjectPage{
			Data:      list,
			Total:     pageData.Total,
			PageSize:  int32(pageData.PageSize),
			TotalPage: pageData.TotalPage,
			Page:      int32(pageData.Page),
		},
	}, nil
}

func NewPrivateProjectHandler(srv srvadmin.PrivateProjectService) *PrivateProjectHandler {
	return &PrivateProjectHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
