package driver

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/liangzhaoliang95/xz-go-helper/support/concurrent"
)

// 目录与原始对象前缀不同，例如 src 不应匹配 src-backup。
func folderPrefix(dir string) string {
	if dir != "" && !strings.HasSuffix(dir, "/") {
		return dir + "/"
	}
	return dir
}

// 同一批任务允许部分成功。只在收集结果时加锁，等所有任务完成后再返回错误。
type folderBatch struct {
	limit *concurrent.GoLimit
	mu    sync.Mutex
	errs  []error
}

func newFolderBatch() *folderBatch {
	return &folderBatch{limit: concurrent.NewGoLimit(max(1, GO_LIMIT_COUNT))}
}

func (b *folderBatch) run(key string, task func() error, record func(error)) {
	b.limit.Run(func() {
		var err error
		defer func() {
			// GoLimit 会恢复 panic，必须先将其计入失败，避免调用方收到成功结果。
			if p := recover(); p != nil {
				err = fmt.Errorf("storage task panic: %v", p)
			}
			if err == nil && record == nil {
				return
			}
			b.mu.Lock()
			defer b.mu.Unlock()
			if err != nil {
				b.errs = append(b.errs, fmt.Errorf("%s: %w", key, err))
			}
			if record != nil {
				record(err)
			}
		}()
		err = task()
	})
}

func (b *folderBatch) wait() error {
	b.limit.Wait()
	return errors.Join(b.errs...)
}

func saveObject(localFile string, body io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(localFile), 0755); err != nil {
		return err
	}
	fd, err := os.OpenFile(localFile, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(fd, body)
	return errors.Join(copyErr, fd.Close())
}

// GetFolder 返回下载失败的对象和错误。未能列出对象时，失败列表为 nil。
func (h *StorageHelper) GetFolder(remoteDir, localFolder string) ([]Content, error) {
	return h.GetFolderFilter(remoteDir, localFolder, func(string) bool { return true })
}

func (h *StorageHelper) GetFolderRegex(remoteDir, localFolder, pattern string) ([]Content, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return h.GetFolderFilter(remoteDir, localFolder, re.MatchString)
}

func (h *StorageHelper) GetFolderFilter(remoteDir, localFolder string, match func(string) bool) ([]Content, error) {
	prefix := folderPrefix(remoteDir)
	contents, err := h.ListObjects(prefix)
	if err != nil {
		return nil, err
	}
	failed := make([]Content, 0)
	batch := newFolderBatch()
	for _, c := range contents {
		if !match(c.Key) {
			continue
		}
		batch.run(c.Key, func() error {
			name := strings.TrimPrefix(c.Key, prefix)
			if name == "" {
				return os.MkdirAll(localFolder, 0755)
			}
			if !filepath.IsLocal(name) {
				return fmt.Errorf("invalid local file name %q", name)
			}
			dest := filepath.Join(localFolder, name)
			if strings.HasSuffix(c.Key, "/") {
				return os.MkdirAll(dest, 0755)
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
				return err
			}
			return h.GetFile(c.Key, dest)
		}, func(err error) {
			if err != nil {
				failed = append(failed, c)
			}
		})
	}
	err = batch.wait()
	return failed, err
}

// PutFolder 返回失败的本地文件及目录遍历、上传过程中遇到的错误。
func (h *StorageHelper) PutFolder(remoteDir, localFolder string, optionMethod func(string) map[string]string) ([]string, error) {
	failed, _, err := h.putFolder(remoteDir, localFolder, optionMethod, false)
	return failed, err
}

func (h *StorageHelper) PutFolderToOss(remoteDir, localFolder string) ([]string, error) {
	return h.PutFolder(remoteDir, localFolder, nil)
}

// PutFolder2 同时返回失败、成功的本地文件及错误。
func (h *StorageHelper) PutFolder2(remoteDir, localFolder string, optionMethod func(string) map[string]string) ([]string, []string, error) {
	return h.putFolder(remoteDir, localFolder, optionMethod, true)
}

