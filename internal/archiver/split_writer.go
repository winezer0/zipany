package archiver

import (
	"fmt"
	"os"
)

// SplitWriter 实现了一个支持自动分片的 io.Writer
// 当写入的数据量超过 SplitSize 时，会自动关闭当前文件并创建新的分片文件
type SplitWriter struct {
	basePath    string
	splitSize   int64
	currentSize int64
	partIndex   int
	currentFile *os.File
}

// NewSplitWriter 创建一个新的 SplitWriter
func NewSplitWriter(basePath string, splitSize int64) (*SplitWriter, error) {
	sw := &SplitWriter{
		basePath:  basePath,
		splitSize: splitSize,
		partIndex: 1, // 从 1 开始编号，例如：.part1
	}
	
	if err := sw.openNextFile(); err != nil {
		return nil, err
	}
	return sw, nil
}

// openNextFile 打开下一个分片文件
func (sw *SplitWriter) openNextFile() error {
	if sw.currentFile != nil {
		if err := sw.currentFile.Close(); err != nil {
			return fmt.Errorf("close previous part file error: %w", err)
		}
	}

	var filename string
	if sw.splitSize > 0 {
		filename = fmt.Sprintf("%s.part%d", sw.basePath, sw.partIndex)
		sw.partIndex++
	} else {
		filename = sw.basePath // 不分片，使用原文件名
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create part file error: %w", err)
	}

	sw.currentFile = file
	sw.currentSize = 0
	return nil
}

// Write 实现 io.Writer 接口
func (sw *SplitWriter) Write(p []byte) (n int, err error) {
	if sw.currentFile == nil {
		return 0, fmt.Errorf("no open file to write")
	}

	// 如果不分片，直接写入
	if sw.splitSize <= 0 {
		return sw.currentFile.Write(p)
	}

	var written int
	for len(p) > 0 {
		spaceLeft := sw.splitSize - sw.currentSize

		// 如果当前分片已满，打开下一个分片
		if spaceLeft <= 0 {
			if err := sw.openNextFile(); err != nil {
				return written, err
			}
			spaceLeft = sw.splitSize
		}

		toWrite := int64(len(p))
		if toWrite > spaceLeft {
			toWrite = spaceLeft
		}

		n, err := sw.currentFile.Write(p[:toWrite])
		written += n
		sw.currentSize += int64(n)
		p = p[n:]

		if err != nil {
			return written, err
		}
	}

	return written, nil
}

// Close 关闭当前文件
func (sw *SplitWriter) Close() error {
	if sw.currentFile != nil {
		err := sw.currentFile.Close()
		sw.currentFile = nil
		return err
	}
	return nil
}
