package ffmpeg_tool

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func GetVideoDuration(videoPath string) int64 {
	fmt.Println("start remote get video duration with url:", videoPath)
	cmd := exec.Command(
		"ffprobe",
		"-v",
		"error",
		"-show_entries",
		"format=duration",
		"-of",
		"default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	output, err := cmd.Output()

	if err != nil {
		fmt.Println("无法获取视频时长:", err, videoPath)
		return 0
	}
	durationStr := strings.TrimSpace(string(output))
	fmt.Println("result remote get video duration :", durationStr)
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		fmt.Println("无法解析视频时长:", err)
		return 0
	}

	durationMs := int64(duration * 1000)
	return durationMs
}

// 生成指定时长的纯黑ts
func GenBlackTsFile(duration int64, tsPath string) error {
	logger.Info("GenBlackTsFile duration:%d,tsPath:%s", duration, tsPath)
	// ffmpeg -f lavfi -i color=c=black:s=1280x720:r=25 -frames:v 38 output.ts
	// ffmpeg -f lavfi -i color=c=black:s=1280x720:d=10 -vf "noise=alls=10:allf=t+u" -c:v libx264 -f mpegts output.ts
	// 1000ms = 1s 1s = 25帧
	// ffmpeg -f lavfi -i color=c=black:s=1280x720:d=10 -f lavfi -i sine=frequency=440:duration=10 -c:v libx264 -c:a aac -t 10 -pix_fmt yuv420p -strict -2 -shortest output.ts
	// frames := duration / 40

	// 保留三位小数
	durationS := strconv.FormatFloat(float64(duration)/1000, 'f', 3, 64)
	println("durationS:", durationS)
	// ffmpeg -f lavfi -i color=c=black:s=1280x720:d=484.2 -f lavfi -i anullsrc=channel_layout=stereo:sample_rate=48000 -c:v libx264 -c:a aac  -pix_fmt yuv420p -t 484.2 output.ts
	cmd := exec.Command(
		"ffmpeg",
		"-f",
		"lavfi",
		"-i",
		"color=c=black:s=1280x720:d="+durationS,
		"-f",
		"lavfi",
		"-i",
		"anullsrc=channel_layout=stereo:sample_rate=48000",
		"-c:v",
		"libx264",
		"-c:a",
		"aac",
		"-b:a", "128k",
		"-pix_fmt",
		"yuv420p",
		"-t",
		durationS,
		tsPath,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()

	if err != nil {
		fmt.Println("无法生成纯黑ts:", err)
		return err
	}
	return nil
}
