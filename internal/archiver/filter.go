package archiver

import (
	"os"
	"path/filepath"
	"strings"
)

// FileFilter 文件过滤器
type FileFilter struct {
	// storedExt 白名单：只保留这些扩展名的文件（为空表示不过滤）
	storedExt map[string]bool
	// ignoreExt 黑名单：忽略这些扩展名的文件
	ignoreExt map[string]bool
	// ignoreDir 黑名单：忽略这些目录
	ignoreDir map[string]bool
	// useWhitelist 是否使用白名单模式
	useWhitelist bool
}

// NewFileFilter 创建文件过滤器
func NewFileFilter(cfg *PackConfig) *FileFilter {
	filter := &FileFilter{
		storedExt:    make(map[string]bool),
		ignoreExt:    make(map[string]bool),
		ignoreDir:    make(map[string]bool),
		useWhitelist: false,
	}

	// 判断是否启用白名单模式
	filter.useWhitelist = cfg.WhiteListMode

	// 应用配置中的规则
	for _, ext := range cfg.StoredExt {
		filter.storedExt[strings.ToLower(ext)] = true
	}
	for _, ext := range cfg.IgnoreExt {
		filter.ignoreExt[strings.ToLower(ext)] = true
	}
	for _, dir := range cfg.IgnoreDir {
		filter.ignoreDir[strings.ToLower(dir)] = true
	}
	return filter
}

// ShouldInclude 判断是否应该包含该文件/目录
// 返回 true 表示包含，false 表示排除
func (f *FileFilter) ShouldInclude(info os.FileInfo) bool {
	name := info.Name()

	// 跳过软链接
	if info.Mode()&os.ModeSymlink != 0 {
		return false
	}

	// 处理目录
	if info.IsDir() {
		// 检查是否在忽略目录列表中
		dirName := strings.ToLower(name)
		if f.ignoreDir[dirName] {
			return false
		}
		return true
	}

	// 处理文件
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")

	if f.useWhitelist {
		// 白名单模式：只保留 storedExt 中的文件
		return f.storedExt[ext]
	} else {
		// 黑名单模式：排除 ignoreExt 中的文件
		return !f.ignoreExt[ext]
	}
}

// CountFiles 统计需要处理的文件和目录总数
func (f *FileFilter) CountFiles(sourcePath string) int64 {
	var count int64

	filepath.Walk(sourcePath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relPath, err := filepath.Rel(sourcePath, path)
		if err != nil {
			return nil
		}

		// 根目录不能被过滤
		if relPath != "." && !f.ShouldInclude(info) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}

		if relPath == "." {
			return nil
		}

		count++
		return nil
	})

	return count
}
