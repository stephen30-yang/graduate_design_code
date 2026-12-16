# 定时任务使用说明

本项目定时任务由两部分组成：

1. Go CLI：负责注册任务、解析参数、执行任务、生成 crontab 配置。
2. Linux cron：根据 crontab 表达式定时调用 Go CLI。

Go 程序本身不常驻计时，真正的调度由系统 cron 服务完成。

---

## 一、目录结构

```text
cmd/
  main.go                    CLI 入口，分发 jobs / job / cron
  register.go                只负责注册子命令
  job/
    job.go                   Job 接口、注册表
  cli/
    cron.go                  cron 子命令实现
    behavior_aggregate.go    行为数据聚合任务
    mock_behavior.go         mock 数据任务

config/
  cron.yaml                  任务调度配置

script/
  cli.sh                     统一入口脚本
  reload_nginx.sh            nginx reload 脚本

Makefile                     编译、部署、安装定时任务
```

---

## 二、配置文件

配置文件路径：`config/cron.yaml`

示例：

```yaml
jobs:
  - name: behavior-aggregate
    autonomous-run: true
    crontab: "* * * * *"
    args: ["--limit", "500"]

  - name: mock-behavior
    autonomous-run: false
    crontab: ""
    args: []
```

字段说明：

| 字段 | 含义 |
|---|---|
| `name` | 任务名，必须和 `cmd/register.go` 中注册的名字一致 |
| `autonomous-run` | 是否交给 crontab 自动执行 |
| `crontab` | 标准 5 段 crontab 表达式；`autonomous-run: false` 时留空即可 |
| `args` | 自动执行时使用的默认参数；手动执行时不用它，手动参数自己传 |

约定：

- `autonomous-run: true` 的任务是默认长期自动运行的任务。
- `autonomous-run: false` 的任务只手动执行。
- `args` 只用于自动执行。
- 手动执行不受 `autonomous-run` 影响，任何任务都可以手动跑。

---

## 三、统一入口

所有操作都通过 `script/cli.sh`：

```bash
bash script/cli.sh <子命令> [参数...]
```

### 查看可用任务

```bash
bash script/cli.sh jobs
```

输出示例：

```text
available jobs:
  behavior-aggregate
  mock-behavior
```

### 手动执行任务

```bash
bash script/cli.sh job behavior-aggregate --limit 500
bash script/cli.sh job mock-behavior --count 1000
```

多个参数：

```bash
bash script/cli.sh job behavior-aggregate --limit 200 --dry-run
```

如果参数值里有空格：

```bash
bash script/cli.sh job mock-behavior --name '张三 李四' --count 10
```

---

## 四、crontab 操作

### 预览将生成的 crontab 配置

```bash
bash script/cli.sh cron print
```

每个自动任务会生成一个独立标记块：

```cron
# >>> marketing-cli job: behavior-aggregate >>>
* * * * * /bin/bash '/opt/marketing/script/cli.sh' job behavior-aggregate '--limit' '500' >> '/opt/marketing/logs/cron.log' 2>&1
# <<< marketing-cli job: behavior-aggregate <<<
```

说明：

- 使用 `/bin/bash` 调用脚本，不依赖脚本的可执行权限。
- 使用绝对路径，避免 cron 环境的 cwd 和 PATH 问题。
- 输出重定向到 `logs/cron.log`。

### 安装全部自动任务

```bash
bash script/cli.sh cron install
```

行为：

- 读取 `config/cron.yaml`
- 校验任务名是否已注册
- 校验 crontab 表达式是否为 5 段
- 删除本工具生成过的旧 crontab 块
- 写入当前所有 `autonomous-run: true` 的任务

查看系统 crontab：

```bash
crontab -l
```

### 卸载全部自动任务

```bash
bash script/cli.sh cron uninstall
```

只会删除本工具生成的标记块，不影响用户原有的其他 crontab 配置。

### 临时停止一个或多个任务

```bash
bash script/cli.sh cron stop behavior-aggregate
bash script/cli.sh cron stop behavior-aggregate mock-behavior
```

只会移除指定 job 的 crontab 块，不影响其他任务。

### 临时恢复一个或多个任务

```bash
bash script/cli.sh cron start behavior-aggregate
bash script/cli.sh cron start behavior-aggregate mock-behavior
```

只恢复指定 job，并从 `config/cron.yaml` 读取它的表达式和参数。

注意：

- `cron stop/start` 只修改当前机器的 crontab，不会修改 `config/cron.yaml`。
- 之后执行 `bash script/cli.sh cron install` 或 `make`，会按 `config/cron.yaml` 全量重装。
- 如果希望某个任务长期不自动运行，请自己把 `autonomous-run` 改成 `false`。

---

## 五、Makefile 用法

