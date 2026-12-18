package http_util

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	url2 "net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
)

const remoteFileMetadataRequestTimeout = 10 * time.Second

// GetRemoteFileSize validates the URL with a HEAD request and returns its Content-Length.
func GetRemoteFileSize(ctx context.Context, fileURL string) (int64, error) {
	parsedURL, err := url2.ParseRequestURI(fileURL)
	if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return 0, errors.New("invalid remote file URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, parsedURL.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("create remote file metadata request: %w", err)
	}
	resp, err := (&http.Client{Timeout: remoteFileMetadataRequestTimeout}).Do(req)
	if err != nil {
		return 0, fmt.Errorf("request remote file metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return 0, fmt.Errorf("remote file metadata returned status %d", resp.StatusCode)
	}
	fileSize, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil || fileSize <= 0 {
		return 0, errors.New("remote file response has no valid Content-Length")
	}
	return fileSize, nil
}

func Post(url string, ops ...Option) ([]byte, error) {
	r := NewRequestParam(ops)
	r.Method = POST
	return getResponseBody(url, r)
}
func Get(url string, ops ...Option) ([]byte, error) {
	r := NewRequestParam(ops)
	r.Method = GET
	return getResponseBody(url, r)
}
func Request(url string, ops ...Option) ([]byte, error) {
	r := NewRequestParam(ops)
	return getResponseBody(url, r)
}

func Down2File(url string, localFile string, ops ...Option) error {
	r := NewRequestParam(ops)
	return down2File(url, localFile, r)
}
func Down2Memory(url string, ops ...Option) ([]byte, string, error) {
	r := NewRequestParam(ops)
	return down2Memory(url, r)
}

func getResponseBody(url string, r *RequestParam) ([]byte, error) {
	var logPrefix = "Request " + r.Method + " " + url
	logger.Debug("%s begin..., and req body: %s", logPrefix, r.GetBodyStr())
	beginTime := time.Now()
	defer func() {
		logger.Debug("%s end and duration: %s", logPrefix, time.Since(beginTime))
	}()

	// 获取内容
	ctx, cancel := context.WithTimeout(context.Background(), r.Timeout)
	defer cancel()
	resp, err := fetchResponse(ctx, url, r)
	if err != nil {
		logger.Debug("%s fetchResponse failed as: %s", logPrefix, err)
		return nil, err
	}
	defer resp.Body.Close()

	// 读取内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Debug("%s read body failed as: %s", logPrefix, err)
		return nil, err
	}
	logger.Debug("%s resp body is: %s", logPrefix, body)

	// 验证http状态码
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("StatusCode: %d", resp.StatusCode)
		logger.Debug("%s failed as %s", logPrefix, err)
		return nil, err
	}
	return body, nil
}

func down2File(url string, localFile string, r *RequestParam) error {
	var logPrefix = "Down2File " + r.Method + " " + url + " to " + localFile
	logger.Debug("%s begin...", logPrefix)
	beginTime := time.Now()
	defer func() {
		logger.Debug("%s end and duration: %s", logPrefix, time.Since(beginTime))
	}()

	// 获取内容
	res, err := downResponse(url, r)
	if err != nil {
		logger.Debug("%s fetchResponse failed as: %s", logPrefix, err)
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		err = fmt.Errorf("StatusCode: %d", res.StatusCode)
		logger.Debug("%s failed as %s", logPrefix, err)
		return err
	}
	if mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type")); mediaType == ContentTypeJSON {
		return errors.New("response content type is application/json")
	}

	// 创建本地文件
	out, err := os.Create(localFile)
	if err != nil {
		logger.Debug("%s create localFile failed as: %s", logPrefix, err)
		return err
	}
	defer out.Close()

	// copy到本地文件
	_, err = io.Copy(out, res.Body)
	if err != nil {
		logger.Debug("%s copy to localFile failed as: %s", logPrefix, err)
		return err
	}
	return nil
}
func down2Memory(url string, r *RequestParam) ([]byte, string, error) {
	var logPrefix = "Down2Memory " + r.Method + " " + url
	logger.Debug("%s begin...", logPrefix)
	beginTime := time.Now()
	defer func() {
		logger.Debug("%s end and duration: %s", logPrefix, time.Since(beginTime))
	}()

	// 获取内容
	res, err := downResponse(url, r)
	if err != nil {
		logger.Debug("%s fetchResponse failed as: %s", logPrefix, err)
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		err = fmt.Errorf("StatusCode: %d", res.StatusCode)
		content, _ := io.ReadAll(res.Body)
		logger.Debug("%s failed, err: %v\ncontent: %s", logPrefix, err, content)
		return content, "", err
	}
	if mediaType, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type")); mediaType == ContentTypeJSON {
		return nil, "", errors.New("response content type is application/json")
	}

	// 文件后缀名
	suffix := suffixByResponse(res)

	// 读取文件内容body
	var content []byte
	content, err = io.ReadAll(res.Body)
	if err != nil {
		logger.Debug("%s read body failed as: %s", logPrefix, err)
		return nil, "", err
	}

	return content, suffix, nil
}

