package archiver

import (
	"os"
	"testing"
	"time"
)

// TestNewFileFilter 测试创建文件过滤器
func TestNewFileFilter(t *testing.T) {
	cfg := NewDefaultPackConfig()
	filter := NewFileFilter(cfg)

	if filter == nil {
		t.Fatal("过滤器不应为nil")
	}
}

// TestShouldInclude_WhitelistMode 测试白名单模式
func TestShouldInclude_WhitelistMode(t *testing.T) {
	cfg := &PackConfig{
		StoredExt:     []string{"php", "tpl", "vue"},
		SkipEmptyDirs: true,
		WhiteListMode: true,
	}
	filter := NewFileFilter(cfg)

	// 创建临时 fileInfo 用于测试
	fileInfo := &mockFileInfo{isDir: false, name: "test.php", mode: 0644}

	// 白名单内的扩展名应该被包含
	if !filter.ShouldInclude(fileInfo) {
		t.Error(".php 文件应该在白名单中被包含")
	}

	fileInfo.name = "test.tpl"
	if !filter.ShouldInclude(fileInfo) {
		t.Error(".tpl 文件应该在白名单中被包含")
	}

	fileInfo.name = "test.vue"
	if !filter.ShouldInclude(fileInfo) {
		t.Error(".vue 文件应该在白名单中被包含")
	}

	// 白名单外的扩展名应该被排除
	fileInfo.name = "test.js"
	if filter.ShouldInclude(fileInfo) {
		t.Error(".js 文件不在白名单中应该被排除")
	}

	fileInfo.name = "test.jpg"
	if filter.ShouldInclude(fileInfo) {
		t.Error(".jpg 文件在白名单外应该被排除")
	}
}

// TestShouldInclude_BlacklistMode 测试黑名单模式
func TestShouldInclude_BlacklistMode(t *testing.T) {
	cfg := &PackConfig{
		IgnoreExt:     []string{"jpg", "png", "gif"},
		IgnoreDir:     []string{".cache", "tmp"},
		SkipEmptyDirs: true,
	}
	filter := NewFileFilter(cfg)

	// 黑名单内的扩展名应该被排除
	fileInfo := &mockFileInfo{isDir: false, name: "test.jpg", mode: 0644}
	if filter.ShouldInclude(fileInfo) {
		t.Error(".jpg 文件应该在黑名单中被排除")
	}

	fileInfo.name = "test.png"
	if filter.ShouldInclude(fileInfo) {
		t.Error(".png 文件应该在黑名单中被排除")
	}

	// 黑名单外的扩展名应该被包含
	fileInfo.name = "test.php"
	if !filter.ShouldInclude(fileInfo) {
		t.Error(".php 文件不在黑名单中应该被包含")
	}

	fileInfo.name = "test.js"
	if !filter.ShouldInclude(fileInfo) {
		t.Error(".js 文件不在黑名单中应该被包含")
	}
}

// TestShouldInclude_Directories 测试目录过滤
func TestShouldInclude_Directories(t *testing.T) {
	cfg := &PackConfig{
		IgnoreDir:     []string{".cache", "temp", "node_modules"},
		SkipEmptyDirs: true,
	}
	filter := NewFileFilter(cfg)

	// 测试普通目录
	dirInfo := &mockFileInfo{isDir: true, name: "src", mode: 0755}
	if !filter.ShouldInclude(dirInfo) {
		t.Error("普通目录应该被包含")
	}

	// 测试忽略目录
	dirInfo.name = ".cache"
	if filter.ShouldInclude(dirInfo) {
		t.Error(".cache 目录应该在黑名单中被排除")
	}

	dirInfo.name = "temp"
	if filter.ShouldInclude(dirInfo) {
		t.Error("temp 目录应该在黑名单中被排除")
	}

	dirInfo.name = "node_modules"
	if filter.ShouldInclude(dirInfo) {
		t.Error("node_modules 目录应该在黑名单中被排除")
	}
}

// TestShouldInclude_Symlinks 测试软链接跳过
func TestShouldInclude_Symlinks(t *testing.T) {
	cfg := &PackConfig{
		SkipEmptyDirs: true,
	}
	filter := NewFileFilter(cfg)

	// 模拟软链接
	symlinkInfo := &mockFileInfo{isDir: false, name: "link.php", mode: os.ModeSymlink | 0777}
	if filter.ShouldInclude(symlinkInfo) {
		t.Error("软链接应该被排除")
	}
}

// TestShouldInclude_CaseInsensitive 测试大小写不敏感
func TestShouldInclude_CaseInsensitive(t *testing.T) {
	cfg := &PackConfig{
		IgnoreExt:     []string{"jpg", "png"},
		SkipEmptyDirs: true,
	}
	filter := NewFileFilter(cfg)

	// 测试小写扩展名
	fileInfo := &mockFileInfo{isDir: false, name: "test.jpg", mode: 0644}
	if filter.ShouldInclude(fileInfo) {
		t.Error("扩展名匹配应该大小写不敏感")
	}

	// 测试大写扩展名
	fileInfo.name = "test.JPG"
	if filter.ShouldInclude(fileInfo) {
		t.Error("扩展名匹配应该大小写不敏感")
	}
}

// mockFileInfo 模拟 os.FileInfo 用于测试
type mockFileInfo struct {
	name  string
	isDir bool
	mode  os.FileMode
}

func (m *mockFileInfo) Name() string       { return m.name }
func (m *mockFileInfo) Size() int64        { return 0 }
func (m *mockFileInfo) Mode() os.FileMode  { return m.mode }
func (m *mockFileInfo) ModTime() time.Time { return time.Now() }
func (m *mockFileInfo) IsDir() bool        { return m.isDir }
func (m *mockFileInfo) Sys() interface{}   { return nil }
