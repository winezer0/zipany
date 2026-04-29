package archiver

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"github.com/schollz/progressbar/v3"
	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/progress"
	"github.com/winezer0/xutils/utils"
	"io"
	"os"
	"path/filepath"
)

// CreateTarGz 创建 tar.gz 压缩包
// sourceDir: 源目录路径
// outputFile: 输出文件路径
// fileFilter: 文件过滤器
// skipEmptyDirs: 是否跳过空目录
func CreateTarGz(runCfg *PackConfig) (*PackResult, error) {
	fileFilter := NewFileFilter(runCfg)
	outputFile := runCfg.OutputFile
	sourcePath := runCfg.SourcePath

	// 确保输出目录存在
	if err := utils.EnsureDir(outputFile, true); err != nil {
		return nil, fmt.Errorf("create the output dir error: %w", err)
	}

	// 检查源路径是文件还是目录
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("source path does not exist: %w", err)
	}
	// 打包的是目录路径
	isDir := sourceInfo.IsDir()
	// 分片模式
	isFragmentMode := runCfg.SplitSize > 0

	// 使用支持分片的写入器
	var outFile io.WriteCloser
	if isFragmentMode {
		splitWriter, err := NewSplitWriter(outputFile, runCfg.SplitSize)
		if err != nil {
			return nil, fmt.Errorf("failed to create the fragmented output file: %w", err)
		}
		outFile = splitWriter
	} else {
		file, err := os.Create(outputFile)
		if err != nil {
			return nil, fmt.Errorf("failed to create the output file: %w", err)
		}
		outFile = file
	}
	defer outFile.Close()

	// 创建 gzip writer
	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()

	// 创建 tar writer
	tarWriter := tar.NewWriter(gzWriter)
	defer tarWriter.Close()

	result := &PackResult{
		OutputFile: outputFile,
	}

	var bar *progressbar.ProgressBar

	// 统计文件总数以显示进度
	totalCount := int64(0)
	if runCfg.ShowProgress && isDir {
		totalCount = fileFilter.CountFiles(sourcePath)
	}

	if runCfg.ShowProgress {
		if isDir && totalCount > 0 {
			bar = progress.NewProcessBar(totalCount, "Packaging...")
		} else if isDir {
			bar = progress.NewSpinner("Packaging...")
		} else {
			bar = progress.NewByteProgressBar(sourceInfo.Size(), "Packaging...")
		}
		defer func() {
			if bar != nil {
				bar.Finish()
			}
		}()
	}

	if isDir {
		// 处理目录
		err = processDirectory(runCfg, sourcePath, tarWriter, fileFilter, result, bar, totalCount > 0)
	} else {
		// 处理单个文件
		err = processSingleFile(runCfg, sourcePath, tarWriter, result, bar, false)
	}

	if err != nil {
		// 清理可能生成的不完整文件
		if isFragmentMode {
			// 清理所有分片 (在实际场景中可能需要记录生成的分片列表来精准清理，这里简化为打印日志或依赖用户手动清理，也可以尝试清理第一个分片)
			os.Remove(outputFile + ".part1")
		} else {
			os.Remove(outputFile)
		}
		return nil, fmt.Errorf("packaging failed: %w", err)
	}

	// 关闭 writers 以刷新缓冲区
	if err := tarWriter.Close(); err != nil {
		return nil, fmt.Errorf("close tar writer error: %w", err)
	}
	if err := gzWriter.Close(); err != nil {
		return nil, fmt.Errorf("close gzip writer error: %w", err)
	}
	if err := outFile.Close(); err != nil {
		return nil, fmt.Errorf("close output file error: %w", err)
	}

	// 获取输出文件大小
	if isFragmentMode {
		// 对于分片情况，FileSize 设为分片总大小或暂时标记为0
		result.FileSize = 0
		result.OutputFile = outputFile + ".part1 (and more)"
	} else {
		fileInfo, err := os.Stat(outputFile)
		if err != nil {
			return nil, fmt.Errorf("obtain the info of the output file error: %w", err)
		}
		result.FileSize = fileInfo.Size()
	}

	return result, nil
}

