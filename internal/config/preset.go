package config

// PresetConfig 预设配置结构
type PresetConfig struct {
	// Description 预设描述
	Description string `yaml:"description" json:"description"`
	// StoredExt 白名单：需要保留的文件扩展名
	StoredExt []string `yaml:"stored_ext" json:"storedExt"`
	// IgnoreExt 黑名单：需要忽略的文件扩展名
	IgnoreExt []string `yaml:"ignore_ext" json:"ignoreExt"`
	// IgnoreDir 黑名单：需要忽略的目录名称
	IgnoreDir []string `yaml:"ignore_dir" json:"ignoreDir"`
}

// NewPresetConfig  带参数的构造函数
func NewPresetConfig(description string, storedExt, ignoreExt, ignoreDir []string) *PresetConfig {
	return &PresetConfig{
		Description: description,
		StoredExt:   copyStrSlice(storedExt),
		IgnoreExt:   copyStrSlice(ignoreExt),
		IgnoreDir:   copyStrSlice(ignoreDir),
	}
}

// copyStrSlice safely copies a string slice, handling nil case.
func copyStrSlice(src []string) []string {
	if src == nil {
		return []string{}
	}
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}
