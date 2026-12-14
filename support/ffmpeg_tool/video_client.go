package ffmpeg_tool

import (
	"errors"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/bash_tool"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"os/exec"
	"strings"

	uuid "github.com/satori/go.uuid"
)

const coderH264 = "h264"
const coderAac = "aac"
const Video = "Video"
const Mp4 = "mp4"

const VideoTranscodeTemplate = "%s -i %s -c:v libx264 -c:a aac %s"

type VideoTranscode struct {
	transcodeTool string
	bashTool      string
	srcFileType   string
}

// ffmpeg -i input_video.mp4 -vframes 1 output_frame.jpg
func (vt *VideoTranscode) GetCover(srcPath string) (string, error) {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	cover := uuid.NewV4().String() + ".jpg"
	arg := fmt.Sprintf("%s -i %s -vframes 1 %s", bash_tool.GetTranscodeTool(), srcPath, cover)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("ffmpeg exec srcPath: %s, result: %s, err: %s", srcPath, res, err)
		return "", err
	}
	return cover, nil
}

var VideoTranscodeInstance *VideoTranscode

func init() {
	VideoTranscodeInstance = NewVideoTranscode(Mp4)
}

func NewVideoTranscode(fileType string) *VideoTranscode {
	return &VideoTranscode{
		transcodeTool: bash_tool.GetTranscodeTool(),
		bashTool:      bash_tool.GetBashTool(),
		srcFileType:   fileType,
	}
}

func (vt *VideoTranscode) NeedTranscode(srcPath string) (bool, error) {
	// 不是 mp4格式都需要转码
	if vt.srcFileType != Mp4 {
		return true, nil
	}
	// 视频需要判断视频流和音频流
	videoNeedTranscode, _ := needTranscode(srcPath, Video, coderH264)
	audioNeedTranscode, _ := needTranscode(srcPath, Audio, coderAac)
	return videoNeedTranscode || audioNeedTranscode, nil
}

func (vt *VideoTranscode) Transcode(srcPath, dstPath string) error {
	return transcode(VideoTranscodeTemplate, srcPath, dstPath)
}
func (vt *VideoTranscode) GetDuration(srcPath string) (int64, error) {
	return getDuration(srcPath)
}
func (vt *VideoTranscode) GetCodeRate(srcPath string) (int, error) {
	return getCodeRate(srcPath)
}
func (vt *VideoTranscode) GetResRate(srcPath string) (string, error) {
	return getResRate(srcPath)
}

// CaptureCover 视频截取第一帧当封面
func CaptureCover(srcPath string, coverPath string) error {
	cmd := exec.Command(bash_tool.GetTranscodeTool(), "-i", srcPath)
	cmd.Args = append(cmd.Args, "-y", "-f", "image2")
	cmd.Args = append(cmd.Args, "-frames", "1", coverPath)
	res, _ := cmd.CombinedOutput()

	logger.Debug("ffmpeg exec srcPath: %s, result: %s", srcPath, res)
	if err := extraError(string(res)); err != nil {
		return errors.New("ffmpeg exec error while transcode: " + err.Error())
	}
	return nil
}

func extraError(res string) error {
	if strings.Contains(res, "Output file #0 does not contain any stream") {
		return errors.New("couldn't transcode av,the file disabled")
	}
	return nil
}
