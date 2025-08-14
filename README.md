# coding2gitea

一个用Go语言编写的Coding.net到Gitea的迁移工具，参考了 [gitlab2gitea](https://github.com/cornelk/gitlab2gitea) 项目的设计。

## 功能特性

- ✅ 检查Gitea项目是否已存在，如存在则跳过迁移
- ✅ 迁移项目基本信息（名称、描述等）
- ✅ 支持迁移所有分支
- ✅ 支持迁移所有标签
- ✅ 提供详细的迁移指导命令
- ✅ 安全的API调用和错误处理

## 前置要求

- Go 1.21 或更高版本
- Git
- 有效的Coding.net和Gitea访问令牌

### 安装Go

如果您还没有安装Go，请访问 [Go官网](https://golang.org/dl/) 下载并安装适合您操作系统的版本。

## 安装

### 从源码安装

```bash
git clone https://github.com/your-username/coding2gitea.git
cd coding2gitea

# 安装依赖
go mod tidy

# 构建
go build -o coding2gitea

# 或者使用Makefile
make build
```

### 直接安装

```bash
go install github.com/your-username/coding2gitea@latest
```

### 跨平台构建

使用Makefile可以轻松构建不同平台的可执行文件：

```bash
# 构建当前平台
make build

# 构建Windows版本
make build-windows

# 构建Linux版本
make build-linux

# 构建macOS版本
make build-darwin

# 构建所有平台
make build-all
```

## 使用方法

### 快速开始

项目提供了示例脚本来帮助您快速开始：

**Linux/macOS:**
```bash
# 复制并编辑示例脚本
cp example.sh my-migration.sh
# 编辑脚本中的配置
vim my-migration.sh
# 运行迁移
bash my-migration.sh
```

**Windows:**
```cmd
# 复制并编辑示例脚本
copy example.bat my-migration.bat
# 编辑脚本中的配置
notepad my-migration.bat
# 运行迁移
my-migration.bat
```

### 基本用法

```bash
./coding2gitea --codingtoken YOUR_CODING_TOKEN \
  --codingproject team/project \
  --giteaserver https://gitea.example.com \
  --giteatoken YOUR_GITEA_TOKEN
```

### 完整参数示例

```bash
./coding2gitea --codingserver https://coding.net \
  --codingtoken YOUR_CODING_TOKEN \
  --codingproject myteam/myproject \
  --giteaserver https://gitea.example.com \
  --giteatoken YOUR_GITEA_TOKEN \
  --giteaproject myorg/myproject
```

## 参数说明

| 参数 | 必需 | 默认值 | 说明 |
|------|------|--------|------|
| `--codingserver` | 否 | `https://coding.net` | Coding服务器URL |
| `--codingtoken` | 是 | - | Coding API访问令牌 |
| `--codingproject` | 是 | - | Coding项目名称，格式：team/project |
| `--giteaserver` | 是 | - | Gitea服务器URL |
| `--giteatoken` | 是 | - | Gitea API访问令牌 |
| `--giteaproject` | 否 | 与Coding项目相同 | Gitea项目名称，格式：namespace/name |

## 迁移流程

1. **项目检查**：检查目标Gitea项目是否已存在
2. **项目创建**：在Gitea中创建新项目
3. **获取信息**：从Coding获取分支和标签信息
4. **提供指导**：输出完整的git命令用于数据迁移

## 手动完成迁移

工具会输出类似以下的命令，需要手动执行来完成实际的代码迁移：

```bash
# 克隆Coding仓库
git clone --mirror https://coding.net/team/project.git temp-repo
cd temp-repo

# 添加Gitea远程仓库
git remote add gitea https://gitea.example.com/namespace/name.git

# 推送所有分支和标签到Gitea
git push gitea --all
git push gitea --tags

# 清理临时目录
cd ..
rm -rf temp-repo
```

## API令牌获取

### Coding.net令牌

1. 登录Coding.net
2. 进入个人设置 → 访问令牌
3. 创建新的访问令牌，选择适当的权限

### Gitea令牌

1. 登录Gitea实例
2. 进入用户设置 → 应用 → 访问令牌
3. 生成新的访问令牌，选择适当的权限

## 注意事项

- 确保Coding和Gitea的API令牌具有足够的权限
- 项目名称必须使用 `team/project` 或 `namespace/name` 格式
- 如果目标Gitea项目已存在，工具会跳过迁移
- 实际的代码、分支和标签迁移需要手动执行git命令
- 建议在迁移前备份重要数据

## 错误处理

工具包含完善的错误处理机制：

- API调用失败时会显示详细错误信息
- 网络超时设置为30秒
- 项目已存在时会安全跳过
- 参数验证确保格式正确

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 贡献

欢迎提交Issue和Pull Request来改进这个工具！

## 致谢

本项目参考了 [gitlab2gitea](https://github.com/cornelk/gitlab2gitea) 的设计思路和实现方式。
Coding 代码仓库和制品仓库迁移工具
