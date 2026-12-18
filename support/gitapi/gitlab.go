package gitapi

import (
	"fmt"

	"github.com/liangzhaoliang95/xz-go-helper/support/gitlab"
)

type gitLabRepo struct {
	client *gitlab.Client
	id     int
}

func (g *gitLabRepo) BranchHead(branch string) (string, error) {
	b, err := g.client.GetBranchInfo(g.id, branch)
	if err != nil || b == nil {
		return "", err
	}
	if b.Commit == nil || b.Commit.ID == "" {
		return "", fmt.Errorf("GitLab 分支 %s 缺少提交信息", branch)
	}
	return b.Commit.ID, nil
}

func (g *gitLabRepo) ContainsBase(branch, _ string) (bool, error) {
	if branch == "master" || branch == "main" {
		return true, nil
	}
	return g.client.ContainsBranchMasterLatestCommit(g.id, branch)
}

func (g *gitLabRepo) BuildTag(branch, head, prefix string) (string, error) {
	tags, err := g.client.GetLatestTagCommit(g.id, branch, prefix)
	if err != nil {
		return "", err
	}
	if len(tags) > 0 && tags[0].Commit != nil && tags[0].Commit.ID == head {
		return tags[0].Name, nil
	}
	return "", nil
}

func (g *gitLabRepo) File(path, ref string) ([]byte, error) {
	return g.client.GetFileContent(g.id, path, ref)
}
