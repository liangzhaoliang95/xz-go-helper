package json_util

import (
	"bytes"
	"encoding/json"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"os"
	"regexp"
	"strings"
	"unicode"

	"github.com/pkg/errors"
)

func JsonMarshal(v any) string {
	return Prettify(v)
}

func JsonMarshalWithDefaultValue(v any, defaultValue string) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte(defaultValue)
	}
	return b
}

func JsonUnmarshal(data any, v any) error {
	dataByte, err := GetJsonByte(data)
	if err != nil {
		logger.Error("get json byte err:%s", err.Error())
		return err
	}
	err = json.Unmarshal(dataByte, v)
	if err != nil {
		logger.Error("json unmarshal err:%s", err.Error())
	}
	return nil
}

func Prettify(i any) string {
	resp, _ := json.Marshal(i)
	return string(resp)
}

func PrettifyFormat(i any) string {
	resp, _ := json.MarshalIndent(i, "", " ")
	return string(resp)
}

// 去除特殊html转义
func JsonMarshalRemoveSpecialHtmlEscape(t any) ([]byte, error) {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(t)
	return buffer.Bytes(), err
}

// 在转换的内容中增加指定的前缀
func JsonMarshalWithPrefix(prefix string, t any) ([]byte, error) {
	buffer := &bytes.Buffer{}
	buffer.WriteString(prefix)
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(t)
	result := buffer.Bytes() // 因为Encoder会在最后增加\n分隔符
	length := len(result)
	return result[0 : length-1], err
}

/*************************************** 下划线json ***************************************/
type JsonSnakeCase struct {
	Value any
}

func (c JsonSnakeCase) MarshalJSON() ([]byte, error) {
	// Regexp definitions
	var keyMatchRegex = regexp.MustCompile(`\"(\w+)\":`)
	var wordBarrierRegex = regexp.MustCompile(`(\w)([A-Z])`)
	marshalled, err := json.Marshal(c.Value)
	converted := keyMatchRegex.ReplaceAllFunc(
		marshalled,
		func(match []byte) []byte {
			return bytes.ToLower(wordBarrierRegex.ReplaceAll(
				match,
				[]byte(`${1}_${2}`),
			))
		},
	)
	return converted, err
}

/*************************************** 驼峰json ***************************************/
type JsonCamelCase struct {
	Value any
}

func UmmarshalJSON(byteStr []byte, v any) error {
	var keyMatchRegex = regexp.MustCompile(`\"(\w+)\":`)

	converted := keyMatchRegex.ReplaceAllFunc(
		byteStr,
		func(match []byte) []byte {
			matchStr := string(match)
			key := matchStr[1 : len(matchStr)-2]
			resKey := Ucfirst(Case2Camel(key))
			return []byte(`"` + resKey + `":`)
		},
	)

	logger.Info("convert to %s", string(converted))
	return json.Unmarshal(converted, v)
}

func MarshalJSON(c *JsonCamelCase) (*[]byte, error) {
	var keyMatchRegex = regexp.MustCompile(`\"(\w+)\":`)
	marshalled, err := json.Marshal(c.Value)
	converted := keyMatchRegex.ReplaceAllFunc(
		marshalled,
		func(match []byte) []byte {
			matchStr := string(match)
			key := matchStr[1 : len(matchStr)-2]
			resKey := Lcfirst(Case2Camel(key))
			return []byte(`"` + resKey + `":`)
		},
	)
	return &converted, err
}

// 下划线写法转为驼峰写法
func Case2Camel(name string) string {
	name = strings.Replace(name, "_", " ", -1)
	name = strings.Title(name)
	return strings.Replace(name, " ", "", -1)
}

// 首字母大写
func Ucfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

// 首字母小写
func Lcfirst(str string) string {
	for i, v := range str {
		return string(unicode.ToLower(v)) + str[i+1:]
	}
	return ""
}

// RemoveBOM 移除 UTF-8 BOM(字节顺序标记)
// 如果不移除会导致json.Unmarshal报错:invalid character 'ï' looking for beginning of value
func RemoveBOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

// ReadJsonFile2Struct 读取json文件到结构体
// fileName 文件名
// t 结构体
func ReadJsonFile2Struct[T any](fileName string, t *T) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return errors.Wrapf(err, "read file:%s fail", fileName)
	}
	data = RemoveBOM(data)
	err = json.Unmarshal(data, t)
	if err != nil {
		return errors.Wrapf(err, "file:%s,json unmarshal fail", fileName)
	}
	return nil
}

func InterfaceToStruct(s any, t any) error {
	str := JsonMarshalWithDefaultValue(s, `{}`)
	return JsonUnmarshal(str, t)
}

type JsonByte interface {
	MarshalJSON() ([]byte, error)
}

func GetJsonByte(val any) ([]byte, error) {
	var jsonBytes []byte
	switch v := val.(type) {
	case []byte:
		jsonBytes = v
	case json.RawMessage:
		jsonBytes = v
	case string:
		jsonBytes = []byte(v)
	case JsonByte:
		var err error
		jsonBytes, err = v.MarshalJSON()
		if err != nil {
			return nil, err
		}
	default:
		errMsg := "GetJsonByte value unexpected type %T"
		return nil, errors.Errorf(errMsg, v)
	}
	return jsonBytes, nil
}

// ToRawMessage 将任意结构体转换为json.RawMessage
// 如果v为nil或转换失败,返回nil
func ToRawMessage(v any) json.RawMessage {
	if v == nil {
		return nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return data
}
