package archiver

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSplitWriter(t *testing.T) {
	tempDir := t.TempDir()
	basePath := filepath.Join(tempDir, "test_split")

	// 测试 1: SplitSize = 10，写入 25 字节，期望生成 3 个文件 (10, 10, 5)
	splitSize := int64(10)
	sw, err := NewSplitWriter(basePath, splitSize)
	if err != nil {
		t.Fatalf("Failed to create SplitWriter: %v", err)
	}

	data := bytes.Repeat([]byte("A"), 25)
	n, err := sw.Write(data)
	if err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	if n != len(data) {
		t.Errorf("Expected to write %d bytes, wrote %d", len(data), n)
	}

	if err := sw.Close(); err != nil {
		t.Fatalf("Failed to close SplitWriter: %v", err)
	}

	// 验证文件生成
	expectedFiles := []struct {
		suffix string
		size   int64
	}{
		{".part1", 10},
		{".part2", 10},
		{".part3", 5},
	}

	for _, ef := range expectedFiles {
		info, err := os.Stat(basePath + ef.suffix)
		if err != nil {
			t.Errorf("Expected file %s does not exist: %v", ef.suffix, err)
			continue
		}
		if info.Size() != ef.size {
			t.Errorf("Expected file %s to have size %d, got %d", ef.suffix, ef.size, info.Size())
		}
	}
}

func TestSplitWriter_NoSplit(t *testing.T) {
	tempDir := t.TempDir()
	basePath := filepath.Join(tempDir, "test_no_split")

	// 测试 2: SplitSize = 0，不分片
	sw, err := NewSplitWriter(basePath, 0)
	if err != nil {
		t.Fatalf("Failed to create SplitWriter: %v", err)
	}

	data := bytes.Repeat([]byte("B"), 25)
	sw.Write(data)
	sw.Close()

	info, err := os.Stat(basePath)
	if err != nil {
		t.Fatalf("Expected file %s does not exist", basePath)
	}
	if info.Size() != 25 {
		t.Errorf("Expected size 25, got %d", info.Size())
	}
}
