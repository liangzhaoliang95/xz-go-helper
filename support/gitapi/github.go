package gitapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type gitHubRepo struct {
	base, token string
	client      *http.Client
}

func newGitHub(c Config) (*gitHubRepo, error) {
	host, err := c.Host()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(c.Token) == "" {
		return nil, fmt.Errorf("GitHub Token 不能为空")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if host == "github.com" {
		base = "https://api.github.com"
	} else if !strings.HasSuffix(base, "/api/v3") {
		base += "/api/v3"
	}
	return &gitHubRepo{base, c.Token, &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

var errNotFound = errors.New("GitHub 资源不存在或无访问权限 (404)")

func (g *gitHubRepo) get(endpoint string, result any) (bool, error) {
	req, err := http.NewRequest(http.MethodGet, g.base+endpoint, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	if _, ok := result.(*[]byte); ok {
		req.Header.Set("Accept", "application/vnd.github.raw+json")
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return false, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("GitHub API 请求失败 (%s)", resp.Status)
	}
	if raw, ok := result.(*[]byte); ok {
		const maxFileSize = 1 << 20
		*raw, err = io.ReadAll(io.LimitReader(resp.Body, maxFileSize+1))
		if len(*raw) > maxFileSize {
			return false, errors.New("GitHub 文件超过 1 MiB 限制")
		}
	} else {
		err = json.NewDecoder(resp.Body).Decode(result)
	}
	return strings.Contains(resp.Header.Get("Link"), `rel="next"`), err
}

func TestGitHubConnection(c Config) error {
	g, err := newGitHub(c)
	if err != nil {
		return err
	}
	var user struct{ Login string }
	if _, err = g.get("/user", &user); err != nil {
		return err
	}
	if user.Login == "" {
		return fmt.Errorf("GitHub 未返回用户信息")
	}
	return nil
}

func (g *gitHubRepo) defaultBranch() (string, error) {
	var repo struct {
		DefaultBranch string `json:"default_branch"`
	}
	if _, err := g.get("", &repo); err != nil {
		return "", err
	}
	if repo.DefaultBranch == "" {
		return "", fmt.Errorf("无法获取 GitHub 默认分支")
	}
	return repo.DefaultBranch, nil
}

func (g *gitHubRepo) BranchHead(branch string) (string, error) {
	var b struct{ Commit struct{ SHA string } }
	_, err := g.get("/branches/"+url.PathEscape(branch), &b)
	if errors.Is(err, errNotFound) {
		// 仅读取仓库信息不能确认 Contents 权限，用相同权限的分支列表区分无权访问和分支缺失。
		var branches []struct{}
		_, err = g.get("/branches?per_page=1", &branches)
		return "", err
	}
	if err != nil {
		return "", err
	}
	if b.Commit.SHA == "" {
		return "", fmt.Errorf("GitHub 分支 %s 缺少提交信息", branch)
	}
	return b.Commit.SHA, nil
}

func (g *gitHubRepo) ContainsBase(branch, head string) (bool, error) {
	base, err := g.defaultBranch()
	if err != nil {
		return false, err
	}
	if branch == base {
		return true, nil
	}
	var cmp struct{ Status string }
	if _, err = g.get("/compare/"+url.PathEscape(base)+"..."+url.PathEscape(head)+"?per_page=1", &cmp); err != nil {
		return false, err
	}
	switch cmp.Status {
	case "ahead", "identical":
		return true, nil
	case "behind", "diverged":
		return false, nil
	default:
		return false, fmt.Errorf("未知的 GitHub 分支比较结果 %q", cmp.Status)
	}
}

func (g *gitHubRepo) BuildTag(_, head, prefix string) (string, error) {
	// GitHub 不保证按创建时间排序，按提交 SHA 查找，不能只取第一页的首个 tag。
	for page := 1; ; page++ {
		var tags []struct {
			Name   string
			Commit struct{ SHA string }
		}
		more, err := g.get(fmt.Sprintf("/tags?per_page=100&page=%d", page), &tags)
		if err != nil {
			return "", err
		}
		for _, tag := range tags {
			if tag.Commit.SHA == head && strings.HasPrefix(tag.Name, prefix) {
				return tag.Name, nil
			}
		}
		if !more || len(tags) == 0 {
			return "", nil
		}
	}
}

func (g *gitHubRepo) File(path, ref string) ([]byte, error) {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	var data []byte
	_, err := g.get("/contents/"+strings.Join(parts, "/")+"?ref="+url.QueryEscape(ref), &data)
	if errors.Is(err, errNotFound) {
		return nil, nil
	}
	return data, err
}
