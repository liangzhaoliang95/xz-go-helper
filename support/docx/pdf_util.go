package docx

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/bash_tool"
	"os/exec"
	"strconv"

	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
)

func LoadParsePdf(
	lessonName string,
	validPageNos []int,
	localFolder string,
	pdfName string,
	imgPrefix string,
) (int, error) {
	// 通过exec.Command函数执行命令或者shell
	// 第一个参数是命令路径，当然如果PATH路径可以搜索到命令，可以不用输入完整的路径
	// 第二到第N个参数是命令的参数
	// 下面语句等价于执行命令: ls -l /var/
	//-sDEVICE=jpeg -sOutputFile=dst/%d.jpg -dLastPage=50 -dBATCH -dNOPAUSE -r300 ./wyytest2.pdf
	if len(validPageNos) == 0 || len(pdfName) == 0 {
		logger.Info("lesson %s , skip convert pdf %s to img \n", lessonName, pdfName)
		return 0, nil
	}
	logger.Info("lesson %s , begin convert pdf %s to img \n", lessonName, pdfName)
	for _, num := range validPageNos {
		imgName := fmt.Sprintf("%s/%s%d.jpg", localFolder, imgPrefix, num)
		logger.Info("lesson %s, gen pdf img %s begin", lessonName, imgName)
		// 解析合适大小的图片
		// 解决线上解析出22M图片,经过image.decode和transform处理后内存上升到3-4G,出现oom
		err := ParseRightSize(imgName, num, util.JoinPath(localFolder, pdfName))
		if err != nil {
			logger.Error("%s parse right size err %v", lessonName, err)
			continue
		}
		logger.Info("lesson %s, get img %s success ", lessonName, imgName)
		err = util.ChangeImageSize(imgName, 2480, 0)
		// util.PrintMem(lessonName)
		if err != nil {
			logger.Error("%s change image size err %v", lessonName, err)
			continue
		}
	}
	return 0, nil
}

// image.decode后内存占用很高，统计发现
// jpg 22M 内存占用2G
// jpg 11M 内存占用1.1G
// jpg 3M 内存占用260M
// jpg 2M 内存占用252M
const LimitImageSize = 3 * 1024 * 1024 // 大于该值 ，多个协程同时处理， 容易造成程序oom
var DpiArr = []string{
	"300",
	"200",
	"150",
	"120",
} // 这里由高分辨率到低，逐个尝试，直到解析的图片小于LIMITiameSize或者分辨率为120；其实如果分辨率为120，图片还大于3M ，图片还是很清晰
func ParseRightSize(outPutFile string, pageNum int, inputPdfFile string) error {
	for i, dpi := range DpiArr {
		logger.Info("gen pdf img %v ,at %d times,dpi is %v", outPutFile, i+1, dpi)

		cmd := exec.Command(bash_tool.GetBashTool(), "-c")
		arg := fmt.Sprintf(
			`%s -sDEVICE=jpeg -sOutputFile=%s -dFirstPage=%d -dLastPage=%d -dBATCH -dNOPAUSE -r%s %s`,
			strconv.Quote(bash_tool.GetGhostScriptTool()),
			strconv.Quote(outPutFile),
			pageNum,
			pageNum,
			dpi,
			strconv.Quote(inputPdfFile),
		)
		logger.Debug("gen pdf img %s ,%s", outPutFile, arg)
		cmd.Args = append(cmd.Args, arg)
		output, err := cmd.CombinedOutput()

		if err != nil {
			logger.Warn("gen pdf img %s failed,err = %s,%s", outPutFile, err, string(output))
			return err
		}
		logger.Info("gen pdf img %s ,%s", outPutFile, string(output))
		fInfo, err := util.GetFileInfo(outPutFile)
		if err != nil {
			logger.Error("get FileInfo err %v", err)
		}
		if fInfo.Size() > LimitImageSize {
			logger.Warn(
				"pdf image %s size is too big %v B ,expect less than %v B",
				outPutFile,
				fInfo.Size(),
				LimitImageSize,
			)
			continue
		}
	}
	return nil
}
