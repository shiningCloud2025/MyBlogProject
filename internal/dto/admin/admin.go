package dtoadmin

type CreateAdminDTO struct {
	AdminAccount  string `validate:"required,min=5,max=11"`
	AdminName     string `validate:"omitempty,max=35"`
	AdminEmail    string `validate:"required,email"`
	AdminPhone    string `validate:"required,len=11,numeric"`
	AdminPassword string `validate:"required,min=6,max=20"`
	AdminImg      string `validate:"omitempty,url,max=2048"`
}

type AdminUpdateDTO struct {
	AdminId       int64  `validate:"required,gt=0"`
	AdminName     string `validate:"required,max=35"`
	AdminPassword string `validate:"required,min=6,max=20"`
	AdminImg      string `validate:"required"`
}
