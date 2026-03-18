package handleradmin

import (
	adminpb "MyBlogProject/gen/api/admin/admin"
	dtoadmin "MyBlogProject/internal/dto/admin"
	"MyBlogProject/internal/errs"
	modeladmin "MyBlogProject/internal/model/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"MyBlogProject/pkg/email"
	"context"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AdminHandler struct {
	adminpb.UnimplementedAdminServiceServer
	srv       srvadmin.AdminService
	validator *validator.Validate
}

func (ah *AdminHandler) CreateAdmin(ctx context.Context, request *adminpb.CreateAdminRequest) (*adminpb.AdminResult, error) {
	// proto - > DTO
	dto := dtoadmin.CreateAdminDTO{
		AdminAccount:  request.AdminAccount,
		AdminName:     request.AdminName,
		AdminEmail:    request.AdminEmail,
		AdminPhone:    request.AdminPhone,
		AdminPassword: request.AdminPassword,
		AdminImg:      request.AdminImg,
	}

	// 普通校验
	if err := ah.validator.Struct(dto); err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	// 唯一性校验:账号/邮箱/手机号不允许重复
	// 账号
	if a, err := ah.srv.FindAdminByAccount(ctx, dto.AdminAccount); a != nil {
		if err != nil {
			return &adminpb.AdminResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}

		return &adminpb.AdminResult{
			Code: int32(errs.AccountExitError.Code),
			Msg:  errs.AccountExitError.Msg,
			Data: nil,
		}, nil
	}

	// 邮箱
	if a, err := ah.srv.FindAdminByEmail(ctx, dto.AdminEmail); a != nil {
		if err != nil {
			return &adminpb.AdminResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		return &adminpb.AdminResult{
			Code: int32(errs.EmialExitError.Code),
			Msg:  errs.EmialExitError.Msg,
			Data: nil,
		}, nil
	}

	// 手机号
	if a, err := ah.srv.FindAdminByPhone(ctx, dto.AdminPhone); a != nil {
		if err != nil {
			return &adminpb.AdminResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		return &adminpb.AdminResult{
			Code: int32(errs.PhoneExitError.Code),
			Msg:  errs.PhoneExitError.Msg,
			Data: nil,
		}, nil
	}

	// 处理非必填

	if dto.AdminName == "" {
		dto.AdminName = "系统管理员"
	}

	if dto.AdminImg == "" {
		dto.AdminImg = "https://c-ssl.duitang.com/uploads/blog/202204/08/20220408235730_1fb62.jpeg"
	}

	// 先写死，后续可以通过请求头+高德API处理
	adminLoginIpAddress := "127.0.0.1"
	adminLoginActualAddress := "广东省深圳市"

	now := time.Now()

	// todo: 一定要注意,go不允许&time.Now的写法!!!
	adminModel := &modeladmin.Admin{
		AdminAccount:            &dto.AdminAccount,
		AdminName:               &dto.AdminName,
		AdminEmail:              &dto.AdminEmail,
		AdminPhone:              &dto.AdminPhone,
		AdminPassword:           &dto.AdminPassword,
		AdminImg:                &dto.AdminImg,
		AdminLoginIpAddress:     &adminLoginIpAddress,
		AdminLoginActualAddress: &adminLoginActualAddress,
		AdminLoginTime:          &now,
		AdminCreatedTime:        &now,
	}

	out, err := ah.srv.CreateAdmin(ctx, adminModel)
	if err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}

	resp := &adminpb.AdminResult{
		Code: 200,
		Msg:  "success",
		Data: &adminpb.Admin{
			AdminId:                 out.AdminId,
			AdminAccount:            *out.AdminAccount,
			AdminName:               *out.AdminName,
			AdminEmail:              *out.AdminEmail,
			AdminPhone:              *out.AdminPhone,
			AdminImg:                *out.AdminImg,
			AdminLoginIpAddress:     *out.AdminLoginIpAddress,
			AdminLoginActualAddress: *out.AdminLoginActualAddress,
			AdminLoginTime:          timestamppb.New(*out.AdminLoginTime),
			AdminCreatedTime:        timestamppb.New(*out.AdminCreatedTime),
		},
	}
	return resp, nil
}

func (ah *AdminHandler) UpdateAdmin(ctx context.Context, request *adminpb.UpdateAdminRequest) (*adminpb.AdminResult, error) {
	dto := dtoadmin.AdminUpdateDTO{
		AdminId:       request.AdminId,
		AdminName:     request.AdminName,
		AdminImg:      request.AdminImg,
		AdminPassword: request.AdminPassword,
	}
	if err := ah.validator.Struct(dto); err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.ParamError.Code),
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	adminModel := &modeladmin.Admin{
		AdminId:       dto.AdminId,
		AdminName:     &dto.AdminName,
		AdminImg:      &dto.AdminImg,
		AdminPassword: &dto.AdminPassword,
	}

	out, err := ah.srv.UpdateAdmin(ctx, adminModel)
	if err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	resp := &adminpb.AdminResult{
		Code: 200,
		Msg:  "success",
		Data: &adminpb.Admin{
			AdminId:   out.AdminId,
			AdminName: *out.AdminName,
			AdminImg:  *out.AdminImg,
		},
	}
	return resp, nil
}

func (ah *AdminHandler) FindAdminById(ctx context.Context, req *adminpb.FindAdminByIdRequest) (*adminpb.AdminResult, error) {
	// 就一个用户
	req.AdminId = 1
	out, err := ah.srv.FindAdminByID(ctx, req.AdminId)
	if err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	resp := &adminpb.AdminResult{
		Code: 200,
		Msg:  "success",
		Data: &adminpb.Admin{
			AdminId:                 out.AdminId,
			AdminAccount:            *out.AdminAccount,
			AdminName:               *out.AdminName,
			AdminEmail:              *out.AdminEmail,
			AdminPhone:              *out.AdminPhone,
			AdminImg:                *out.AdminImg,
			AdminLoginIpAddress:     *out.AdminLoginIpAddress,
			AdminLoginActualAddress: *out.AdminLoginActualAddress,
			AdminLoginTime:          timestamppb.New(*out.AdminLoginTime),
			AdminCreatedTime:        timestamppb.New(*out.AdminCreatedTime),
			AdminPassword:           *out.AdminPassword,
		},
	}
	return resp, nil
}

func (ah *AdminHandler) FormalLogin(ctx context.Context, request *adminpb.AdminFormalLoginRequest) (*adminpb.AdminResult, error) {
	admin, err := ah.srv.FindAdminByAccount(ctx, request.Acorphoneoremail)
	if err != nil {
		return &adminpb.AdminResult{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
			Data: nil,
		}, nil
	}
	if admin == nil {
		admin1, err1 := ah.srv.FindAdminByPhone(ctx, request.Acorphoneoremail)
		if err1 != nil {
			return &adminpb.AdminResult{
				Code: int32(errs.SystemError.Code),
				Msg:  errs.SystemError.Msg,
				Data: nil,
			}, nil
		}
		if admin1 == nil {
			admin2, err2 := ah.srv.FindAdminByEmail(ctx, request.Acorphoneoremail)
			if err2 != nil {
				return &adminpb.AdminResult{
					Code: int32(errs.SystemError.Code),
					Msg:  errs.SystemError.Msg,
					Data: nil,
				}, nil
			}
			if admin2 == nil {
				return &adminpb.AdminResult{
					Code: int32(errs.AccountPwdError.Code),
					Msg:  errs.AccountPwdError.Msg,
					Data: nil,
				}, nil
			}
			password := *admin2.AdminPassword
			if password == request.Password {
				return &adminpb.AdminResult{
					Code: 200,
					Msg:  "success",
					Data: nil,
				}, nil
			} else {
				return &adminpb.AdminResult{
					Code: int32(errs.AccountPwdError.Code),
					Msg:  errs.AccountPwdError.Msg,
					Data: nil,
				}, nil
			}
		}
		password := *admin1.AdminPassword
		if password == request.Password {
			return &adminpb.AdminResult{
				Code: 200,
				Msg:  "success",
				Data: nil,
			}, nil
		} else {
			return &adminpb.AdminResult{
				Code: int32(errs.AccountPwdError.Code),
				Msg:  errs.AccountPwdError.Msg,
				Data: nil,
			}, nil
		}
	}
	password := *admin.AdminPassword
	if password == request.Password {
		return &adminpb.AdminResult{
			Code: 200,
			Msg:  "success",
			Data: nil,
		}, nil
	}
	return &adminpb.AdminResult{
		Code: int32(errs.AccountPwdError.Code),
		Msg:  errs.AccountPwdError.Msg,
		Data: nil,
	}, nil
}

func (ah *AdminHandler) SendSms(ctx context.Context, request *adminpb.SendSmsRequest) (*adminpb.SendSmsRes, error) {
	return &adminpb.SendSmsRes{
		Code: 501,
		Msg:  "SendSms 暂未实现",
	}, nil
}

func (ah *AdminHandler) PhoneLogin(ctx context.Context, request *adminpb.PhoneLoginRequest) (*adminpb.PhoneLoginRes, error) {
	return &adminpb.PhoneLoginRes{
		Code: 501,
		Msg:  "PhoneLogin 暂未实现",
	}, nil
}

func (ah *AdminHandler) SendEmail(ctx context.Context, request *adminpb.SnedEmailRequest) (*adminpb.SendEmailRes, error) {
	// 1. 基本参数校验
	if strings.TrimSpace(request.Email) == "" {
		return &adminpb.SendEmailRes{
			Code: int32(errs.ParamError.Code),
			Msg:  "邮箱不能为空",
		}, nil
	}
	// 2. 调用写好的业务：发验证码（管理端）

	if err := email.SendVerifyCode(ctx, request.Email, email.NewCfgAdminConfig(), "func (ah *AdminHandler) SendEmail(ctx context.Context, request *adminpb.SnedEmailRequest) (*adminpb.SendEmailRes, error) "); err != nil {
		return &adminpb.SendEmailRes{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
		}, nil
	}

	// 3.返回
	return &adminpb.SendEmailRes{
		Code: 200,
		Msg:  "success",
	}, nil
}

func (ah *AdminHandler) EmailLogin(ctx context.Context, request *adminpb.EmailLoginRequest) (*adminpb.EmailLoginRes, error) {
	// 1. 基本参数校验
	if strings.TrimSpace(request.Email) == "" || strings.TrimSpace(request.Code) == "" {
		return &adminpb.EmailLoginRes{
			Code: int32(errs.ParamError.Code),
			Msg:  "邮箱和验证码不能为空",
		}, nil
	}

	if err := email.VerifyCode(ctx, request.Email, request.Code, email.NewCfgAdminConfig(), "func (ah *AdminHandler) EmailLogin(ctx context.Context, request *adminpb.EmailLoginRequest) (*adminpb.EmailLoginRes, error)"); err != nil {
		return &adminpb.EmailLoginRes{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
		}, nil
	}

	admin, err := ah.srv.FindAdminByEmail(ctx, request.Email)
	if err != nil {
		return &adminpb.EmailLoginRes{
			Code: int32(errs.SystemError.Code),
			Msg:  errs.SystemError.Msg,
		}, nil
	}
	if admin == nil {
		return &adminpb.EmailLoginRes{
			Code: int32(errs.ParamError.Code),
			Msg:  "管理员不存在",
		}, nil
	}

	return &adminpb.EmailLoginRes{
		Code: 200,
		Msg:  "success",
	}, nil
}

func NewAdminHandler(srv srvadmin.AdminService) *AdminHandler {
	return &AdminHandler{
		srv:       srv,
		validator: validator.New(),
	}
}
