package main

import (
	"fmt"
	"zipany/internal/archiver"

	"github.com/winezer0/xutils/logging"
	"github.com/winezer0/xutils/utils"
)

func main() {
	// 打印命令行输入配置
	opts, _ := InitOptionsArgs(1)
	defer logging.Sync()

	fmt.Printf("source directory: %s\n", opts.SourcePath)
	fmt.Printf("output file: %s\n", opts.OutputFile)
	fmt.Printf("preset setting: %s\n", opts.Preset)

	if opts.Preset != "" {
		// 加载配置文件
		preset := initPresetConfig(opts.Preset, opts.ConfigPath)

		// 执行打包
		runCfg, err := archiver.NewPackConfig(
			opts.SourcePath,
			opts.OutputFile,
			opts.SkipEmptyDirs,
			opts.WhiteListMode,
			opts.IgnoreErrors,
			opts.NoBar,
			opts.SplitFile,
			preset.StoredExt,
			preset.IgnoreExt,
			preset.IgnoreDir,
		)
		if err != nil {
			logging.Fatalf("init pack config error: %v", err)
		}

		result, err := archiver.CreateTarGz(runCfg)
		if err != nil {
			logging.Fatalf("run create tar gz error: %v", err)
		}

		// 校验输出文件
		fileSize, err := archiver.VerifyOutput(result.OutputFile)
		if err != nil {
			logging.Fatalf("verify output error: %v\n", err)
		}

		// 输出结果
		fmt.Println("\nPackaging completed!")
		fmt.Printf("  Out  File: %s\n", result.OutputFile)
		fmt.Printf("  File Size: %s\n", utils.FormatFileSize(fileSize))
		fmt.Printf("  File Nums: %d\n", result.FileCount)
		fmt.Printf("  Dirs Nums: %d\n", result.DirCount)
		if result.SkipCount > 0 {
			fmt.Printf("  Skip Nums: %d (check warnings above)\n", result.SkipCount)
		}
	}
}
