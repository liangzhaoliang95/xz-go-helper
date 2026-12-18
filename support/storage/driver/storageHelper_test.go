package driver

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/liangzhaoliang95/xz-go-helper/support/storage/config"
)

type folderStorage struct {
	Storage
	keys     []string
	mu       sync.Mutex
	calls    []string
	failures map[string]error
}

func (s *folderStorage) helper() *StorageHelper {
	return &StorageHelper{st: s, storageConfig: &config.StorageConfig{Bucket: "test"}}
}

func (s *folderStorage) ListObjects(_, prefix string) ([]Content, error) {
	var list []Content
	for _, key := range s.keys {
		if strings.HasPrefix(key, prefix) {
			list = append(list, Content{Key: key})
		}
	}
	return list, nil
}

func (s *folderStorage) record(call string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
	return s.failures[call]
}
func (s *folderStorage) CopyObject(_, src, dst string) error {
	return s.record("copy " + src + " " + dst)
}
func (s *folderStorage) DeleteObject(_, key string) error { return s.record("delete " + key) }
func (s *folderStorage) SetObjectAcl(_, key string, acl StorageAcl) error {
	return s.record("acl " + key + " " + string(acl))
}
func (s *folderStorage) GetFile(_, key, _ string) error { return s.record("get " + key) }
func (s *folderStorage) PutFileWithMeta(_, key, _ string, _ *Metadata) error {
	return s.record("put " + key)
}
func (s *folderStorage) PutFile(_, key, _ string, _ map[string]string) error {
	return s.record("put " + key)
}

func TestMoveFolderCopyFailureKeepsSource(t *testing.T) {
	copyErr := errors.New("copy failed")
	s := &folderStorage{keys: []string{"src/", "src/a", "src/sub/b", "src-other/c"}, failures: map[string]error{"copy src/a dst/a": copyErr}}
	err := s.helper().MoveFolder("src", "dst")
	if !errors.Is(err, copyErr) {
		t.Errorf("want copy failure, got %v", err)
	}
	slices.Sort(s.calls)
	want := []string{"copy src/a dst/a", "copy src/sub/b dst/sub/b", "delete src/sub/b"}
	if !slices.Equal(s.calls, want) {
		t.Errorf("calls = %q, want %q", s.calls, want)
	}
}

func TestMoveWithAclStopsAtFailure(t *testing.T) {
	steps := []string{"copy src/a dst/a", "acl dst/a private", "delete src/a"}
	for i, step := range steps {
		for _, folder := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/folder=%t", step, folder), func(t *testing.T) {
				failure := errors.New("failed")
				s := &folderStorage{keys: []string{"src/a"}, failures: map[string]error{step: failure}}
				h := s.helper()
				var err error
				if folder {
					err = h.MoveFolderWithAcl("src/", "dst/", AclPrivate)
				} else {
					err = h.MoveWithAcl("src/a", "dst/a", AclPrivate)
				}
				if !errors.Is(err, failure) || !slices.Equal(s.calls, steps[:i+1]) {
					t.Fatalf("err=%v calls=%q", err, s.calls)
				}
			})
		}
	}
}

func TestMoveRejectsOverlappingKeysBeforeWriting(t *testing.T) {
	s := &folderStorage{keys: []string{"src/a", "src/sub/a"}}
	h := s.helper()
	if h.Move("src/a", "src/a") == nil || h.MoveFolder("src", "src/sub") == nil || len(s.calls) != 0 {
		t.Fatalf("unexpected copy or delete: %q", s.calls)
	}
}

func TestFolderErrors(t *testing.T) {
	failure := errors.New("object error")
	s := &folderStorage{keys: []string{"src/a"}, failures: map[string]error{"copy src/a dst/a": failure, "acl src/a private": failure, "delete src/a": failure}}
	h := s.helper()
	for _, err := range []error{h.CopyFolder("src", "dst"), h.CopyFolderWithAcl("src", "dst", AclPrivate), h.SetFolderAcl("src", AclPrivate), h.DeleteFolder("src")} {
		if !errors.Is(err, failure) {
			t.Errorf("lost object error: %v", err)
		}
	}
}

func TestFolderTransferFailures(t *testing.T) {
	dir := t.TempDir()
	failure := errors.New("transfer failed")
	s := &folderStorage{failures: map[string]error{}}
	for i := range 32 {
		name := fmt.Sprintf("%02d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
		key := "src/" + name
		s.keys = append(s.keys, key)
		if i%2 == 0 {
			s.failures["get "+key] = failure
			s.failures["put "+key] = failure
		}
	}
	h := s.helper()
	failed, err := h.GetFolder("src", t.TempDir())
	if !errors.Is(err, failure) || len(failed) != 16 {
		t.Fatalf("download failures=%d err=%v", len(failed), err)
	}
	files, err := h.PutFolder("src", dir, nil)
	if !errors.Is(err, failure) || len(files) != 16 {
		t.Fatalf("upload failures=%d err=%v", len(files), err)
	}
	files, ok, err := h.PutFolder2("src", dir, nil)
	if !errors.Is(err, failure) || len(files) != 16 || len(ok) != 16 {
		t.Fatalf("failed=%d succeeded=%d err=%v", len(files), len(ok), err)
	}
	if _, err := h.PutFolder("src", filepath.Join(dir, "missing"), nil); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("walk error=%v", err)
	}
}

func TestFolderValidation(t *testing.T) {
	s := &folderStorage{keys: []string{"src/a", "src/../invalid"}}
	h := s.helper()
	if _, err := h.GetFolderRegex("src", t.TempDir(), "["); err == nil {
		t.Error("invalid regexp accepted")
	}
	if _, err := h.PutFolder("src", "", nil); err == nil {
		t.Error("empty local path accepted")
	}
	failed, err := h.GetFolder("src", t.TempDir())
	if err == nil || len(failed) != 1 || failed[0].Key != "src/../invalid" || !slices.Equal(s.calls, []string{"get src/a"}) {
		t.Fatalf("failed=%v err=%v calls=%q", failed, err, s.calls)
	}
}

func TestMinioUnsupportedACL(t *testing.T) {
	var client minioStorage
	if err := client.SetObjectAcl("bucket", "key", AclPrivate); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatal(err)
	}
}

func TestFailedWriteReported(t *testing.T) {
	err := saveObject(filepath.Join(t.TempDir(), "dir", "file"), iotest.ErrReader(io.ErrUnexpectedEOF))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

func TestRootFolderUploadAndMove(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	s := &folderStorage{keys: []string{"src/a"}}
	h := s.helper()
	if _, err := h.PutFolder("", dir, nil); err != nil {
		t.Fatal(err)
	}
	if err := h.MoveFolder("src", ""); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.calls, []string{"put a", "copy src/a a", "delete src/a"}) {
		t.Fatal(s.calls)
	}
}
