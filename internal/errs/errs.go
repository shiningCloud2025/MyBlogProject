package errs

type BsError struct {
	Code int
	Msg  string
}

func (e *BsError) Error() string {
	return e.Msg
}

// 通用错误
var (
	// 业务错误
	ParamError       = &BsError{Code: 40001, Msg: "参数错误"}
	AccountExitError = &BsError{Code: 40002, Msg: "账号已存在"}
	EmialExitError   = &BsError{Code: 40003, Msg: "邮箱已存在"}
	PhoneExitError   = &BsError{Code: 40004, Msg: "手机号已存在"}
	AccountPwdError  = &BsError{Code: 40005, Msg: "账号或密码错误"}

	// 系统错误
	SystemError = &BsError{Code: 500, Msg: "系统错误,请稍后尝试"}
)

func New(code int, msg string) *BsError {
	return &BsError{Code: code, Msg: msg}
}
