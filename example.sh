#!/bin/bash

# coding2gitea 使用示例脚本
# 请根据您的实际情况修改以下变量

# Coding.net 配置
CODING_SERVER="https://coding.net"
CODING_TOKEN="your_coding_token_here"
CODING_PROJECT="your_team/your_project"

# Gitea 配置
GITEA_SERVER="https://gitea.example.com"
GITEA_TOKEN="your_gitea_token_here"
GITEA_PROJECT="your_org/your_project"

# 检查必要的环境
if ! command -v ./coding2gitea &> /dev/null; then
    echo "错误: coding2gitea 可执行文件不存在"
    echo "请先运行: make build"
    exit 1
fi

# 检查令牌是否设置
if [[ "$CODING_TOKEN" == "your_coding_token_here" ]]; then
    echo "错误: 请设置您的 Coding.net 访问令牌"
    exit 1
fi

if [[ "$GITEA_TOKEN" == "your_gitea_token_here" ]]; then
    echo "错误: 请设置您的 Gitea 访问令牌"
    exit 1
fi

# 执行迁移
echo "开始迁移项目: $CODING_PROJECT -> $GITEA_PROJECT"
echo "Coding服务器: $CODING_SERVER"
echo "Gitea服务器: $GITEA_SERVER"
echo ""

./coding2gitea \
    --codingserver "$CODING_SERVER" \
    --codingtoken "$CODING_TOKEN" \
    --codingproject "$CODING_PROJECT" \
    --giteaserver "$GITEA_SERVER" \
    --giteatoken "$GITEA_TOKEN" \
    --giteaproject "$GITEA_PROJECT"

echo ""
echo "迁移脚本执行完成！"
echo "请按照上面的说明手动执行 git 命令来完成实际的代码迁移。"