func fetchResponse(ctx context.Context, url string, r *RequestParam) (*http.Response, error) {
	url = addQuery(url, r.Query)
	req, err := http.NewRequestWithContext(ctx, r.Method, url, r.GetBodyReader())
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", r.ContentType)
	// 设置其他header参数
	for k, v := range r.header {
		req.Header.Set(k, v)
	}
	return http.DefaultClient.Do(req)
}

func downResponse(url string, r *RequestParam) (*http.Response, error) {
	url = addQuery(url, r.Query)
	req, err := http.NewRequest(r.Method, url, r.GetBodyReader())
	if err != nil {
		return nil, err
	}
	for k, v := range r.header {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: r.Timeout}
	return client.Do(req)
}

// 根据Response获取文件后缀名
// 参考 https://developer.mozilla.org/zh-CN/docs/Web/HTTP/Basics_of_HTTP/MIME_types/Common_types
func suffixByResponse(res *http.Response) string {
	suffix := ""
	// 先根据content-type
	contentType := res.Header.Get("content-type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil {
		contentType = mediaType
	}
	logger.Debug("ContentType is %s while download file", contentType)
	if len(contentType) == 0 {
		logger.Warn("content-type is empty while download file")
	} else {
		switch contentType {
		case "application/vnd.ms-powerpoint":
			suffix = ".ppt"
		case "application/vnd.openxmlformats-officedocument.presentationml.presentation":
			suffix = ".pptx"
		case "application/pdf":
			suffix = ".pdf"
		case "application/msword":
			suffix = ".doc"
		case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
			suffix = ".docx"
		case "application/vnd.ms-excel":
			suffix = ".xls"
		case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
			suffix = ".xlsx"
		case "video/mp4", "video/mpeg":
			suffix = ".mp4"
		case "audio/mpeg":
			suffix = ".mp3"
		case "image/jpeg":
			suffix = ".jpg"
		case "image/png":
			suffix = ".png"
		case "image/x-icon":
			suffix = ".ico"
		case "application/json":
			suffix = ".json"
		default:
			logger.Warn("unknown content-type %s while download file", contentType)
		}
	}

	if len(suffix) > 0 {
		logger.Debug("get file suffix(%s) by content-type(%s)", suffix, contentType)
		return suffix
	}
	// 如果content-type不能确定，再根据Content-Disposition中filename属性
	// Content-Disposition: form-data; name="fieldName"; filename="filename.jpg"
	// content-disposition:attachment; filename=001_1609919687001_lc_2.pdf
	contentDisposition := res.Header.Get("content-disposition")
	logger.Debug("content-disposition is %s while download file", contentDisposition)
	if len(contentDisposition) > 0 {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			logger.Debug("parse content-disposition and params is %s", params)
			if filename := params["filename"]; len(filename) > 0 {
				suffix = path.Ext(filename)
			} else {
				if filename := params["filename*"]; len(filename) > 0 {
					suffix = path.Ext(filename)
				}
			}
		} else {
			logger.Debug("parse content-disposition fail as err is %s", err)
		}
	}

	return suffix
}

func addQuery(url string, query map[string]string) string {
	if query == nil {
		return url
	}

	p, q, _ := util.CutString(url, "?")

	rawQuery, err := url2.ParseQuery(q)
	if err != nil {
		return url
	}

	for k, v := range query {
		rawQuery.Add(k, v)
	}

	return p + "?" + rawQuery.Encode()
}

// RemoteIP 尽最大努力实现获取客户端 IP 的算法。
// 解析 X-Real-IP 和 X-Forwarded-For 以便于反向代理（nginx 或 haproxy）可以正常工作。
func RemoteIP(r *http.Request) string {
	xForwardedFor := r.Header.Get(XForwardedFor)

	if ip := strings.TrimSpace(strings.Split(xForwardedFor, ",")[0]); ip != "" {
		return ip
	}

	if ip := strings.TrimSpace(r.Header.Get(XRealIP)); ip != "" {
		return ip
	}

	if ip, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil {
		return ip
	}

	return ""
}
