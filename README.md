# zipany

一个基于 Go 语言的跨平台目录打包压缩工具，支持 tar.gz 格式，提供灵活的文件过滤规则和预设配置。

## 特性

- ✅ **跨平台支持** - Windows、Linux、macOS 全平台兼容
- ✅ **tar.gz 格式** - 通用格式，解压速度快，兼容性好
- ✅ **配置文件管理** - YAML 配置文件，支持黑白名单过滤规则
- ✅ **预设配置** - 内置 PHP 项目打包预设，支持自定义预设
- ✅ **安全保护** - 自动跳过软链接，防止路径穿越攻击
- ✅ **智能过滤** - 支持按文件扩展名、目录名过滤
- ✅ **空目录跳过** - 自动跳过无用的空目录
- ✅ **结果校验** - 打包完成后自动校验文件并输出统计信息

## 安装

### 从源码编译

```bash
git clone https://github.com/zipany/zipany.git
cd zipany
go build -o zipany .
```

### 下载预编译二进制

从 [Releases](https://github.com/zipany/zipany/releases) 页面下载对应平台的二进制文件。

## 快速开始

### 基本用法

```bash
# 打包目录（使用默认配置）
zipany -s ./project -o ./project.tar.gz

# 使用配置文件
zipany -s ./project -o ./project.tar.gz -c config.yaml

# 使用 PHP 预设
zipany -s ./project -o ./project.tar.gz -p php
```

### 生成默认配置文件

```bash
zipany --init-config
```

这将生成一个 `config.yaml` 配置文件，包含默认过滤规则和预设配置。

## 命令行参数

| 参数 | 简写 | 说明 |
|------|------|------|
| `--source` | `-s` | 源目录路径（必需） |
| `--output` | `-o` | 输出压缩包路径（必需） |
| `--config` | `-c` | 配置文件路径 |
| `--preset` | `-p` | 使用预设配置（如：php） |
| `--init-config` | | 生成默认配置文件 |
| `--no-skip-symlinks` | | 不跳过软链接（默认跳过） |
| `--no-skip-empty-dirs` | | 不跳过空目录（默认跳过） |

## 配置文件

### 配置文件结构

```yaml
# 默认过滤规则（未指定预设时使用）
default_rules:
  # 白名单：只保留这些扩展名的文件（如果为空则不使用白名单模式）
  stored_ext: []
  
  # 黑名单：忽略这些扩展名的文件
  ignore_ext:
    - jpg
    - jpeg
    - png
    - mp3
    - mp4
    - zip
    
  # 黑名单：忽略这些目录
  ignore_dir:
    - ".cache"
    - "tmp"
    - "node_modules"

# 预设配置集合
presets:
  php:
    description: "常见的 PHP 保存方案"
    stored_ext:
      - php
      - tpl
      - vue
    ignore_ext:
      - jpg
      - png
      - mp3
      - mp4
    ignore_dir:
      - ".cache"
      - "tmp"
      - "node_modules"
      - "vendor"
```

### 配置说明

#### 白名单模式 (`stored_ext`)

- 当 `stored_ext` 不为空时，启用白名单模式
- 只保留指定扩展名的文件
- 其他所有文件都会被排除

#### 黑名单模式 (`ignore_ext`, `ignore_dir`)

- 当 `stored_ext` 为空时，使用黑名单模式
- 排除 `ignore_ext` 中指定的文件扩展名
- 排除 `ignore_dir` 中指定的目录名
- 其他文件和目录都会被包含

### 预设配置

程序内置了 `php` 预设，适用于 PHP 项目打包：

- **保留文件**: `.php`, `.tpl`, `.vue`
- **忽略文件**: 图片 (jpg, jpeg, png, bmp, gif, webp)、音视频 (mp3, mp4, avi, mov, wmv)、压缩包 (zip, rar, 7z)
- **忽略目录**: `.cache`, `.temp`, `tmp`, `temp`, `.git`, `node_modules`, `vendor`

## 使用示例

### 示例 1: 打包 PHP 项目

```bash
# 使用 PHP 预设打包
zipany -s /var/www/myapp -o /backup/myapp.tar.gz -p php
```

输出：
```
使用配置文件：config.yaml
源目录：/var/www/myapp
输出文件：/backup/myapp.tar.gz
使用预设：php
过滤规则已启用
开始打包...

打包完成!
  输出文件：/backup/myapp.tar.gz
  文件大小：2.35 MB
  文件数量：156
  目录数量：23
```

### 示例 2: 使用自定义配置文件

```bash
# 生成配置文件
zipany --init-config

# 编辑 config.yaml，添加自定义规则

# 使用自定义配置打包
zipany -s ./src -o ./output.tar.gz -c myconfig.yaml
```

### 示例 3: 打包时跳过空目录

```bash
# 默认跳过空目录
zipany -s ./project -o ./project.tar.gz

# 包含空目录
zipany -s ./project -o ./project.tar.gz --no-skip-empty-dirs
```

## 项目结构

```
zipany/
├── cmd/                    # 命令行参数解析
│   └── flags.go
├── config/                 # 配置管理
│   ├── config.go
│   └── config_test.go
├── archiver/               # 压缩核心逻辑
│   ├── archiver.go
│   └── archiver_test.go
├── filter/                 # 文件过滤器
│   ├── filter.go
│   └── filter_test.go
├── embeds/                 # 嵌入的资源文件
│   ├── config.yaml
│   └── embeds.go
├── main.go                 # 程序入口
├── config.yaml             # 默认配置文件
└── README.md
```

## 开发

### 运行测试

```bash
go test ./...
```

### 构建发布版本

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o zipany.exe .

# Linux
GOOS=linux GOARCH=amd64 go build -o zipany .

# macOS
GOOS=darwin GOARCH=amd64 go build -o zipany .
```

## 依赖

- [go-flags](https://github.com/jessevdk/go-flags) - 命令行参数解析
- [gopkg.in/yaml.v3](https://github.com/go-yaml/yaml) - YAML 配置文件解析

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 常见问题

### Q: 如何排除特定大小的文件？
A: 当前版本不支持按文件大小过滤，可以通过 Issue 提出此需求。

### Q: 支持 zip 格式吗？
A: 当前仅支持 tar.gz 格式，未来版本可能会添加其他格式支持。

### Q: 配置文件放在哪里？
A: 可以放在当前工作目录，程序会自动查找 `config.yaml`、`zipany.yaml` 或 `.zipany.yaml`。也可以使用 `-c` 参数指定路径。