// processDirectory 处理目录压缩
func processDirectory(runCfg *PackConfig, sourcePath string, tarWriter *tar.Writer, fileFilter *FileFilter, result *PackResult, bar *progressbar.ProgressBar, isSpinner bool) error {
	return filepath.Walk(sourcePath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			if runCfg.IgnoreErrors {
				logging.Warnf("Skip path due to error: %s, error: %v", path, walkErr)
				result.SkipCount++
				return nil
			}
			return walkErr
		}

		// 跳过输出文件本身，避免把正在生成的压缩包打包进去
		// 使用完整路径 path 进行比较，而不是 info.Name()
		if !info.IsDir() && isOutputFile(path, runCfg.OutputFile) {
			return nil
		}

		// 计算相对路径
		relPath, err := filepath.Rel(sourcePath, path)
		if err != nil {
			return fmt.Errorf("failed to calculate the relative path: %w", err)
		}

		// 检查是否应该包含此文件/目录
		// 根目录不能被过滤，否则会导致整个打包过程被跳过
		if relPath != "." && !fileFilter.ShouldInclude(info) {
			// 如果是目录且不包含，则跳过整个子树
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// 处理软链接
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}

		// 跳过根目录本身
		if relPath == "." {
			return nil
		}

		// 使用正斜杠（跨平台兼容）
		relPath = filepath.ToSlash(relPath)

		if info.IsDir() {
			// 检查目录是否为空（仅当启用 skipEmptyDirs 时）
			if runCfg.SkipEmptyDirs {
				isEmpty, err := isDirEmpty(path)
				if err != nil {
					return fmt.Errorf("failed to check if the directory is empty: %w", err)
				}
				if isEmpty {
					return filepath.SkipDir
				}
			}

			// 添加目录条目
			header := &tar.Header{
				Name:     relPath + "/",
				Mode:     0755,
				Typeflag: tar.TypeDir,
			}
			if err := tarWriter.WriteHeader(header); err != nil {
				return fmt.Errorf("failed to write to the directory header: %w", err)
			}
			result.DirCount++
			if bar != nil && isSpinner {
				bar.Add(1)
			}
			return nil
		}

		// 添加文件条目
		if err := addFileToTar(tarWriter, path, relPath, info, bar, isSpinner); err != nil {
			if runCfg.IgnoreErrors {
				// 在终端输出警告并跳过，而不是中断整个打包过程
				logging.Warnf("Skip file: %s, error: %v", path, err)
				result.SkipCount++
				return nil
			}
			return err
		}
		result.FileCount++
		return nil
	})
}

// processSingleFile 处理单个文件压缩
func processSingleFile(runCfg *PackConfig, filePath string, tarWriter *tar.Writer, result *PackResult, bar *progressbar.ProgressBar, isSpinner bool) error {
	info, err := os.Stat(filePath)
	if err != nil {
		if runCfg.IgnoreErrors {
			logging.Warnf("Skip single file: %s, error: %v", filePath, err)
			result.SkipCount++
			return nil
		}
		return err
	}

	// 使用文件名作为相对路径
	relPath := filepath.Base(filePath)
	relPath = filepath.ToSlash(relPath)

	// 添加文件条目
	if err := addFileToTar(tarWriter, filePath, relPath, info, bar, isSpinner); err != nil {
		if runCfg.IgnoreErrors {
			logging.Warnf("Skip single file: %s, error: %v", filePath, err)
			result.SkipCount++
			return nil
		}
		return err
	}
	result.FileCount++

	return nil
}

// addFileToTar 将单个文件添加到 tar 归档
func addFileToTar(tarWriter *tar.Writer, filePath, relPath string, info os.FileInfo, bar *progressbar.ProgressBar, isSpinner bool) error {
	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open file error: %w", err)
	}
	defer file.Close()

	// 获取文件权限
	mode := int64(info.Mode().Perm())
	if mode == 0 {
		mode = 0644
	}

	// 创建 tar header
	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return fmt.Errorf("create the file header error: %w", err)
	}

	// 使用相对路径
	header.Name = relPath

	// 写入 header
	if err := tarWriter.WriteHeader(header); err != nil {
		return fmt.Errorf("write the file header error: %w", err)
	}

	// 写入文件内容
	// 使用 io.CopyN 限制写入字节数不超过 header.Size，防止文件在打包时被追加导致 write too long 错误
	if bar != nil && !isSpinner {
		// 如果是字节进度条，使用 io.CopyN 并更新进度
		writer := io.MultiWriter(tarWriter, bar)
		if _, err := io.CopyN(writer, file, header.Size); err != nil && err != io.EOF {
			return fmt.Errorf("write the file content error: %w", err)
		}
	} else {
		// 普通写入
		if _, err := io.CopyN(tarWriter, file, header.Size); err != nil && err != io.EOF {
			return fmt.Errorf("write the file content error: %w", err)
		}
		// 如果是 spinner，增加计数
		if bar != nil && isSpinner {
			bar.Add(1)
		}
	}

	return nil
}
