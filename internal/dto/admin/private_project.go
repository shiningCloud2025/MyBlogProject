package dtoadmin

type CreatePrivateProjectDTO struct {
	PrivateProjectName       string `validate:"required,min=3,max=35"` // 名称
	PrivateProjectImg        string `validate:"required,url,max=2048"` // 封面
	PrivateProjectIntroduce  string `validate:"omitempty,max=512"`     // 介绍
	PrivateProjectLink       string `validate:"required,url,max=2048"` // 访问链接
	PrivateProjectGithub     string `validate:"required,url,max=2048"` // GitHub
	PrivateProjectIsShow     int8   `validate:"required,oneof=0 1"`    // 0-不展示 1-展示
	PrivateProjectIsFinished int8   `validate:"required,oneof=0 1"`    // 0-未完成 1-已完成
}

type UpdatePrivateProjectDTO struct {
	PrivateProjectId         int64  `validate:"required,gt=0"`
	PrivateProjectName       string `validate:"required,min=3,max=35"` // 名称
	PrivateProjectImg        string `validate:"required,url,max=2048"` // 封面
	PrivateProjectIntroduce  string `validate:"omitempty,max=512"`     // 介绍
	PrivateProjectLink       string `validate:"required,url,max=2048"` // 访问链接
	PrivateProjectGithub     string `validate:"required,url,max=2048"` // GitHub
	PrivateProjectIsShow     int8   `validate:"required,oneof=0 1"`    // 0-不展示 1-展示
	PrivateProjectIsFinished int8   `validate:"required,oneof=0 1"`    // 0-未完成 1-已完成
}
