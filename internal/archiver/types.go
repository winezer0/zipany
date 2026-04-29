package archiver

import (
	"fmt"
	"os"
	"path/filepath"
)

// PackConfig 应用程序配置
type PackConfig struct {
	// SourcePath 源路径（可以是目录或文件）
	SourcePath string
	// OutputFile 输出压缩包路径
	OutputFile string
	// SkipEmptyDirs 是否跳过空目录
	SkipEmptyDirs bool
	// IgnoreErrors 是否跳过读取错误的目录/文件
	IgnoreErrors bool
	// WhiteListMode 白名单模式（使用StoredExt）
	WhiteListMode bool
	// 过滤规则（从配置文件或预设加载）
	StoredExt []string
	IgnoreExt []string
	IgnoreDir []string
	// ShowProgress 是否显示进度条
	ShowProgress bool
	// SplitSize 分片大小，单位字节，0表示不分片
	SplitSize int64
}

// NewDefaultPackConfig 创建默认应用配置（不依赖配置文件）
func NewDefaultPackConfig() *PackConfig {
	return &PackConfig{
		SkipEmptyDirs: true,
		ShowProgress:  true,
	}
}

// NewPackConfigSimple 简单的构造函数
func NewPackConfigSimple(sourcePath, outputFile string, whiteListMode bool) (*PackConfig, error) {
	// 规范化路径
	sourcePath = filepath.Clean(sourcePath)
	outputFile = filepath.Clean(outputFile)

	// 检查源路径是否存在
	_, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("source path does not exist: %w", err)
	}

	return &PackConfig{
		SourcePath:    sourcePath,
		OutputFile:    outputFile,
		SkipEmptyDirs: true,
		WhiteListMode: whiteListMode,
		ShowProgress:  true,
	}, nil
}

// NewPackConfig 简单的构造函数
func NewPackConfig(sourcePath, outputFile string, skipEmptyDirs, enWhite, ignoreErrors, noBar bool, splitMB int, storedExt, ignoreExt, ignoreDir []string) (*PackConfig, error) {
	// 规范化路径
	sourcePath = filepath.Clean(sourcePath)
	outputFile = filepath.Clean(outputFile)

	// 检查源路径是否存在
	_, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("source path does not exist: %w", err)
	}

	var splitSize int64
	if splitMB > 0 {
		splitSize = int64(splitMB) * 1024 * 1024
	}

	return &PackConfig{
		SourcePath:    sourcePath,
		OutputFile:    outputFile,
		SkipEmptyDirs: skipEmptyDirs,
		WhiteListMode: enWhite,
		IgnoreErrors:  ignoreErrors,
		StoredExt:     storedExt,
		IgnoreExt:     ignoreExt,
		IgnoreDir:     ignoreDir,
		ShowProgress:  !noBar,
		SplitSize:     splitSize,
	}, nil
}

// PackResult 打包结果
type PackResult struct {
	// OutputFile 输出文件路径
	OutputFile string
	// FileSize 文件大小（字节）
	FileSize int64
	// FileCount 打包的文件数量
	FileCount int
	// DirCount 打包的目录数量
	DirCount int
	// SkipCount 跳过或失败的文件数量
	SkipCount int
}
