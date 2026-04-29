package archiver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// isOutputFile 检查路径是否是输出文件（避免把输出文件打包进去）
func isOutputFile(path, outputFile string) bool {
	absPath, err1 := filepath.Abs(path)
	absOutput, err2 := filepath.Abs(outputFile)
	if err1 != nil || err2 != nil {
		absPath = filepath.Clean(path)
		absOutput = filepath.Clean(outputFile)
	} else {
		absPath = filepath.Clean(absPath)
		absOutput = filepath.Clean(absOutput)
	}

	if absPath == absOutput {
		return true
	}
	// 检查是否为分片文件，例如 output.tar.gz.part1
	if strings.HasPrefix(absPath, absOutput+".part") {
		return true
	}
	return false
}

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
	// 如果是分片模式，实际文件带有 .part1 后缀，我们检查第一个分片
	checkFile := outputFile
	if strings.HasSuffix(outputFile, " (and more)") {
		checkFile = strings.TrimSuffix(outputFile, " (and more)")
	}

	fileInfo, err := os.Stat(checkFile)
	if err != nil {
		return 0, fmt.Errorf("output file does not exist: %w", err)
	}

	if fileInfo.Size() == 0 {
		return 0, fmt.Errorf("output file is empty")
	}

	return fileInfo.Size(), nil
}
