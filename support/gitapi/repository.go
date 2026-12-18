// Package gitapi 提供构建检查所需的只读仓库操作。
package gitapi

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/liangzhaoliang95/xz-go-helper/support/gitlab"
)

const (
	GitLab = "gitlab"
	GitHub = "github"
)

type Repository interface {
	// 分支不存在时返回空 SHA。
	BranchHead(branch string) (string, error)
	ContainsBase(branch, head string) (bool, error)
	// 仅当最新匹配的 tag 指向 head 时返回其名称。GitHub 返回 errors.ErrUnsupported。
	BuildTag(branch, head, prefix string) (string, error)
	File(path, ref string) ([]byte, error)
}

type Config struct {
	Type, BaseURL, Token string
}

func (c Config) Host() (string, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("无效的 Git 仓库接入点")
	}
	host := strings.ToLower(u.Hostname())
	if c.Type == GitHub && host == "api.github.com" {
		host = "github.com"
	}
	return host, nil
}

var githubPath = regexp.MustCompile("^[a-zA-Z0-9_-]+/[a-zA-Z0-9_.-]+$")

// ProjectPath 解析 git@host:group/repo.git 和 ssh://git@host:port/group/repo.git。
func (c Config) ProjectPath(remote string) (string, error) {
	host, err := c.Host()
	if err != nil {
		return "", err
	}
	var remoteHost, path string
	if strings.HasPrefix(remote, "ssh://") {
		u, err := url.Parse(remote)
		if err != nil || u.User == nil || u.User.String() != "git" || u.RawQuery != "" || u.Fragment != "" {
			return "", fmt.Errorf("无效的 Git SSH 地址")
		}
		remoteHost, path = u.Hostname(), strings.TrimPrefix(u.Path, "/")
	} else if strings.HasPrefix(remote, "git@") {
		remoteHost, path, _ = strings.Cut(remote[4:], ":")
	}
	if !strings.EqualFold(remoteHost, host) {
		return "", fmt.Errorf("请填写与所选仓库配置域名 %s 一致的 SSH 地址", host)
	}
	path = strings.TrimSuffix(path, ".git")
	if path == "" || strings.ContainsAny(path, " \t\r\n?#") {
		return "", fmt.Errorf("无效的仓库路径")
	}
	if c.Type == GitHub && (!githubPath.MatchString(path) || strings.HasSuffix(path, "/.") || strings.HasSuffix(path, "/..")) {
		return "", fmt.Errorf("GitHub SSH 地址应为 git@%s:owner/repo.git", host)
	}
	return path, nil
}

func (c Config) ValidateProject(remote string, projectID *int) error {
	_, err := c.validatedPath(remote, projectID)
	return err
}

func (c Config) validatedPath(remote string, projectID *int) (string, error) {
	path, err := c.ProjectPath(remote)
	if err != nil {
		return "", err
	}
	switch c.Type {
	case GitLab:
		if projectID == nil || *projectID < 1 {
			return "", fmt.Errorf("GitLab 项目 ID 必须为正整数")
		}
	case GitHub:
	default:
		return "", fmt.Errorf("不支持的 Git 平台 %q", c.Type)
	}
	return path, nil
}

func (c Config) Open(remote string, projectID *int) (Repository, error) {
	repo, err := c.validatedPath(remote, projectID)
	if err != nil {
		return nil, err
	}
	if c.Type == GitHub {
		client, err := newGitHub(c)
		if err != nil {
			return nil, err
		}
		client.base += "/repos/" + repo
		return client, nil
	}
	client, err := gitlab.NewClient(&gitlab.Config{BaseURL: c.BaseURL, Token: c.Token})
	if err != nil {
		return nil, err
	}
	return &gitLabRepo{client, *projectID}, nil
}
