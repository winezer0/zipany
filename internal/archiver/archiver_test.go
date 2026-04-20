package archiver

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestCreateTarGz 测试创建tar.gz压缩包
func TestCreateTarGz(t *testing.T) {
	// 创建临时测试目录
	testDir := t.TempDir()

	// 创建测试文件
	createTestFile(t, filepath.Join(testDir, "file1.txt"), "hello world")
	createTestFile(t, filepath.Join(testDir, "file2.php"), "<?php echo 'test'; ?>")
	createSubDir(t, testDir, "subdir")
	createTestFile(t, filepath.Join(testDir, "subdir", "file3.js"), "console.log('test')")

	// 创建输出文件路径
	outputFile := filepath.Join(t.TempDir(), "output.tar.gz")

	// 创建过滤器（无过滤）
	cfg, _ := NewPackConfigSimple(testDir, outputFile, false)
	// 执行打包
	result, err := CreateTarGz(cfg)
	if err != nil {
		t.Fatalf("创建压缩包失败: %v", err)
	}

	// 验证结果
	if result.OutputFile != outputFile {
		t.Errorf("输出文件路径错误: %s", result.OutputFile)
	}

	if result.FileSize == 0 {
		t.Error("输出文件大小应为0")
	}

	if result.FileCount != 3 {
		t.Errorf("文件数量错误: 期望 3, 实际 %d", result.FileCount)
	}

	if result.DirCount != 1 {
		t.Errorf("目录数量错误: 期望 1, 实际 %d", result.DirCount)
	}

	// 验证输出文件存在
	if _, err := os.Stat(outputFile); err != nil {
		t.Errorf("输出文件不存在: %v", err)
	}
}

// TestCreateTarGz_WithFilter 测试带过滤的打包
func TestCreateTarGz_WithFilter(t *testing.T) {
	// 创建临时测试目录
	testDir := t.TempDir()

	// 创建测试文件
	createTestFile(t, filepath.Join(testDir, "file1.php"), "<?php ?>")
	createTestFile(t, filepath.Join(testDir, "file2.jpg"), "fake image")
	createTestFile(t, filepath.Join(testDir, "file3.tpl"), "<html></html>")

	// 创建输出文件路径
	outputFile := filepath.Join(t.TempDir(), "output.tar.gz")

	// 创建带白名单的过滤器
	cfg := &PackConfig{
		SourcePath:    testDir,
		OutputFile:    outputFile,
		StoredExt:     []string{"php", "tpl"},
		SkipEmptyDirs: true,
		WhiteListMode: true,
	}
	// 执行打包
	result, err := CreateTarGz(cfg)
	if err != nil {
		t.Fatalf("创建压缩包失败: %v", err)
	}

	// 白名单只保留.php和.tpl文件
	if result.FileCount != 2 {
		t.Errorf("过滤后文件数量错误: 期望 2, 实际 %d", result.FileCount)
	}
}

// TestCreateTarGz_EmptyDir 测试空目录跳过
func TestCreateTarGz_EmptyDir(t *testing.T) {
	// 创建临时测试目录
	testDir := t.TempDir()

	// 创建空目录
	os.MkdirAll(filepath.Join(testDir, "emptydir"), 0755)
	createTestFile(t, filepath.Join(testDir, "file.txt"), "content")

	// 创建输出文件路径
	outputFile := filepath.Join(t.TempDir(), "output.tar.gz")
	cfg := &PackConfig{
		SourcePath:    testDir,
		OutputFile:    outputFile,
		SkipEmptyDirs: true,
	}

	// 执行打包（跳过空目录）
	result, err := CreateTarGz(cfg)
	if err != nil {
		t.Fatalf("创建压缩包失败: %v", err)
	}

	// 空目录不应该被打包
	if result.DirCount != 0 {
		t.Errorf("空目录应该被跳过: 期望 0, 实际 %d", result.DirCount)
	}
}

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

// TestCreateTarGz_ExtractAndVerify 测试打包后解压验证
func TestCreateTarGz_ExtractAndVerify(t *testing.T) {
	// 创建临时测试目录
	testDir := t.TempDir()

	// 创建测试文件
	createTestFile(t, filepath.Join(testDir, "file1.txt"), "content1")
	createTestFile(t, filepath.Join(testDir, "file2.php"), "<?php ?>")

	// 创建输出文件路径
	outputFile := filepath.Join(t.TempDir(), "output.tar.gz")

	cfg, _ := NewPackConfigSimple(testDir, outputFile, false)

	// 执行打包
	_, err := CreateTarGz(cfg)
	if err != nil {
		t.Fatalf("创建压缩包失败: %v", err)
	}

	// 解压验证
	extractDir := t.TempDir()
	err = extractTarGz(outputFile, extractDir)
	if err != nil {
		t.Fatalf("解压失败: %v", err)
	}

	// 验证解压后的文件
	file1Path := filepath.Join(extractDir, "file1.txt")
	if _, err := os.Stat(file1Path); err != nil {
		t.Errorf("解压后file1.txt不存在: %v", err)
	}

	file2Path := filepath.Join(extractDir, "file2.php")
	if _, err := os.Stat(file2Path); err != nil {
		t.Errorf("解压后file2.php不存在: %v", err)
	}
}

// 辅助函数：创建测试文件
func createTestFile(t *testing.T, path string, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}
}

// 辅助函数：创建子目录
func createSubDir(t *testing.T, parentDir string, dirName string) {
	t.Helper()
	err := os.MkdirAll(filepath.Join(parentDir, dirName), 0755)
	if err != nil {
		t.Fatalf("创建子目录失败: %v", err)
	}
}

// extractTarGz 解压tar.gz文件（仅用于测试）
func extractTarGz(gzipPath string, destDir string) error {
	file, err := os.Open(gzipPath)
	if err != nil {
		return err
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gzReader.Close()

	tarReader := tar.NewReader(gzReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		targetPath := filepath.Join(destDir, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			outFile, err := os.Create(targetPath)
			if err != nil {
				return err
			}
			if _, err := io.Copy(outFile, tarReader); err != nil {
				outFile.Close()
				return err
			}
			outFile.Close()
		}
	}

	return nil
}
