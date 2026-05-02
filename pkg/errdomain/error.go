package errdomain

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime"
	"runtime/debug"

	"github.com/labstack/echo/v4"
)

type Error struct {
	Code        int                    `json:"code"`
	Message     string                 `json:"message"`
	Description string                 `json:"description"`
	Args        map[string]interface{} `json:"params"`
	Err         error                  `json:"err"`
	File        string                 `json:"-"`
	Line        int                    `json:"-"`
	Func        string                 `json:"-"`
	Stack       string                 `json:"-"`
}

func NewError(code int, message string, description string, err error, args map[string]interface{}) Error {
	pc, file, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc)
	return Error{
		Code:        code,
		Message:     message,
		Description: description,
		Err:         err,
		Args:        args,
		File:        file,
		Line:        line,
		Func:        fn.Name(),
		Stack:       string(debug.Stack()),
	}
}

func (e Error) Error() string {
	cause := "nil"
	if e.Err != nil {
		cause = e.Err.Error()
	}
	return fmt.Sprintf("Code:%d: Message:%s Description:%s Cause:%s", e.Code, e.Message, e.Description, cause)
}

type ErrorResponse struct {
	Code        int            `json:"code"`
	Message     string         `json:"message"`
	Description string         `json:"description,omitempty"`
	Params      map[string]any `json:"params,omitempty"`
}

func ErrorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		var (
			code        = http.StatusInternalServerError
			message     = "internal server error"
			description = ""
			params      map[string]interface{}
		)

		switch e := err.(type) {
		case Error:
			code = e.Code
			message = e.Message
			description = e.Description
			params = e.Args

			logger.Error("business error",
				slog.Int("code", e.Code),
				slog.String("message", e.Message),
				slog.String("description", e.Description),
				slog.Any("params", e.Args),
				slog.String("file", e.File),
				slog.Int("line", e.Line),
				slog.String("func", e.Func),
				slog.String("stack", e.Stack),
				slog.String("err", fmt.Sprint(e.Err)),
			)
		case *echo.HTTPError:
			code = e.Code
			message = fmt.Sprint(e.Message)

			logger.Error("http error",
				slog.Int("code", e.Code),
				slog.String("message", message),
				slog.String("err", fmt.Sprint(e.Internal)),
			)
		default:
			logger.Error("unexpected error",
				slog.Int("code", code),
				slog.String("message", message),
				slog.String("err", err.Error()),
			)
		}

		if c.Response().Committed {
			return
		}

		_ = c.JSON(code, ErrorResponse{
			Code:        code,
			Message:     message,
			Description: description,
			Params:      params,
		})
	}
}
