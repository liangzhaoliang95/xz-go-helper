package ffmpeg_tool

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/bash_tool"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type IFfmpegTranscode interface {
	NeedTranscode(srcPath string) (bool, error)
	Transcode(srcPath, dstPath string) error
	GetDuration(srcPath string) (int64, error)
	GetCodeRate(srcPath string) (int, error)
	GetResRate(srcPath string) (string, error)
	GetCover(srcPath string) (string, error)
}

// 默认转码格式为文件名后缀
func transcode(transcodeTemplate, srcPath, dstPath string) error {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(transcodeTemplate, bash_tool.GetTranscodeTool(), srcPath, dstPath)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	logger.Debug("ffmpeg exec srcPath: %s, result: %s", srcPath, res)
	return err
}

// 获取音视频时长
func getDuration(srcPath string) (int64, error) {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(
		`%s -i '%s' 2>&1 | grep -m 1 'Duration:' | cut -d ' ' -f 4 | sed s/,// |  awk -F ":" '{ print (($1*3600) + ($2*60) + $3) * 1000 }'`,
		bash_tool.GetTranscodeTool(),
		srcPath,
	)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	logger.Debug("ffmpeg exec srcPath: %s, cmd:%s, result: %s", srcPath, arg, res)
	if err != nil {
		return 0, err
	}
	if len(string(res)) == 0 {
		return 0, nil
	}
	// Chrome只支持标准的H.264编码
	durStr := strings.Trim(string(res), "\n")
	floatDur, err := strconv.ParseFloat(durStr, 64)
	return int64(floatDur), err
}

// 获取码率
func getCodeRate(srcPath string) (int, error) {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(
		`%s -i %s 2>&1 | grep 'Audio:' | grep -m 1 'Hz'| awk -F "," '{print $2}'| awk -F " " '{print $1}'`,
		bash_tool.GetTranscodeTool(),
		srcPath,
	)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	logger.Debug("ffmpeg exec srcPath: %s, cmd:%s, result: %s", srcPath, arg, res)
	if err != nil {
		return 0, err
	}
	// Chrome只支持标准的H.264编码
	resStr := strings.Trim(string(res), "\n")
	if len(resStr) == 0 {
		return 0, nil
	}
	return strconv.Atoi(resStr)
}

// 获取分辨率
func getResRate(srcPath string) (string, error) {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(`%s -i %s 2>&1 | grep 'Video:' | grep -m 1 'fps' `,
		bash_tool.GetTranscodeTool(), srcPath)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	logger.Debug("ffmpeg exec srcPath: %s, cmd:%s, result: %s", srcPath, arg, res)

	resStr := extractResolution(string(res))
	return resStr, nil
}
func extractResolution(input string) string {
	re := regexp.MustCompile(`\b(\d{3,4}x\d{3,4})\b`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

func needTranscode(srcPath, streamType, coderType string) (bool, error) {
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(
		`%s -i %s 2>&1 | grep 'Stream' | grep -m 1 '%s:' | sed s/,// | awk -F " " '{ print $4 }'`,
		bash_tool.GetTranscodeTool(),
		srcPath,
		streamType,
	)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()

	logger.Debug("needTranscode exec srcPath: %s, cmd:%s, result: %s", srcPath, arg, res)

	if err != nil {
		logger.Error("transcodeCmd:%s, err: %s", arg, err)
		return true, err
	}
	// Chrome支持标准的H.264编码以及MP3编码
	coder := strings.Trim(string(res), "\n")
	if coder == coderType {
		return false, nil
	}
	return true, nil
}
