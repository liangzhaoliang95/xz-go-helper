package http_util

import (
	"mime/multipart"
)

type AttachMentRequest interface {
	GetLocation(name string) string
}

type DiskFile struct {
	Dir  string
	Name string
}

func (df *DiskFile) GetLocation(name string) string {
	return df.Dir
}

type MemoryFile struct {
}

type Saver interface {
	Save(reader *multipart.Part)
}
