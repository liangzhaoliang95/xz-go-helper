package docx

import (
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/bash_tool"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
	"os"
	"os/exec"
	"strings"
)

const (
	cmdTemplate      = `'%s' '%s' -o '%s' --reference-doc=%s`
	defaultStyleDocx = "default-style.docx"
	inputTmpFilePath = "tmpInput.md"
)

// Md2DocxByBytes md格式的字节数组转docx
func Md2DocxByBytes(bytes []byte, docxFilePath string) error {
	inputFilePath, err := preCheckInputBytes(bytes)
	if err != nil {
		return err
	}
	return md2Docx(inputFilePath, docxFilePath)
}

// Md2DocxByFile md格式的文件转docx
func Md2DocxByFile(mdFilePath string, docxFilePath string) error {
	inputFilePath, err := preCheckInputFile(mdFilePath)
	if err != nil {
		return err
	}
	return md2Docx(inputFilePath, docxFilePath)
}

func md2Docx(inputFilePath string, docxFilePath string) error {
	defer func() { _ = os.Remove(inputFilePath) }()
	cmd := exec.Command(bash_tool.GetBashTool(), "-c")
	arg := fmt.Sprintf(
		cmdTemplate,
		bash_tool.GetPandocTool(),
		inputFilePath,
		docxFilePath,
		defaultStyleDocx,
	)
	cmd.Args = append(cmd.Args, arg)
	res, err := cmd.CombinedOutput()
	logger.Debug("pandoc exec: %s, result: %s", arg, res)
	return err
}

func preCheckInputFile(filePath string) (inputFilePath string, err error) {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return preCheckInputBytes(bytes)
}

func preCheckInputBytes(bytes []byte) (inputFilePath string, err error) {
	inputFilePath = util.GenObjectId() + inputTmpFilePath
	// pandoc转md的时候, 如果是间隔是单个换行符, 会导致docx转换出来部分格式无法识别, 所有换行符都需要替换为两个换行符
	updatedContent := strings.ReplaceAll(string(bytes), "\n\n", "\n")
	updatedContent = strings.ReplaceAll(updatedContent, "\n", "\n\n")

	err = os.WriteFile(inputFilePath, []byte(updatedContent), 0644)
	if err != nil {
		return "", err
	}

	return inputFilePath, nil
}
