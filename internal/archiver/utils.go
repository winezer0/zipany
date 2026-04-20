package archiver

import (
	"fmt"
	"os"
	"strings"
)

// isDirEmpty 检查目录是否为空
func isDirEmpty(dirPath string) (bool, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return false, err
	}

	// 检查是否有非隐藏文件/子目录
	for _, entry := range entries {
		// 跳过隐藏文件（如 .gitkeep）
		name := entry.Name()
		if !strings.HasPrefix(name, ".") {
			return false, nil
		}
	}

	return true, nil
}

// VerifyOutput 验证输出文件是否生成
func VerifyOutput(outputFile string) (int64, error) {
	fileInfo, err := os.Stat(outputFile)
	if err != nil {
		return 0, fmt.Errorf("output file does not exist: %w", err)
	}

	if fileInfo.Size() == 0 {
		return 0, fmt.Errorf("output file is empty")
	}

	return fileInfo.Size(), nil
}
