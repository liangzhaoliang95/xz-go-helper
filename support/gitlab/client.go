package gitlab

import (
	"fmt"
	"strings"
	"time"

	"github.com/xanzy/go-gitlab"
)

// Client GitLab 客户端封装
type Client struct {
	client *gitlab.Client
}

// Config GitLab 配置
type Config struct {
	BaseURL string // GitLab 地址，如 https://gitlab.com（/api/v4 会自动拼接）
	Token   string // GitLab Personal Access Token
}

// NewClient 创建 GitLab 客户端
func NewClient(config *Config) (*Client, error) {
	if config == nil || config.BaseURL == "" {
		return nil, fmt.Errorf("gitlab base URL is required")
	}
	if config.Token == "" {
		return nil, fmt.Errorf("gitlab token is required")
	}

	// 自动拼接 /api/v4（兼容已包含 /api/v4 的旧配置）
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if !strings.HasSuffix(baseURL, "/api/v4") {
		baseURL = baseURL + "/api/v4"
	}

	client, err := gitlab.NewClient(config.Token, gitlab.WithBaseURL(baseURL))
	if err != nil {
		return nil, fmt.Errorf("failed to create gitlab client: %w", err)
	}

	return &Client{
		client: client,
	}, nil
}

// BranchInfo 分支信息
type BranchInfo struct {
	Name      string
	Commit    *CommitInfo
	Protected bool
}

// CommitInfo 提交信息
type CommitInfo struct {
	ID             string
	ShortID        string
	Title          string
	Message        string
	AuthorName     string
	AuthorEmail    string
	CommittedDate  time.Time
	CommitterName  string
	CommitterEmail string
	CreatedAt      time.Time
}

// TagInfo Tag 信息
type TagInfo struct {
	Name      string
	Message   string
	Target    string
	Commit    *CommitInfo
	CreatedAt time.Time
}

