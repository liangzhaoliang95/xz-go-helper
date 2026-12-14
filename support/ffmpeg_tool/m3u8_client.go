/**
 * @author  zhaoliang.liang
 * @date  2025/12/1 15:45
 */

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

const M3u8 = "m3u8"

// m3u8转码参数
// -c:v libx264 视频编码使用H.264
// -c:a aac 音频编码使用AAC
// -pix_fmt yuv420p 像素格式
// -f hls 输出HLS格式
// -hls_list_size 0 保留所有切片
// -hls_time 15 每个切片15秒
// -r 25 帧率25fps
const M3u8TranscodeTemplate = "%s -i %s -c:v libx264 -c:a aac -pix_fmt yuv420p -f hls -hls_list_size 0 -hls_time 15 -r 25 %s"

type M3u8Transcode struct {
	transcodeTool string
	bashTool      string
	srcFileType   string
}

func NewM3u8Transcode(fileType string) *M3u8Transcode {
	return &M3u8Transcode{
		transcodeTool: bash_tool.GetTranscodeTool(),
		bashTool:      bash_tool.GetBashTool(),
		srcFileType:   fileType,
	}
}

// GetCover 获取视频封面（截取第一帧）
func (mt *M3u8Transcode) GetCover(srcPath string) (string, error) {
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

// NeedTranscode 判断是否需要转码
// m3u8格式总是需要转码（因为需要生成HLS格式）
func (mt *M3u8Transcode) NeedTranscode(srcPath string) (bool, error) {
	// 目标格式是m3u8时，总是需要转码成HLS格式
	// 即使源文件编码格式正确，也需要切片成.ts文件
	return true, nil
}

// Transcode 执行转码
func (mt *M3u8Transcode) Transcode(srcPath, dstPath string) error {
	return transcode(M3u8TranscodeTemplate, srcPath, dstPath)
}

// GetDuration 获取视频时长
func (mt *M3u8Transcode) GetDuration(srcPath string) (int64, error) {
	return getDuration(srcPath)
}

// GetCodeRate 获取码率
func (mt *M3u8Transcode) GetCodeRate(srcPath string) (int, error) {
	return getCodeRate(srcPath)
}

// GetResRate 获取分辨率
func (mt *M3u8Transcode) GetResRate(srcPath string) (string, error) {
	return getResRate(srcPath)
}

//nolint:unused // 保留供将来使用
func extraM3u8Error(res string) error {
	if strings.Contains(res, "Output file #0 does not contain any stream") {
		return errors.New("couldn't transcode m3u8, the file disabled")
	}
	return nil
}
