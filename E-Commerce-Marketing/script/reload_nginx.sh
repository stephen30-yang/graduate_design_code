#!/bin/bash
set -euo pipefail

echo ">>> 拷贝 nginx 配置文件"
sudo cp ./nginx/web.conf /etc/nginx/conf.d/

echo ">>> 校验 nginx 配置语法"
sudo nginx -t

echo ">>> 重载 nginx"
sudo systemctl reload nginx

echo ">>> 完成"