默认 `make` 是完整部署流程：

```bash
make
```

执行顺序：

```text
chmod-scripts
→ reload-nginx
→ build-web
→ build-cron
→ install-cron
```

即：

1. 给 `script/*.sh` 加执行权限
2. reload nginx
3. 编译 `bin/goweb`
4. 编译 `bin/marketing-cli`
5. 安装 crontab 定时任务

其他 target：

```bash
make chmod-scripts
make reload-nginx
make build-web
make build-cron

make install-cron
make uninstall-cron

make start-cron NAME="behavior-aggregate"
make stop-cron NAME="behavior-aggregate mock-behavior"

make job NAME="mock-behavior" ARGS="--count 1000"
```

说明：

- `make start-cron NAME=...` 对应 `cron start`
- `make stop-cron NAME=...` 对应 `cron stop`
- `make install-cron` 对应 `cron install`
- `make uninstall-cron` 对应 `cron uninstall`

---

## 六、crontab 表达式

使用标准 5 段表达式：

```text
┌───────────── 分钟 (0-59)
│ ┌───────────── 小时 (0-23)
│ │ ┌───────────── 日 (1-31)
│ │ │ ┌───────────── 月 (1-12)
│ │ │ │ ┌───────────── 星期 (0-7)
* * * * *
```

常用示例：

```cron
* * * * *     每分钟
*/5 * * * *   每 5 分钟
0 * * * *     每小时整点
0 3 * * *     每天凌晨 3 点
```

---

## 七、日志

定时任务使用项目统一 logger：`utils/logger`。

### 应用日志

应用日志写入 `config/log.yaml` 配置的文件输出路径，例如：

```text
/data1/logs/info.YYYY-MM-DD.log
/data1/logs/warn.YYYY-MM-DD.log
/data1/logs/error.YYYY-MM-DD.log
```

特性：

- 按天切分：`xxx.YYYY-MM-DD.log`
- `maxAge: 7` 控制保留天数，超过 7 天的历史日志会被清理
- 单文件大小轮转和压缩由 `lumberjack` 处理
- 每条任务日志带 `trace_id`

### crontab 输出日志

crontab 命令行里的：

```bash
>> /opt/marketing/logs/cron.log 2>&1
```

是 shell 层的 stdout/stderr 重定向，不属于应用 logger。

排查时两个地方都看：

```bash
tail -f logs/cron.log
tail -f /data1/logs/info.*.log /data1/logs/warn.*.log
```

如果 `/data1/logs` 没有写权限，需要先修权限，例如：

```bash
sudo mkdir -p /data1/logs
sudo chown -R yangnp:yangnp /data1/logs
```

---

## 八、上线验证流程

服务器上进入项目根目录：

```bash
cd /home/yangnp/graduate_design_code/E-Commerce-Marketing
```

编译：

```bash
make build-cron
```

检查任务注册：

```bash
bash script/cli.sh jobs
```

手动执行一次：

```bash
bash script/cli.sh job behavior-aggregate --limit 500
```

预览并安装 crontab：

```bash
bash script/cli.sh cron print
bash script/cli.sh cron install
crontab -l
```

确认 cron 服务：

```bash
systemctl status cron
# 如果系统用 crond：
systemctl status crond
```

等待一个调度周期后看日志：

```bash
tail -f logs/cron.log
tail -f /data1/logs/info.*.log /data1/logs/warn.*.log
```

看到新的 `job start` / `job finished` 日志，说明定时任务已经自动执行。

---

## 九、新增一个任务

1. 在 `cmd/cli/` 下新增文件，例如 `cmd/cli/xxx.go`：

```go
package cli

import (
	"context"

	applog "github.com/yangnp/E-Commerce-Marketing/utils/logger"
	"go.uber.org/zap"
)

type XxxJob struct{}

func (*XxxJob) Name() string { return "xxx" }

func (*XxxJob) Run(ctx context.Context, args []string) error {
	applog.Info(ctx, "xxx job running", zap.Strings("args", args))
	return nil
}
```

2. 在 `cmd/register.go` 注册：

```go
job.Register(&cli.XxxJob{})
```

3. 如果需要自动执行，在 `config/cron.yaml` 加：

```yaml
- name: xxx
  autonomous-run: true
  crontab: "0 3 * * *"
  args: []
```

4. 编译并安装：

```bash
make
```

---

## 十、幂等原则

定时任务框架不提供全局防重入锁，也不默认串行化任务。

原因：有些任务本来就需要并发执行。

因此：

- 是否允许并发由 job 自己决定。
- 幂等性由每个 job 函数自己保证。
- 常见做法包括：数据库唯一键、状态条件更新、事务、`batch_id`、业务去重键等。

框架层只负责注册、启动、参数、日志和退出。
