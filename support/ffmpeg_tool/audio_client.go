package ffmpeg_tool

const CoderMp3 = "mp3"
const Audio = "Audio"
const AudioTranscodeTemplate = "%s -i %s %s"

type AudioTranscode struct {
	srcFileType string
}

func NewAudioTranscode(fileType string) *AudioTranscode {
	return &AudioTranscode{
		srcFileType: fileType,
	}
}

func (at *AudioTranscode) GetCover(srcPath string) (string, error) {
	return "", nil
}
func (at *AudioTranscode) NeedTranscode(srcPath string) (bool, error) {
	// 不是mp3格式都需要转码
	if at.srcFileType != CoderMp3 {
		return true, nil
	}
	return needTranscode(srcPath, Audio, CoderMp3)
}

func (at *AudioTranscode) Transcode(srcPath, dstPath string) error {
	return transcode(AudioTranscodeTemplate, srcPath, dstPath)
}
func (at *AudioTranscode) GetDuration(srcPath string) (int64, error) {
	return getDuration(srcPath)
}

func (at *AudioTranscode) GetCodeRate(srcPath string) (int, error) {
	return getCodeRate(srcPath)
}
func (at *AudioTranscode) GetResRate(srcPath string) (string, error) {
	return "", nil
}