// GetBranchInfo 获取分支信息
func (c *Client) GetBranchInfo(projectID any, branchName string) (*BranchInfo, error) {
	branch, resp, err := c.client.Branches.GetBranch(projectID, branchName)
	if err != nil {
		// 如果是 404，表示分支不存在，返回 nil 而不是错误
		if resp != nil && resp.StatusCode == 404 {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get branch info: %w", err)
	}

	if branch == nil {
		return nil, nil
	}

	branchInfo := &BranchInfo{
		Name:      branch.Name,
		Protected: branch.Protected,
	}

	if branch.Commit != nil {
		branchInfo.Commit = convertCommit(branch.Commit)
	}

	return branchInfo, nil
}

// GetLatestCommit 获取分支最新的提交
func (c *Client) GetLatestCommit(projectID any, branchName string) ([]*CommitInfo, error) {
	opts := &gitlab.ListCommitsOptions{
		RefName: gitlab.Ptr(branchName),
		ListOptions: gitlab.ListOptions{
			Page:    1,
			PerPage: 1,
		},
	}

	commits, _, err := c.client.Commits.ListCommits(projectID, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest commit: %w", err)
	}

	result := make([]*CommitInfo, 0, len(commits))
	for _, commit := range commits {
		result = append(result, convertCommit(commit))
	}

	return result, nil
}

// GetLatestTagCommit 获取指定前缀的最新 tag 的提交信息
func (c *Client) GetLatestTagCommit(
	projectID any,
	branchName string,
	tagPrefix string,
) ([]*TagInfo, error) {
	// 用正则前缀匹配让 GitLab 服务端过滤，只取最新一条，避免全量拉取
	searchPattern := "^" + tagPrefix
	opts := &gitlab.ListTagsOptions{
		Search:  gitlab.Ptr(searchPattern),
		OrderBy: gitlab.Ptr("updated"),
		Sort:    gitlab.Ptr("desc"),
		ListOptions: gitlab.ListOptions{
			Page:    1,
			PerPage: 1,
		},
	}

	tags, _, err := c.client.Tags.ListTags(projectID, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	result := make([]*TagInfo, 0, len(tags))
	for _, tag := range tags {
		tagInfo := &TagInfo{
			Name:    tag.Name,
			Message: tag.Message,
			Target:  tag.Target,
		}
		if tag.Commit != nil {
			tagInfo.Commit = convertCommit(tag.Commit)
			tagInfo.CreatedAt = tagInfo.Commit.CreatedAt
		}
		result = append(result, tagInfo)
	}

	return result, nil
}

// ContainsBranchMasterLatestCommit 检查指定分支是否包含 master 分支的最新提交
func (c *Client) ContainsBranchMasterLatestCommit(
	projectID any,
	branchName string,
) (bool, error) {
	// 获取 master 分支最新提交
	masterCommits, err := c.GetLatestCommit(projectID, "master")
	if err != nil {
		return false, fmt.Errorf("failed to get master latest commit: %w", err)
	}

	if len(masterCommits) == 0 {
		return false, fmt.Errorf("master branch has no commits")
	}

	masterCommitID := masterCommits[0].ID

	// 获取指定分支的提交，最多往前探测 1000 条，避免全量拉取太慢
	const maxCommitsToCheck = 1000
	opts := &gitlab.ListCommitsOptions{
		RefName: gitlab.Ptr(branchName),
		ListOptions: gitlab.ListOptions{
			Page:    1,
			PerPage: 100,
		},
	}

	checkedCount := 0
	for {
		commits, resp, err := c.client.Commits.ListCommits(projectID, opts)
		if err != nil {
			return false, fmt.Errorf("failed to get branch commits: %w", err)
		}

		for _, commit := range commits {
			if commit.ID == masterCommitID {
				return true, nil
			}
		}

		checkedCount += len(commits)
		if resp.NextPage == 0 || checkedCount >= maxCommitsToCheck {
			break
		}
		opts.Page = resp.NextPage
	}

	return false, nil
}

// ProtectBranch 保护分支（禁止推送）
// 参考 GitLab API: POST /projects/:id/protected_branches
func (c *Client) ProtectBranch(projectID any, branchName string) error {
	// 设置分支保护选项
	// push_access_level: 0 表示无人可推送
	// merge_access_level: 40 表示仅维护者可合并
	// allow_force_push: false 禁止强制推送
	opts := &gitlab.ProtectRepositoryBranchesOptions{
		Name:             gitlab.Ptr(branchName),
		PushAccessLevel:  gitlab.Ptr(gitlab.NoPermissions),         // 0 - 无人可推送
		MergeAccessLevel: gitlab.Ptr(gitlab.MaintainerPermissions), // 40 - 仅维护者可合并
		AllowForcePush:   gitlab.Ptr(false),
	}

	_, resp, err := c.client.ProtectedBranches.ProtectRepositoryBranches(projectID, opts)
	if err != nil {
		// 如果是 409，表示分支保护已存在，不算错误
		if resp != nil && resp.StatusCode == 409 {
			return nil
		}
		return fmt.Errorf("failed to protect branch: %w", err)
	}

	return nil
}

// UnprotectBranch 取消分支保护
// 参考 GitLab API: DELETE /projects/:id/protected_branches/:name
func (c *Client) UnprotectBranch(projectID any, branchName string) error {
	_, err := c.client.ProtectedBranches.UnprotectRepositoryBranches(projectID, branchName)
	if err != nil {
		return fmt.Errorf("failed to unprotect branch: %w", err)
	}

	return nil
}

// DeleteBranch 删除分支
// 参考 GitLab API: DELETE /projects/:id/repository/branches/:branch
func (c *Client) DeleteBranch(projectID any, branchName string) error {
	resp, err := c.client.Branches.DeleteBranch(projectID, branchName)
	if err != nil {
		// 404 表示分支不存在，不算错误
		if resp != nil && resp.StatusCode == 404 {
			return nil
		}
		return fmt.Errorf("failed to delete branch: %w", err)
	}
	return nil
}

// IsProtectedBranch 检查分支是否受保护
func (c *Client) IsProtectedBranch(projectID any, branchName string) (bool, error) {
	branchInfo, err := c.GetBranchInfo(projectID, branchName)
	if err != nil {
		return false, err
	}

	if branchInfo == nil {
		return false, fmt.Errorf("branch not found: %s", branchName)
	}

	return branchInfo.Protected, nil
}

// ProjectInfo GitLab 项目摘要信息
type ProjectInfo struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	PathWithNS    string `json:"pathWithNamespace"`
	Namespace     string `json:"namespace"`
	NSKind        string `json:"nsKind"`
	WebURL        string `json:"webUrl"`
	SSHURLToRepo  string `json:"sshUrlToRepo"`
	HTTPURLToRepo string `json:"httpUrlToRepo"`
	Description   string `json:"description,omitempty"`
	DefaultBranch string `json:"defaultBranch,omitempty"`
}

// ListProjects 获取当前 token 可访问的所有项目（membership=true）
func (c *Client) ListProjects() ([]*ProjectInfo, error) {
	allProjects := make([]*ProjectInfo, 0)
	opts := &gitlab.ListProjectsOptions{
		Membership: gitlab.Ptr(true),
		Archived:   gitlab.Ptr(false),
		ListOptions: gitlab.ListOptions{
			Page:    1,
			PerPage: 100,
		},
	}

	for {
		projects, resp, err := c.client.Projects.ListProjects(opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list gitlab projects: %w", err)
		}

		for _, p := range projects {
			if p == nil {
				continue
			}
			var namespace, nsKind string
			if p.Namespace != nil {
				namespace, nsKind = p.Namespace.FullPath, p.Namespace.Kind
			}
			info := &ProjectInfo{
				ID:            p.ID,
				Name:          p.Path,
				Path:          p.Path,
				PathWithNS:    p.PathWithNamespace,
				Namespace:     namespace,
				NSKind:        nsKind,
				WebURL:        p.WebURL,
				SSHURLToRepo:  p.SSHURLToRepo,
				HTTPURLToRepo: p.HTTPURLToRepo,
				DefaultBranch: p.DefaultBranch,
			}
			if p.Description != "" {
				info.Description = p.Description
			}
			allProjects = append(allProjects, info)
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allProjects, nil
}

// GetCommitsBetweenTags 获取两个 tag 之间的 commit 记录
// fromTag 为上一个 tag（不含），toTag 为当前 tag（含）
// 如果 fromTag 为空，则获取 toTag 之前的所有 commit（最多10条）
func (c *Client) GetCommitsBetweenTags(
	projectID any,
	fromTag, toTag string,
) ([]*CommitInfo, error) {
	opts := &gitlab.ListCommitsOptions{
		RefName: gitlab.Ptr(toTag),
		ListOptions: gitlab.ListOptions{
			Page:    1,
			PerPage: 10,
		},
	}

	allCommits := make([]*CommitInfo, 0)

	// 如果没有 fromTag，直接获取 toTag 的最近 commit
	if fromTag == "" {
		commits, _, err := c.client.Commits.ListCommits(projectID, opts)
		if err != nil {
			return nil, fmt.Errorf("获取 commit 列表失败: %w", err)
		}
		for _, commit := range commits {
			allCommits = append(allCommits, convertCommit(commit))
		}
		return allCommits, nil
	}

	// 获取 fromTag 的 commit ID，用于截止
	fromTagInfo, _, err := c.client.Tags.GetTag(projectID, fromTag)
	if err != nil {
		// fromTag 不存在时，降级为获取 toTag 的最近 commit
		commits, _, listErr := c.client.Commits.ListCommits(projectID, opts)
		if listErr != nil {
			return nil, fmt.Errorf("获取 commit 列表失败: %w", listErr)
		}
		for _, commit := range commits {
			allCommits = append(allCommits, convertCommit(commit))
		}
		return allCommits, nil
	}

	var fromCommitID string
	if fromTagInfo != nil && fromTagInfo.Commit != nil {
		fromCommitID = fromTagInfo.Commit.ID
	}

	// 分页获取 toTag 的 commit，直到遇到 fromTag 的 commit
	for {
		commits, resp, err := c.client.Commits.ListCommits(projectID, opts)
		if err != nil {
			return nil, fmt.Errorf("获取 commit 列表失败: %w", err)
		}

		for _, commit := range commits {
			if fromCommitID != "" && commit.ID == fromCommitID {
				return allCommits, nil
			}
			allCommits = append(allCommits, convertCommit(commit))
		}

		if resp.NextPage == 0 || len(allCommits) >= 200 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allCommits, nil
}

// GetFileContent 获取仓库中指定文件的原始内容
// 如果文件不存在（404），返回 nil, nil
func (c *Client) GetFileContent(projectID any, filePath, ref string) ([]byte, error) {
	opts := &gitlab.GetRawFileOptions{
		Ref: gitlab.Ptr(ref),
	}
	content, resp, err := c.client.RepositoryFiles.GetRawFile(projectID, filePath, opts)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get file content: %w", err)
	}
	return content, nil
}

// convertCommit 转换 GitLab Commit 为内部 CommitInfo
func convertCommit(commit *gitlab.Commit) *CommitInfo {
	if commit == nil {
		return nil
	}

	info := &CommitInfo{
		ID:             commit.ID,
		ShortID:        commit.ShortID,
		Title:          commit.Title,
		Message:        commit.Message,
		AuthorName:     commit.AuthorName,
		AuthorEmail:    commit.AuthorEmail,
		CommitterName:  commit.CommitterName,
		CommitterEmail: commit.CommitterEmail,
	}

	if commit.CommittedDate != nil {
		info.CommittedDate = *commit.CommittedDate
	}

	if commit.CreatedAt != nil {
		info.CreatedAt = *commit.CreatedAt
	}

	return info
}
