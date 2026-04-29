package archiver

import (
	"path/filepath"
	"testing"
)

// TestVerifyOutput 测试输出文件验证
func TestVerifyOutput(t *testing.T) {
	// 创建临时测试文件
	testFile := filepath.Join(t.TempDir(), "test.tar.gz")
	createTestFile(t, testFile, "test content")

	// 验证文件
	size, err := VerifyOutput(testFile)
	if err != nil {
		t.Fatalf("验证输出文件失败: %v", err)
	}

	if size == 0 {
		t.Error("文件大小不应为0")
	}
}

// TestVerifyOutput_NonExistent 测试不存在的文件
func TestVerifyOutput_NonExistent(t *testing.T) {
	_, err := VerifyOutput("nonexistent.tar.gz")
	if err == nil {
		t.Error("不存在的文件应该返回错误")
	}
}
