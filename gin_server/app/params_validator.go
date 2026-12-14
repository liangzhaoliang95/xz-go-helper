package app

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/goccy/go-json"
)

type ValidError struct {
	Message string
}

type ValidErrors []*ValidError

func (v *ValidError) Error() string {
	return v.Message
}

func (v ValidErrors) Error() string {
	return strings.Join(v.Errors(), ",")
}

func (v ValidErrors) Errors() []string {
	var errs []string
	for _, err := range v {
		errs = append(errs, err.Error())
	}

	return errs
}

func setDefault(v any) error {
	typeOf := reflect.TypeOf(v).Elem()
	valueOf := reflect.ValueOf(v).Elem()
	return subSetDefault(typeOf, valueOf)
}

func subSetDefault(typeOf reflect.Type, valueOf reflect.Value) error {
	for i := 0; i < typeOf.NumField(); i++ {
		tField := typeOf.Field(i)
		vField := valueOf.Field(i)
		switch tField.Type.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			defaultVal, ok := tField.Tag.Lookup("default")
			if !ok {
				continue
			}
			defaultValInt, err := strconv.ParseInt(defaultVal, 10, 64)
			if err != nil {
				return err
			}
			vField.SetInt(defaultValInt)
		case reflect.String:
			defaultVal, ok := tField.Tag.Lookup("default")
			if !ok {
				continue
			}
			vField.SetString(defaultVal)
		case reflect.Struct:
			err := subSetDefault(tField.Type, vField)
			if err != nil {
				return err
			}
		default:
			break
		}
	}
	return nil
}

// 自定义错误消息
func customValidationErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is a required field"
	default:
		return "Validation failed on " + fe.Field() + " due to " + fe.Tag()
	}
}

func BindAndValid(c *gin.Context, v any) (bool, ValidErrors) {
	var errs ValidErrors
	if err := c.ShouldBind(v); err != nil {
		customValidationFlag, _ := c.Get("CustomValidator")
		if customValidationFlag != nil {
			// 如果发生绑定错误，首先断言它是否为类型错误
			if validationErrors, ok := err.(validator.ValidationErrors); ok {
				// 这里处理验证错误
				out := make(map[string]string)
				for _, e := range validationErrors {
					out[e.Field()] = customValidationErrorMessage(e)
				}
				jsonData, _ := json.Marshal(out)
				errs = append(errs, &ValidError{
					Message: string(jsonData),
				})
			} else {
				errs = append(errs, &ValidError{
					Message: err.Error(),
				})
			}

		} else {
			errs = append(errs, &ValidError{
				Message: err.Error(),
			})
		}
		return false, errs
	}
	return true, nil
}

func MustBindAndValid(c *gin.Context, v any) {
	err := setDefault(v)
	if err != nil {
		panic(NewHttpError(ErrInner, fmt.Sprintf("%s", err)))
	}
	valid, errs := BindAndValid(c, v)
	if !valid {
		panic(NewHttpError(ErrBadParam, fmt.Sprintf("%s", errs)))
	}
}

// MustBindXmlAndValid 绑定xml并验证
func MustBindXmlAndValid(c *gin.Context, v any) {
	err := c.ShouldBindXML(v)
	if err != nil {
		panic(NewHttpError(ErrBadParam, err.Error()))
	}
	// 解析xml会存在\n问题，需要去掉
	jsonData, _ := json.Marshal(v)
	str := strings.Replace(string(jsonData), "\\n", "", -1)
	str = strings.Replace(str, " ", "", -1)
	err = json_util.JsonUnmarshal([]byte(str), v)
	if err != nil {
		panic(NewHttpError(ErrBadParam, err.Error()))
	}

}

func MustBindQueryAndValid(c *gin.Context, v any) {
	valid, errs := BindQueryAndValid(c, v)
	if !valid {
		panic(NewHttpError(ErrBadParam, fmt.Sprintf("%s", errs)))
	}
}

func BindQueryAndValid(c *gin.Context, v any) (bool, ValidErrors) {
	var errs ValidErrors
	err := c.ShouldBindQuery(v)
	if err != nil {
		errs = append(errs, &ValidError{
			Message: err.Error(),
		})

		return false, errs
	}

	return true, nil
}

type OrgInfo struct {
	ShortName string // 总校简称
	POrgId    int64  // 总校id
	OrgId     int64  // 校区id
}
