package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadConfig 测试加载配置文件
func TestLoadConfig(t *testing.T) {
	// 创建临时配置文件
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "test_config.yaml")

	configContent := `
presets:
  php:
    description: "PHP预设"
    stored_ext:
      - php
      - tpl
    ignore_ext:
      - jpg
      - png
    ignore_dir:
      - ".cache"
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("创建测试配置文件失败: %v", err)
	}

	// 加载配置
	fileConfig, err := LoadConfig(configPath, "")
	if err != nil {
		t.Fatalf("加载配置文件失败: %v", err)
	}

	// 验证预设
	phpPreset, exists := fileConfig.Presets["php"]
	if !exists {
		t.Fatal("php预设不存在")
	}

	if phpPreset.Description != "PHP预设" {
		t.Errorf("php预设描述错误: %s", phpPreset.Description)
	}

	if len(phpPreset.StoredExt) != 2 {
		t.Errorf("php预设stored_ext数量错误: 期望2, 实际%d", len(phpPreset.StoredExt))
	}
}

// TestGenerateDefaultConfig 测试生成默认配置文件
func TestGenerateDefaultConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.yaml")

	err := GenDefaultConfig(configPath)
	if err != nil {
		t.Fatalf("生成默认配置文件失败: %v", err)
	}

	// 验证文件是否存在
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("生成的配置文件不存在: %v", err)
	}

	// 验证生成的配置文件可以正常加载
	fileConfig, err := LoadConfig(configPath, "")
	if err != nil {
		t.Fatalf("加载生成的配置文件失败: %v", err)
	}

	// 验证预设存在
	if _, exists := fileConfig.Presets["php"]; !exists {
		t.Error("生成的配置文件中php预设不存在")
	}
}