func (h *StorageHelper) putFolder(
	remoteDir, localFolder string,
	optionMethod func(string) map[string]string,
	trackSuccess bool,
) ([]string, []string, error) {
	var failed, success []string
	if !trackSuccess {
		failed = make([]string, 0)
	}
	if localFolder == "" {
		return failed, success, errors.New("empty local folder")
	}
	localFolder = filepath.Clean(localFolder)
	batch := newFolderBatch()
	walkErr := filepath.WalkDir(localFolder, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(localFolder, path)
		if err != nil {
			return err
		}
		if rel == "." {
			rel = entry.Name()
		}
		key := folderPrefix(remoteDir) + filepath.ToSlash(rel)
		file := filepath.ToSlash(path)
		batch.run(file, func() error {
			if optionMethod != nil {
				// 部分存储驱动会修改传入的元数据。
				return h.PutFile(key, file, maps.Clone(optionMethod(file)))
			}
			// 保留两个公开入口原有的默认元数据处理。
			if trackSuccess {
				return h.PutFile(key, file, nil)
			}
			return h.PutFileWithMeta(key, file, &Metadata{})
		}, func(err error) {
			if err != nil {
				failed = append(failed, file)
			} else if trackSuccess {
				success = append(success, file)
			}
		})
		return nil
	})
	err := errors.Join(walkErr, batch.wait())
	return failed, success, err
}

func (h *StorageHelper) GetFolderSize(remoteDir string) (int64, error) {
	contents, err := h.ListObjects(folderPrefix(remoteDir))
	if err != nil {
		return 0, err
	}
	var size int64
	for _, c := range contents {
		size += c.Size
	}
	return size, nil
}

func (h *StorageHelper) forEachObject(remoteDir string, fn func(string) error) error {
	contents, err := h.ListObjects(folderPrefix(remoteDir))
	if err != nil {
		return err
	}
	batch := newFolderBatch()
	for _, c := range contents {
		batch.run(c.Key, func() error { return fn(c.Key) }, nil)
	}
	return batch.wait()
}

func (h *StorageHelper) DeleteFolder(remoteDir string) error {
	return h.forEachObject(remoteDir, h.DeleteObject)
}

func (h *StorageHelper) SetFolderAcl(remoteDir string, acl StorageAcl) error {
	return h.forEachObject(remoteDir, func(key string) error { return h.SetObjectAcl(key, acl) })
}

func (h *StorageHelper) CopyFolder(src, dst string) error {
	return h.transferFolder(src, dst, h.CopyObject)
}

func (h *StorageHelper) CopyFolderWithAcl(src, dst string, acl StorageAcl) error {
	return h.transferFolder(src, dst, func(from, to string) error { return h.copyWithAcl(from, to, acl) })
}

func (h *StorageHelper) copyWithAcl(src, dst string, acl StorageAcl) error {
	if err := h.CopyObject(src, dst); err != nil {
		return err
	}
	if acl != "" {
		return h.SetObjectAcl(dst, acl)
	}
	return nil
}

func (h *StorageHelper) Move(src, dst string) error {
	return h.MoveWithAcl(src, dst, "")
}

func (h *StorageHelper) MoveWithAcl(src, dst string, acl StorageAcl) error {
	if src == dst {
		return errors.New("source and destination keys are identical")
	}
	if err := h.copyWithAcl(src, dst, acl); err != nil {
		return err
	}
	return h.DeleteObject(src)
}

func (h *StorageHelper) MoveFolder(src, dst string) error {
	return h.transferFolder(src, dst, h.Move)
}

func (h *StorageHelper) MoveFolderWithAcl(src, dst string, acl StorageAcl) error {
	return h.transferFolder(src, dst, func(from, to string) error { return h.MoveWithAcl(from, to, acl) })
}

func (h *StorageHelper) transferFolder(src, dst string, transfer func(string, string) error) error {
	src, dst = folderPrefix(src), folderPrefix(dst)
	if src == dst {
		return errors.New("source and destination folders are identical")
	}
	contents, err := h.ListObjects(src)
	if err != nil {
		return err
	}
	// 在写入前检查整批映射，防止并发覆盖、删除另一项的源文件。
	sources := make(map[string]struct{}, len(contents))
	for _, c := range contents {
		sources[c.Key] = struct{}{}
	}
	for _, c := range contents {
		if strings.HasSuffix(c.Key, "/") {
			continue
		}
		dest := dst + strings.TrimPrefix(c.Key, src)
		if _, exists := sources[dest]; exists {
			return fmt.Errorf("destination %q overlaps a source object", dest)
		}
	}
	batch := newFolderBatch()
	for _, c := range contents {
		if strings.HasSuffix(c.Key, "/") {
			continue
		}
		batch.run(c.Key, func() error { return transfer(c.Key, dst+strings.TrimPrefix(c.Key, src)) }, nil)
	}
	return batch.wait()
}
