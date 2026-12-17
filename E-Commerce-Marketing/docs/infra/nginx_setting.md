# nginx 当前配置逻辑

本文记录**当前已经生效的 nginx 配置逻辑**，方便后续需要调整时对照。

---

## 一、仓库里的配置文件

当前 nginx 站点配置在：

```text
nginx/web.conf
```

部署脚本在：

```text
script/reload_nginx.sh
```

`reload_nginx.sh` 的逻辑是：

```bash
sudo cp ./nginx/web.conf /etc/nginx/conf.d/
sudo nginx -t
sudo systemctl reload nginx
```

也就是：

1. 把仓库里的 `nginx/web.conf` 复制到 `/etc/nginx/conf.d/`
2. 校验 nginx 配置语法
3. reload nginx

默认执行 `make` 时会先调用这个脚本。

---

## 二、当前站点配置

`nginx/web.conf` 当前监听：

```nginx
listen 8080;
server_name _;
```

表示监听 8080 端口，匹配所有 host。

### 根路径

```nginx
location = / {
    return 301 /view/;
}
```

访问：

```text
http://服务器IP:8080/
```

会 301 跳转到：

```text
http://服务器IP:8080/view/
```

### /api/ 反向代理

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8088;
}
```

所有 `/api/` 开头的请求会转发给本机 Go 后端：

```text
127.0.0.1:8088
```

同时透传这些 header：

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

超时配置：

```nginx
proxy_connect_timeout 10s;
proxy_read_timeout 120s;
proxy_send_timeout 120s;
```

### /view/ 静态前端

```nginx
location /view/ {
    alias /data1/frontend/;
    index index.html;
    try_files $uri $uri/ /view/index.html;
}
```

前端打包产物放在：

```text
/data1/frontend
```

`try_files` 用来支持 SPA 单页应用刷新路由。

---

## 三、当前 nginx 日志逻辑

当前 `nginx/web.conf` 里日志配置是固定路径：

```nginx
access_log /data1/logs/go-proxy-access.log;
error_log  /data1/logs/go-proxy-error.log;
```

也就是说：

- access 日志一直写到 `go-proxy-access.log`
- error 日志一直写到 `go-proxy-error.log`

当前**还没有**改成：

```text
go-proxy-access-YYYYMMDD.log
```

这个只是后续可能调整的方案，目前没有落地到仓库配置里。

---

## 四、服务器上的 logrotate 配置

服务器上手动创建了：

```text
/etc/logrotate.d/ecommerce-nginx
```

当前内容是：

```conf
/data1/logs/go-proxy-*.log {
    daily
    rotate 7
    missingok
    notifempty
    compress
    delaycompress
    sharedscripts

    postrotate
        /usr/bin/systemctl kill -s USR1 nginx.service >/dev/null 2>&1 || true
    endscript
}
```

含义：

- 每天轮转一次
- 保留 7 份历史
- 空日志不轮转
- 旧日志压缩
- 最新切出来的 `.1` 暂时不压缩，下次轮转时再压缩
- 轮转后给 nginx 发送 `USR1`，让 nginx 重新打开日志文件

注意：

- 这份 logrotate 配置目前**只在服务器上**，仓库里没有对应的 `nginx/logrotate.conf`。
- 如果以后换服务器，需要重新创建这份配置。

---

## 五、当前日志轮转后的文件形态

强制测试轮转后，当前目录大概是：

```text
/data1/logs/
  go-proxy-access.log          # 当前正在写
  go-proxy-access.log.1        # 上一次轮转出来的旧 access 日志
  go-proxy-error.log           # 当前正在写
  go-proxy-error.log.1         # 上一次轮转出来的旧 error 日志
```

再往后会出现：

```text
go-proxy-access.log.2.gz
go-proxy-error.log.2.gz
...
go-proxy-access.log.7.gz
go-proxy-error.log.7.gz
```

超过 7 份后，老日志会被删除。

---

## 六、系统定时触发

系统使用 `logrotate.timer` 每天触发：

```bash
systemctl status logrotate.timer
```

当前验证结果是：

```text
Loaded: enabled
Active: active (waiting)
```

说明已经启用。

下一次触发时间示例：

```text
Trigger: Fri 2026-12-18 00:00:00 CST
```

真正执行的服务是：

```text
logrotate.service
```

---

## 七、验证命令

检查 nginx 配置：

```bash
sudo nginx -t
```

检查监听端口：

```bash
ss -lntp | grep 8080
```

请求本机 8080：

```bash
curl -I http://127.0.0.1:8080/
```

当前这个请求会返回 301，跳到 `/view/`：

```text
HTTP/1.1 301 Moved Permanently
Location: /view/
```

看 access 日志：

```bash
tail -f /data1/logs/go-proxy-access.log
```

看日志文件列表：

```bash
ls -lh /data1/logs/go-proxy-*
```

检查 logrotate 配置语法：

```bash
sudo logrotate -d /etc/logrotate.d/ecommerce-nginx
```

强制测试轮转：

```bash
sudo logrotate -fv /etc/logrotate.d/ecommerce-nginx
```

---

## 八、后续可能调整，但当前未做

之前讨论过把 access 日志改成按天命名：

```text
go-proxy-access-YYYYMMDD.log
```

思路是：

- nginx 的 `access_log` 支持变量
- 可以用 `$time_iso8601` 提取 `YYYYMMDD`
- 然后写到带日期的文件名
- 旧 access 日志用定时清理脚本删除
- `error_log` 不支持变量，继续固定文件名 + logrotate

但这个方案**当前没有写进仓库配置**，当前仓库和服务器实际生效的仍然是固定文件名：

```text
go-proxy-access.log
go-proxy-error.log
```

后续如果要改，再基于本文档做调整。
