/**
 * @author  zhaoliang.liang
 * @date  2025/04/23
 */

package workwechat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"time"
)

// Client 企业微信客户端
type Client struct {
	corpID     string // 企业ID
	agentID    string // 应用AgentId
	secret     string // 应用Secret
	httpClient *http.Client
}

// NewClient 创建企业微信客户端
func NewClient(corpID, agentID, secret string) *Client {
	return &Client{
		corpID:  corpID,
		agentID: agentID,
		secret:  secret,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetAccessTokenResponse 获取access_token响应
type GetAccessTokenResponse struct {
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type commonResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// GetAccessToken 获取企业微信access_token
// 文档: https://developer.work.weixin.qq.com/document/path/91039
func (c *Client) GetAccessToken() (string, error) {
	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		url.QueryEscape(c.corpID),
		url.QueryEscape(c.secret),
	)

	var result GetAccessTokenResponse
	if err := c.doGet(apiURL, &result); err != nil {
		return "", err
	}
	if result.AccessToken == "" {
		return "", errors.New("企业微信未返回 access_token")
	}
	return result.AccessToken, nil
}

func (c *Client) doGet(apiURL string, target any) error {
	resp, err := c.httpClient.Get(apiURL)
	return decodeResponse(resp, err, target)
}

func (c *Client) doPost(apiURL string, reqBody any, target any) error {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Post(apiURL, "application/json", bytes.NewReader(body))
	return decodeResponse(resp, err, target)
}

func decodeResponse(resp *http.Response, err error, target any) error {
	if err != nil {
		// 请求地址包含凭证，避免将 URL 带入错误日志。
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			return requestErr.Err
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("企业微信 HTTP 状态码 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var common commonResponse
	if err := json.Unmarshal(body, &common); err != nil {
		return err
	}
	if common.ErrCode != 0 {
		return fmt.Errorf("企业微信 API 错误 %d: %s", common.ErrCode, common.ErrMsg)
	}
	return json.Unmarshal(body, target)
}

// GetUserInfoResponse 获取用户身份响应
type GetUserInfoResponse struct {
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
	UserID     string `json:"userid"`      // 成员UserID
	UserTicket string `json:"user_ticket"` // 用户票据
	OpenID     string `json:"openid"`      // 非企业成员的OpenID
	DeviceID   string `json:"device_id"`   // 设备ID
}

// GetUserInfo 获取访问用户身份
// 文档: https://developer.work.weixin.qq.com/document/path/98268
func (c *Client) GetUserInfo(accessToken, code string) (*GetUserInfoResponse, error) {
	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo?access_token=%s&code=%s",
		url.QueryEscape(accessToken),
		url.QueryEscape(code),
	)

	var result GetUserInfoResponse
	if err := c.doGet(apiURL, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetUserDetailResponse 获取用户详细信息响应
type UserDetail struct {
	UserID     string   `json:"userid"`
	Name       string   `json:"name"`
	Mobile     string   `json:"mobile"`
	Email      string   `json:"email"`
	Avatar     string   `json:"avatar"`
	Status     int      `json:"status"`
	IsLeader   int      `json:"isleader"`
	Direct     []string `json:"direct"`     // 直属上级UserID列表
	Department []int    `json:"department"` // 部门列表
	Position   string   `json:"position"`   // 职位信息
}

// GetUserDetailResponse 获取用户详细信息响应
type GetUserDetailResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	UserDetail
}

// GetUserDetail 获取用户详细信息
// 文档: https://developer.work.weixin.qq.com/document/path/10074
func (c *Client) GetUserDetail(accessToken, userID string) (*GetUserDetailResponse, error) {
	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/user/get?access_token=%s&userid=%s",
		url.QueryEscape(accessToken),
		url.QueryEscape(userID),
	)

	var result GetUserDetailResponse
	if err := c.doGet(apiURL, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// AuthGetUserDetailResponse 获取访问用户敏感信息响应
// 文档: https://developer.work.weixin.qq.com/document/path/95833
type AuthGetUserDetailResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	UserID  string `json:"userid"`   // 成员UserID
	Gender  string `json:"gender"`   // 性别。0表示未定义，1表示男性，2表示女性
	Avatar  string `json:"avatar"`   // 头像url
	QRCode  string `json:"qr_code"`  // 员工个人二维码
	Mobile  string `json:"mobile"`   // 手机号
	Email   string `json:"email"`    // 邮箱
	BizMail string `json:"biz_mail"` // 企业邮箱
	Address string `json:"address"`  // 地址
}

// AuthGetUserDetail 获取访问用户敏感信息
// 文档: https://developer.work.weixin.qq.com/document/path/95833
func (c *Client) AuthGetUserDetail(
	accessToken, userTicket string,
) (*AuthGetUserDetailResponse, error) {
	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/auth/getuserdetail?access_token=%s",
		url.QueryEscape(accessToken),
	)

	reqBody := map[string]string{
		"user_ticket": userTicket,
	}

	var result AuthGetUserDetailResponse
	if err := c.doPost(apiURL, reqBody, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Department 企业微信部门信息
type Department struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	ParentID         int      `json:"parentid"`
	Order            int      `json:"order"`
	NameEN           string   `json:"name_en"`
	DepartmentLeader []string `json:"department_leader"`
}

// GetDepartmentListResponse 获取部门列表响应
type GetDepartmentListResponse struct {
	ErrCode    int          `json:"errcode"`
	ErrMsg     string       `json:"errmsg"`
	Department []Department `json:"department"`
}

// GetDepartmentList 获取部门列表
// 文档: https://developer.work.weixin.qq.com/document/path/90208
func (c *Client) GetDepartmentList(
	accessToken string,
	departmentID int,
) (*GetDepartmentListResponse, error) {
	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/department/list?access_token=%s&id=%d",
		url.QueryEscape(accessToken),
		departmentID,
	)

	var result GetDepartmentListResponse
	if err := c.doGet(apiURL, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DepartmentUser 企业微信部门成员
type DepartmentUser struct {
	UserID     string `json:"userid"`
	Name       string `json:"name"`
	Department []int  `json:"department"`
	Position   string `json:"position"`
	Mobile     string `json:"mobile"`
	Gender     string `json:"gender"`
	Email      string `json:"email"`
	Avatar     string `json:"avatar"`
	Status     int    `json:"status"`
	IsLeader   int    `json:"isleader"`
}

// GetDepartmentUserListResponse 获取部门成员列表响应
type GetDepartmentUserListResponse struct {
	ErrCode  int              `json:"errcode"`
	ErrMsg   string           `json:"errmsg"`
	UserList []DepartmentUser `json:"userlist"`
}

// GetDepartmentUserList 获取部门成员列表
// 文档: https://developer.work.weixin.qq.com/document/path/90200
func (c *Client) GetDepartmentUserList(
	accessToken string,
	departmentID int,
	fetchChild bool,
) (*GetDepartmentUserListResponse, error) {
	fetchChildValue := 0
	if fetchChild {
		fetchChildValue = 1
	}

	apiURL := fmt.Sprintf(
		"https://qyapi.weixin.qq.com/cgi-bin/user/list?access_token=%s&department_id=%d&fetch_child=%d",
		url.QueryEscape(accessToken),
		departmentID,
		fetchChildValue,
	)

	var result GetDepartmentUserListResponse
	if err := c.doGet(apiURL, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
