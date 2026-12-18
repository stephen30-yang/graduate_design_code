# 基于用户画像的电商精准营销系统 — 方案设计文档

> 依据上级目录 `README.md` 的毕设题目要求编写。本文档为**详细设计阶段**产物，包含总体架构、需求分析、数据接入设计、分层架构、认证与权限设计、Redis 缓存设计、数据库设计、核心流程、时序图、接口设计、测试方案，只做设计不含代码实现。
>
> 技术选型：**Go + Gin + MySQL + Redis + JWT/RBAC + RESTful API + Web 管理后台 + Swagger + zap 日志 + Docker（可选）**，分层架构。

---

## 0. 总体系统架构设计

本章从全局视角描述系统架构，把**登录、管理后台上传、埋点上报、数据返回给前端/其他服务**四条主线放在一张图里说明。先看总体架构图，再看四条链路的分步说明。

### 0.1 总体架构大图

```mermaid
graph TB
    USER[运营/分析师/管理员] --> FE[前端站点<br/>独立仓 Vue/HTML]
    TRACK[电商 App/网站埋点] --> NGINX
    EXT[其他业务服务] --> NGINX

    FE --> NGINX[Nginx<br/>静态托管 + 反向代理]
    NGINX -->|/api 转发| GATEWAY[API 入口 Gin]
    NGINX -->|静态资源| FE

    GATEWAY --> AUTH[鉴权中间件 JWT/RBAC]
    AUTH --> LOGIN[认证服务]
    AUTH --> COLLECT[数据采集服务]
    AUTH --> CLEAN[清洗分析服务]
    AUTH --> PROFILE[画像服务]
    AUTH --> CAMPAIGN[营销服务]
    AUTH --> CONFIG[配置服务]

    LOGIN --> MYSQL[(MySQL)]
    COLLECT --> MYSQL
    CLEAN --> MYSQL
    PROFILE --> REDIS[(Redis 缓存)]
    PROFILE --> MYSQL
    CAMPAIGN --> REDIS
    CAMPAIGN --> MYSQL
    CONFIG --> REDIS
    CONFIG --> MYSQL

    REDIS --> PROFILE
    MYSQL --> PROFILE
    PROFILE --> RESP[统一 JSON 响应]
    CAMPAIGN --> RESP
    RESP --> NGINX
    NGINX --> FE
    NGINX --> EXT
```

> **纯文本版总体架构图**（若上方 Mermaid 无法显示，请直接看此版）：

```
   运营/分析师/管理员          电商App/网站埋点          其他业务服务
          │                          │                       │
          ▼                          │                       │
 ┌─────────────────┐                 │                       │
 │ 前端站点(独立仓) │                 │                       │
 │ Vue / HTML+JS   │                 │                       │
 └────────┬────────┘                 │                       │
          │ 静态资源                 │                       │
          └──────────────┬──────────┴───────────────────────┘
                         ▼
              ┌────────────────────────┐
              │  Nginx                 │
              │  静态托管 + 反向代理   │
              │  /         → 前端页面  │
              │  /api/*    → Gin 后端  │
              └───────────┬────────────┘
                          │ /api 转发
                          ▼
              ┌────────────────────────┐
              │  API 入口 (Gin)        │
              │  统一响应 / 参数校验   │
              └───────────┬────────────┘
                          ▼
              ┌────────────────────────┐
              │  鉴权中间件            │
              │  JWT / RBAC / 日志     │
              └───────────┬────────────┘
                          │
   ┌─────────┬─────────┬───┴─────┬─────────┬─────────┐
   ▼         ▼         ▼         ▼         ▼         ▼
认证服务  采集服务  清洗服务  画像服务  营销服务  配置服务
   │         │         │         │         │         │
   │         └─────────┼─────────┤         │         │
   ▼                   ▼         ▼         ▼         ▼
┌────────┐      ┌────────────────────────────────────────┐
│ MySQL  │◄────►│ Redis 缓存（画像 / 规则 / 会话 / 限流）  │
│主存储  │      └────────────────────────────────────────┘
└───┬────┘
    │
    └──────► 统一 JSON 响应 ──► Nginx ──► 前端站点 / 其他业务服务
```

### 0.2 四条核心链路说明

**链路一：登录认证**

1. 用户在 Web 管理后台输入用户名、密码，提交 `POST /api/auth/login`；
2. API 入口接收请求（登录接口不鉴权，直接放行）；
3. 认证服务查 MySQL `sys_user` 表，取出 bcrypt 密码哈希并校验；
4. 校验通过生成 JWT（含用户 ID、角色、过期时间），登录失败计数写入 Redis（防暴力破解），主动登出时把 Token 写入 Redis 黑名单；
5. 返回 `{code:0, data:{token, 用户信息}}` 给前端，前端保存 Token。

**链路二：管理后台上传（CSV / 配置）**

1. 运营人员在 Web 页面上传 CSV 文件或修改标签/营销规则；
2. 请求携带 JWT，经鉴权中间件校验角色权限（如 `data:collect`、`config:edit`）；
3. 采集服务解析 CSV、校验字段 → 写 MySQL `raw_behavior`，触发清洗服务；
4. 配置服务修改规则后同步更新 Redis 规则缓存，实现**热加载**，无需重启；
5. 返回导入统计（成功/失败条数）或配置保存结果给前端展示。

**链路三：埋点上报**

1. 电商 App/网站把用户行为（浏览、收藏、加购、购买）通过 `POST /api/collect` 上报；
2. 采集接口使用 **API Key** 鉴权（不走用户登录体系），鉴权中间件放行；
3. 采集服务校验格式 → 批量写 MySQL `raw_behavior`，记录批次号（Redis 保证幂等，防重复提交）；
4. 触发清洗服务去重、过滤 → 写 `user_behavior`；
5. 返回采集结果（成功数/失败数）给上游埋点服务。

**链路四：数据返回给前端 / 其他服务**

1. Web 前端或其他业务服务调用业务 API（如 `GET /api/profile/:id`、`GET /api/users/by-tag`）；
2. 请求经鉴权中间件校验 JWT 与权限；
3. 画像/营销服务**先查 Redis 缓存**：命中直接返回；未命中查 MySQL，计算后回填 Redis 并设 TTL；
4. 结果按统一结构 `{status, err_code, err_msg, data}` 返回；
5. 其他业务服务拿到 JSON 后可直用于自己的页面或逻辑（如个性化推荐、优惠券发放）。

### 0.3 关键设计点

- **统一入口**：所有请求（登录、上传、埋点、查询）都从 Gin API 入口进，便于统一鉴权、限流、日志。
- **双鉴权体系**：人用 JWT（用户名密码），外部系统用 API Key（埋点上报），互不干扰。
- **缓存位置**：Redis 位于业务层与 MySQL 之间，只缓存热点数据（画像、规则、会话），不替代 MySQL 做持久化。
- **数据出口统一**：无论前端还是其他服务，拿到的都是同一套 RESTful API + 统一 JSON 结构。
- **前后端完全分离**：前端与后端是**两个独立工程、独立部署**，通过 Nginx 统一对外暴露（详见 0.4）。

### 0.4 前后端分离与部署形态

本系统采用**标准的前后端分离架构**，前端与后端物理分离、独立开发、独立部署：

| 项 | 前端工程 | 后端工程 |
| --- | --- | --- |
| 代码仓库 | 独立前端仓（`ecommerce-marketing-web`） | 后端仓（`biye`） |
| 技术 | Vue 3 / 原生 HTML+CSS+JS | Go + Gin |
| 运行方式 | 构建为静态文件（`dist/`） | 编译为二进制，运行在 8080 端口 |
| 部署位置 | Nginx 静态托管 | 独立进程，Nginx 反向代理转发 |
| 通信 | HTTP 请求 `/api/*`，携带 JWT，接收 JSON | 提供 RESTful API，返回统一 JSON |

**Nginx 的核心作用**：

1. **静态托管**：浏览器访问根路径 `/` 时，Nginx 直接返回前端 `dist/` 下的页面；
2. **反向代理**：前端请求的 `/api/*` 由 Nginx 转发到后端 `http://127.0.0.1:8080`，浏览器全程只与 Nginx 打交道；
3. **解决跨域**：前后端同源（都经 Nginx），浏览器不存在跨域问题，无需复杂 CORS 配置。

**请求流转示例**：

```
浏览器 → Nginx:80
         ├─ /            → 返回前端 dist/index.html（前端页面）
         └─ /api/profile → 转发到 Gin:8080 → 查 Redis/MySQL → JSON → 回浏览器
```

> 说明：由于 nginx 反向代理使前后端同源，接口层可不开启 CORS；若开发阶段前端直连后端（如 Vite dev server 代理不同端口），可在后端加 CORS 中间件放行本地开发域名。

---

## 1. 系统概述

### 1.1 项目背景

电商企业在运营过程中积累了大量用户行为数据：浏览商品、搜索关键词、收藏、加入购物车、下单购买、评价等。但在实际业务中普遍存在以下问题：

1. **数据分散**：行为数据散落在 App 埋点日志、网站日志、订单库、会员库中，缺乏统一汇聚入口，形成"数据孤岛"。
2. **用户认知模糊**：运营人员只能看到孤立的订单或访问记录，无法回答"这个用户是谁、喜欢什么、值不值得重点维护"这类问题。
3. **营销粗放**：营销活动多为"全员群发"，没有人群细分，打开率低、转化率差，甚至造成用户打扰和流失。
4. **规则不可复用**：画像标签和营销规则写死在代码里，调整一次就要改代码重新发版，运营无法自主配置。

### 1.2 建设目标

针对上述问题，建设一个**从数据接入到精准营销的闭环平台**：

> 对外部应用系统的数据进行采集、清洗、分析、存储 → 形成可查询、可复用的用户画像 → 按画像标签筛选目标人群 → 开展精准营销活动 → 统计效果并反哺规则配置。

具体目标可拆解为：

| 目标 | 说明 |
| --- | --- |
| 统一数据接入 | 提供标准采集接口、离线文件导入、模拟数据源三种入口，屏蔽上游系统差异 |
| 数据资产化 | 原始行为经过清洗与分析后落库，形成可追溯、可查询的数据资产 |
| 用户可画像 | 规则驱动地为用户生成标签，支持按用户查询完整画像 |
| 营销精准化 | 按标签组合筛选目标人群，活动可配置、效果可统计 |
| 系统可管理 | 管理员可通过页面配置标签规则、营销规则与系统参数，无需改代码 |
| 访问可管控 | 通过登录认证与角色权限控制，保证不同角色只能做职责范围内的操作 |

### 1.3 系统范围（边界）

明确"本系统做什么、不做什么"，避免范围失控：

- **本系统负责**：接收上游数据、清洗分析、画像计算、人群筛选、营销活动管理、配置管理、认证授权、效果统计。
- **本系统不负责**：
  - 不开发电商交易系统本身（商品、订单、支付由上游电商系统负责）；
  - 不负责真实短信/邮件的通道对接（营销"推送"在系统中记录为推送状态，演示阶段模拟执行）；
  - 不负责大规模实时流计算平台（如 Kafka/Flink 集群），毕设阶段以批量采集与离线处理为主，但在接口设计上预留对接能力。

### 1.4 技术选型及理由

| 层次 | 技术选型 | 选型理由 |
| --- | --- | --- |
| 后端语言 | Go 1.21+ | 并发模型（goroutine）适合数据批处理与接口并发；部署为单一二进制，环境依赖少；符合题目"可自主选择其它语言"的要求 |
| Web 框架 | Gin | 轻量、性能高、中间件机制成熟，适合实现 RESTful API 与鉴权中间件 |
| 主存储 | MySQL 8.0 | 贴近企业真实场景；事务与索引完善；满足题目"数据库"要求 |
| 缓存 | Redis 7.x | 互联网后端标配；缓存画像/规则降低数据库压力，并支撑会话增强、限流、幂等 |
| 前端 | 独立前端仓，Vue 3（或原生 HTML/CSS/JS） | 前后端完全分离，独立开发部署；Vue 3 交互体验更好，原生则无构建负担 |
| Web 服务器 | Nginx | 静态托管前端 + 反向代理后端 API，前后端同源免跨域，标准部署方案 |
| 认证 | JWT + bcrypt | JWT 无状态、适合前后端分离；bcrypt 加盐哈希避免明文存储密码 |
| 授权 | RBAC 模型 | 企业通用权限模型，角色—权限—用户三级结构清晰易扩展 |
| API 文档 | Swagger（swaggo） | 自动生成接口文档，便于前后端协作与外部服务对接，体现工业规范 |
| 日志 | zap 结构化日志 | JSON 格式结构化输出，便于日志检索与问题排查 |
| 配置 | YAML 配置文件 | 数据库连接、Redis、JWT 密钥等外置，避免硬编码 |
| 部署 | Nginx + 独立前端仓 + 后端二进制；Docker + docker-compose（**可选**） | 前后端独立部署，Nginx 统一入口；Docker 一条命令拉起 MySQL+Redis 等依赖，不熟悉可本地直装 |
| 架构 | 分层架构 + 依赖接口 | 题目明确要求"分层架构、层间通过接口交互" |
| 测试 | 黑盒测试（接口 + 页面） | 题目明确要求黑盒测试 |

> 说明：Docker 在本项目中定位为**可选部署方式**。开发阶段可本地直接安装 MySQL 与 Redis 启动服务；答辩演示时可用 `docker compose up -d` 一键拉起全套环境。两种方式对系统功能完全一致。

---

## 2. 需求分析

### 2.1 系统数据流

从工业系统视角看，本系统处于数据链路的**下游**：

```mermaid
flowchart LR
    subgraph 上游["上游数据源"]
        A1["电商 App / 网站埋点"]
        A2["订单 / 会员业务库"]
        A3["运营离线报表 CSV"]
    end

    subgraph 本系统["电商精准营销系统"]
        B1["数据接入网关"]
        B2["清洗分析"]
        B3["画像引擎"]
        B4["精准营销"]
    end

    A1 -->|HTTP 采集 API| B1
    A2 -->|定时同步 / 文件| B1
    A3 -->|CSV 导入| B1
    B1 --> B2 --> B3 --> B4
```

### 2.2 用户角色

系统采用 RBAC 模型，定义 5 类参与者（其中 4 类为系统内角色，1 类为外部系统）：

| 角色 | 角色标识 | 主要职责 | 关键权限 |
| --- | --- | --- | --- |
| 系统管理员 | `admin` | 用户与角色管理、系统参数配置、标签/营销规则配置、查看审计日志 | 全部权限 |
| 数据分析师 | `analyst` | 数据采集、清洗分析、画像生成与查询、标签规则配置 | 数据域读写、画像域读写 |
| 营销运营人员 | `operator` | 按标签筛选人群、创建与管理营销活动、查看活动效果 | 人群查询、活动管理、效果查看 |
| 管理层（只读） | `viewer` | 查看用户画像与营销报表，不能修改任何数据 | 只读权限 |
| 外部电商系统 | （非登录角色） | 作为数据源通过采集 API 上报行为数据，使用独立的 API Key 鉴权 | 仅采集接口 |

角色之间的权限边界：

- 分析师**不能**创建营销活动，运营人员**不能**修改标签规则（职责分离）；
- 管理层只有读权限，防止误操作；
- 外部系统不能访问画像、营销等任何业务接口，只能调用采集接口。

### 2.3 用例图

```mermaid
graph LR
    EXT[外部电商系统] --> UC1[UC1 数据采集]
    ANA[数据分析师] --> UC0[UC0 登录鉴权]
    ANA --> UC1
    ANA --> UC2[UC2 数据清洗分析]
    ANA --> UC4[UC4 画像生成]
    ANA --> UC5[UC5 画像查询]
    ANA --> UC9[UC9 规则配置]
    OPS[营销运营人员] --> UC0
    OPS --> UC6[UC6 人群筛选]
    OPS --> UC7[UC7 活动管理]
    OPS --> UC8[UC8 效果统计]
    ADM[系统管理员] --> UC0
    ADM --> UC9
    ADM --> UC10[UC10 用户角色管理]
    ADM --> UC11[UC11 审计日志]
    ADM --> UC1
    MGR[管理层] --> UC0
    MGR --> UC5
    MGR --> UC8
    UC1 -.-> UC2
    UC2 -.-> UC3[UC3 数据存储]
    UC3 -.-> UC4
    UC4 -.-> UC5
    UC5 -.-> UC6
    UC6 -.-> UC7
    UC7 -.-> UC8
    UC9 -.-> UC4
    UC10 -.-> UC0
```

> **纯文本版用例图**（若上方 Mermaid 无法显示，请直接看此版）：

```
【系统边界：电商精准营销系统】

用例清单：
  UC0  登录鉴权            UC6  目标人群筛选
  UC1  数据采集            UC7  精准营销活动管理
  UC2  数据清洗与分析      UC8  营销效果统计
  UC3  数据存储            UC9  标签/营销规则配置
  UC4  用户画像生成        UC10 用户与角色管理
  UC5  画像查询            UC11 审计日志查看

参与者 → 用例（实线关联）：
  外部电商系统   → UC1
  数据分析师     → UC0, UC1, UC2, UC4, UC5, UC9
  营销运营人员   → UC0, UC6, UC7, UC8
  系统管理员     → UC0, UC1, UC9, UC10, UC11
  管理层（只读） → UC0, UC5, UC8

用例之间的 include 关系（虚线）：
  UC1 ─include→ UC2 ─include→ UC3 ─include→ UC4 ─include→ UC5
  UC5 ─include→ UC6 ─include→ UC7 ─include→ UC8
  UC9 ─include→ UC4
  UC10 ─include→ UC0
```

### 2.4 功能需求详述

#### FR-1 数据采集模块

| 编号 | 功能点 | 说明 |
| --- | --- | --- |
| FR-1.1 | HTTP 采集接口 | 接收外部系统上报的单条/批量行为数据，使用 API Key 鉴权，入原始表 `raw_behavior` |
| FR-1.2 | CSV 批量导入 | 运营/分析师上传 CSV 文件，后端解析、校验、批量入库，返回成功/失败条数 |
| FR-1.3 | 模拟数据生成 | 提供 Mock 数据源，一键生成指定数量的用户与行为数据，用于测试与演示 |
| FR-1.4 | 数据校验 | 校验必填字段、行为类型枚举、时间格式、金额范围，非法数据记录到错误日志 |
| FR-1.5 | 采集状态跟踪 | 每次采集生成批次号，记录采集时间、来源、条数、处理状态 |

#### FR-2 数据存储模块

| 编号 | 功能点 | 说明 |
| --- | --- | --- |
| FR-2.1 | 统一 Repository 接口 | 上层只依赖接口，MySQL 实现可替换，屏蔽 SQL 细节 |
| FR-2.2 | 原始数据与清洗数据分离 | `raw_behavior` 保留原始记录，`user_behavior` 存清洗结果，可追溯 |
| FR-2.3 | 事务与完整性 | 批量写入使用事务，保证一致性；表间建立外键与索引 |
| FR-2.4 | 连接池管理 | 数据库连接池统一配置，避免频繁创建连接 |

#### FR-3 用户画像引擎

| 编号 | 功能点 | 说明 |
| --- | --- | --- |
| FR-3.1 | 标签规则配置 | 支持按行为次数、消费金额、时间窗口等条件定义标签规则，可启用/停用 |
| FR-3.2 | 画像生成 | 按规则对用户行为聚合计算，生成或更新 `user_tag` |
| FR-3.3 | 画像查询 | 按用户 ID 查询完整画像（基础信息 + 标签列表 + 行为摘要） |
| FR-3.4 | 典型标签示例 | 高价值客户（累计消费 ≥ 5000）、活跃用户（近 30 天行为 ≥ 10 次）、价格敏感型（优惠订单占比高）、沉睡用户（90 天无行为） |
| FR-3.5 | 规则优先级 | 多条规则命中时按优先级处理，支持标签权重 |

#### FR-4 精准营销管理

| 编号 | 功能点 | 说明 |
| --- | --- | --- |
| FR-4.1 | 人群筛选 | 按标签名 + 条件组合筛选目标用户，返回用户列表与数量 |
| FR-4.2 | 活动创建 | 填写活动名称、目标条件、起止时间、营销内容，生成活动记录 |
| FR-4.3 | 目标清单生成 | 将筛选出的用户写入 `campaign_target`，记录推送状态 |
| FR-4.4 | 营销执行（模拟） | 演示阶段模拟推送，更新推送状态为"已推送" |
| FR-4.5 | 效果统计 | 统计活动触达人数、转化率、各标签人群表现 |

#### FR-5 系统配置管理

| 编号 | 功能点 | 说明 |
| --- | --- | --- |
| FR-5.1 | 标签规则管理 | 增删改查标签规则，启用/停用 |
| FR-5.2 | 营销规则管理 | 配置营销活动默认规则与渠道参数 |
| FR-5.3 | 系统参数配置 | 如采集批量大小、画像生成周期等，存 `sys_config` |
| FR-5.4 | 用户与角色管理 | 管理员创建用户、分配角色（权限来自 RBAC） |

### 2.5 性能需求

| 指标 | 要求 |
| --- | --- |
| 批量采集 | 单次至少支持 1 万条行为记录导入，失败记录可定位 |
| 查询响应 | 画像查询、人群筛选等常规接口响应时间 < 2 秒 |
| 并发能力 | 支持 20 个以上用户并发访问接口，页面操作无明显卡顿 |
| 数据规模 | 支持 10 万级行为数据存储与查询，索引命中合理 |
| 稳定性 | 异常数据不导致服务崩溃，错误有日志记录并返回明确提示 |

### 2.6 安全需求

| 需求 | 说明 |
| --- | --- |
| 身份认证 | 所有业务接口（除登录与采集）必须携带有效 JWT，否则拒绝访问 |
| 密码安全 | 用户密码使用 bcrypt 加盐哈希存储，禁止明文 |
| 权限控制 | 按 RBAC 校验角色权限，越权访问返回 403 |
| Token 有效期 | JWT 设置过期时间（如 24 小时），过期需重新登录 |
| 采集鉴权 | 采集接口使用独立 API Key，与外部系统身份绑定 |
| 操作审计 | 记录关键操作（规则修改、活动创建、用户登录）的操作人与时间 |
| 输入校验 | 所有入参做基本校验，防止异常数据入库 |

---

## 3. 数据接入设计（重点）

### 3.1 设计思路

真实工业系统中，营销系统一般不自己产生数据，而是对接上游埋点系统、业务库或数据仓库。本系统据此设计**统一的数据接入网关**，提供三种入口，覆盖真实对接与毕设演示两种需要：

| 入口 | 对接对象 | 适用场景 | 真实性说明 |
| --- | --- | --- | --- |
| ① HTTP 采集 API | 电商 App/网站埋点服务、模拟程序 | 实时/准实时上报行为 | 与工业埋点上报方式一致 |
| ② CSV 批量导入 | 运营离线报表、数仓导出文件 | 离线批量补录 | 与离线数仓 ETL 场景一致 |
| ③ Mock 数据生成器 | 系统内置 | 无真实数据时的演示与测试 | 解决"数据从哪来"的落地问题 |

**结论：不需要额外开发一个电商系统。** 本系统通过标准接口"接收"数据即可，Mock 生成器只作为演示辅助，不参与真实业务流程。

### 3.2 数据格式约定

行为数据统一字段（对应 `raw_behavior` / `user_behavior` 表）：

| 字段 | 类型 | 必填 | 说明 | 示例 |
| --- | --- | --- | --- | --- |
| `user_id` | int | 是 | 用户 ID | `1001` |
| `behavior_type` | string | 是 | 行为类型：view / favorite / cart / purchase | `purchase` |
| `item_id` | string | 否 | 商品 ID | `SKU_2001` |
| `amount` | decimal | 否 | 行为金额（购买时必填） | `299.00` |
| `event_time` | datetime | 是 | 行为发生时间 | `2026-11-23 10:30:00` |
| `source` | string | 否 | 数据来源标识 | `app` / `csv` / `mock` |

批量采集请求体示例：

```json
{
  "batch_no": "B202611230001",
  "source": "app",
  "events": [
    {"user_id": 1001, "behavior_type": "view", "item_id": "SKU_2001", "event_time": "2026-11-23 10:30:00"},
    {"user_id": 1001, "behavior_type": "purchase", "item_id": "SKU_2001", "amount": 299.00, "event_time": "2026-11-23 10:32:00"}
  ]
}
```

### 3.3 三种入口的处理流程

```mermaid
flowchart TB
    A1["埋点服务"] -->|POST /api/collect| G["数据接入网关"]
    A2["运营上传 CSV"] -->|POST /api/data/import| G
    A3["Mock 生成器"] -->|内部调用| G
    G --> V{"统一校验"}
    V -->|合法| W["写入 raw_behavior<br/>记录批次状态"]
    V -->|非法| E["记录错误日志<br/>返回失败明细"]
    W --> C["触发清洗分析服务"]
```

### 3.4 Mock 数据生成器设计

- 生成 N 个用户（如 100 个），随机分布城市、注册时间、会员等级；
- 为每个用户生成 5~50 条行为，行为类型按合理比例分布（浏览多、购买少）；
- 人为制造几类典型用户：高消费用户、高频浏览用户、沉睡用户，便于画像和营销演示；
- 生成结果通过内部调用走与真实采集**完全相同**的校验与入库链路，保证流程一致性。

---

## 4. 系统架构设计

### 4.1 架构原则

1. **分层解耦**：题目明确要求分层架构，每层只负责本层业务。
2. **依赖倒置**：上层依赖下层接口（Go interface），不依赖具体实现，便于替换与测试。
3. **单向依赖**：依赖方向自上而下，禁止反向调用与跨层调用。
4. **接口交互**：层间通过明确定义的接口通信，与题目要求"不同层次之间通过接口进行交互"一致。

### 4.2 分层架构图

```mermaid
flowchart TB
    subgraph L1["① 表现层 Presentation"]
        NGX["Nginx<br/>静态托管前端 + 反向代理 /api"]
        FE["独立前端工程<br/>(登录/采集/画像/营销/配置)"]
        API["RESTful API (Gin)<br/>参数校验 / 统一响应"]
        MW["中间件<br/>JWT 鉴权 / RBAC 权限 / 日志"]
    end

    subgraph L2["② 业务层 Service"]
        S0["认证服务 AuthService"]
        S1["数据采集服务 CollectService"]
        S2["清洗分析服务 CleanService"]
        S3["画像服务 ProfileService"]
        S4["营销服务 CampaignService"]
        S5["配置服务 ConfigService"]
    end

    subgraph L3["③ 领域层 Domain"]
        D1["领域实体<br/>User / Behavior / Tag / Campaign / Role"]
        D2["标签规则引擎 TagRuleEngine"]
        D3["营销规则引擎 CampaignRuleEngine"]
        D4["权限模型 RBAC"]
    end

    subgraph L4["④ 数据访问层 Repository"]
        R1["UserRepository"]
        R2["BehaviorRepository"]
        R3["TagRepository"]
        R4["CampaignRepository"]
        R5["AuthRepository / ConfigRepository"]
    end

    subgraph L5["⑤ 基础设施层 Infrastructure"]
        DB[("MySQL 连接池")]
        RDS[("Redis 连接池 / 缓存")]
        CFG["配置加载 (YAML)"]
        LOG["zap 日志 / 审计"]
        JWT["JWT 工具 / bcrypt"]
        SWG["Swagger 文档生成"]
    end

    FE --> NGX
    NGX --> API
    API --> MW
    MW --> S0
    MW --> S1
    MW --> S2
    MW --> S3
    MW --> S4
    MW --> S5
    S0 --> D4
    S1 --> D1
    S2 --> D1
    S3 --> D2
    S3 --> D1
    S4 --> D3
    S4 --> D1
    S5 --> D2
    S5 --> D3
    D1 --> R1
    D1 --> R2
    D1 --> R3
    D1 --> R4
    D4 --> R5
    R1 --> DB
    R2 --> DB
    R3 --> DB
    R4 --> DB
    R5 --> DB
    S3 --> RDS
    S5 --> RDS
    S0 --> RDS
    CFG --> S5
    LOG --> MW
    JWT --> S0
    SWG --> API
```

### 4.3 各层职责与接口约定

| 层 | 职责 | 对外接口形式 | 关键约定 |
| --- | --- | --- | --- |
| ① 表现层 | Nginx 静态托管独立前端 + 反向代理 `/api`；Gin 接收请求、参数校验、统一 JSON 响应；中间件完成鉴权与日志 | HTTP RESTful（前端独立仓） | 前后端同源免跨域；除登录/采集外全部经鉴权中间件；统一响应结构 `{status, err_code, err_msg, data}` |
| ② 业务层 | 编排业务流程：采集→清洗→画像→营销、认证、配置 | Go interface，如 `CollectService.Collect(batch)` | 只依赖领域层与 Repository 接口，不写 SQL |
| ③ 领域层 | 核心业务实体与规则计算：标签引擎、营销引擎、RBAC 模型 | Go interface，如 `TagRuleEngine.Evaluate(behaviors)` | 不依赖框架，纯业务规则，可独立测试 |
| ④ 数据访问层 | 屏蔽 MySQL 细节，提供增删改查接口 | Go interface，如 `UserRepository.FindByID(id)` | 上层只拿到接口，SQL 实现集中在 MySQL 包 |
| ⑤ 基础设施层 | MySQL/Redis 连接池、配置、zap 日志、JWT/bcrypt、Swagger 生成 | 配置对象 / 工具函数 | 被各层按需引用，不主动调用上层 |

**统一响应结构**：

```json
{ "status": 1, "err_code": 0, "err_msg": "ok", "data": {} }
```

字段含义：

| 字段 | 说明 |
| --- | --- |
| `status` | 业务状态：`1` 成功，`0` 失败 |
| `err_code` | 业务错误码，成功时为 `0`，失败时取 `utils/errcode` 中定义的值 |
| `err_msg` | 提示信息，成功时通常为 `ok` |
| `data` | 业务数据；代码中使用 `omitempty`，失败时可为空或缺失 |

错误时 `status=0`，`err_code` 为非零值（如 `10000` 参数错误、`10020` 缺少 token、`10021` token 无效、`10001` 服务内部错误），`err_msg` 给出可读提示；HTTP 状态码通常为 `200`，鉴权失败等场景为 `401`。

### 4.4 项目目录结构（以当前工程为准）

本工程采用分层架构，但目录命名按现有工程习惯组织。逻辑分层与目录的对应关系如下：

| 逻辑层次 | 对应目录 / 文件 | 说明 |
| --- | --- | --- |
| 表现层 | `router/`、`web/`、`internal/controller/` | 路由注册、统一响应封装、中间件、HTTP Controller |
| 业务层 | `internal/service/` | 认证、采集、清洗、画像、营销、配置等核心服务 |
| 领域层 / 数据访问层 | `model/` | 领域实体、Repository 接口与 MySQL 实现、Redis 缓存封装 |
| 基础设施层 | `config/`、`utils/`、`web/middleware/`、`model/db.go` | 配置加载、日志、JWT/RBAC、连接池、缓存 |
| 程序入口 | `main.go` | 初始化依赖、启动 Gin HTTP 服务 |

具体目录结构如下：

```
E-Commerce-Marketing/
├── go.mod
├── go.sum
├── main.go                            # 程序入口：初始化依赖、启动 HTTP 服务
├── config/
│   ├── config.go                      # 配置加载（YAML → 结构体）
│   └── config.yaml                    # MySQL / Redis / JWT 密钥等配置
├── utils/
│   └── logger.go                      # zap 结构化日志等通用工具
├── web/
│   ├── handler_wrapper.go             # 统一 JSON 响应封装 {status, err_code, err_msg, data}
│   └── middleware/
│       ├── trace.go                   # 请求追踪与访问日志
│       ├── cors.go                    # 跨域中间件（开发阶段前端直连后端时使用）
│       └── ...                        # JWT 鉴权、RBAC 权限、限流等中间件
├── router/
│   └── router.go                      # 路由注册：URL → Controller
├── internal/
│   ├── controller/                    # 表现层：HTTP Controller（按业务拆分）
│   └── service/                       # 业务层：认证/采集/清洗/画像/营销/配置服务
├── model/
│   ├── db.go                          # MySQL 连接池初始化
│   ├── cache.go                       # Redis 客户端与缓存封装（待实现）
│   └── ...                            # 领域实体、Repository 接口与 MySQL 实现
└── docs/
    ├── api/                           # 接口说明文档
    │   ├── song_recommend.md
    │   ├── user_login.md
    │   └── goods_list.md
    ├── design.md                      # 本设计文档
    ├── schema.sql                     # 建库建表脚本（待编写）
    └── images/
        └── er.png                     # ER 图
```

> 说明：`web/middleware/` 中的 JWT/RBAC 等中间件、`model/` 中的 Repository 与缓存实现、以及 `docs/schema.sql` 将随实现阶段逐步补充；目录命名不影响第 4.1~4.3 节定义的分层原则与接口交互方式。

**独立前端仓**（与后端仓分离，单独构建部署）：

```
ecommerce-marketing-web/               # 前端独立仓
├── src/
│   ├── api/                           # 封装 /api 请求，统一携带 JWT
│   ├── views/                         # 页面：登录/采集/画像/营销/配置
│   ├── router/                        # 路由与权限守卫（按角色控制菜单）
│   └── utils/                         # Token 存储、工具函数
├── public/
├── dist/                              # 构建产物，由 Nginx 静态托管
├── package.json
└── vite.config.js                     # 开发期可配代理指向后端
```

---

## 5. 认证与权限设计（重点）

### 5.1 认证方案（JWT + bcrypt）

采用前后端分离架构，使用 **JWT 无状态认证**：

1. 用户在 Web 页面输入用户名、密码；
2. 后端查询 `sys_user` 表，取出密码哈希；
3. 使用 `bcrypt.CompareHashAndPassword` 比对，失败则返回错误（不提示具体是用户名错还是密码错）；
4. 校验通过后生成 JWT，Payload 包含：用户 ID、用户名、角色 ID、过期时间 `exp`；
5. 使用配置文件中的密钥（HMAC-SHA256）签名，返回 Token；
6. 前端保存 Token，后续请求在 HTTP Header 携带 `Authorization: Bearer <token>`；
7. 中间件解析并验证 Token（签名 + 过期时间），解析出的用户信息放入请求上下文，供业务层使用。

> 安全要点：密码**只存 bcrypt 哈希**；JWT 密钥外置到配置文件，不硬编码；Token 设置过期时间；采集接口使用独立 API Key，不走用户登录体系。

### 5.2 授权模型（RBAC）

采用经典的 **用户—角色—权限** 三级模型：

```mermaid
erDiagram
    SYS_USER }o--|| SYS_ROLE : "拥有角色"
    SYS_ROLE }o--o{ SYS_PERMISSION : "拥有权限"
    SYS_USER ||--o{ AUDIT_LOG : "产生操作"
```

- 一个用户属于一个角色；
- 一个角色拥有多个权限（权限用标识串表示，如 `profile:generate`、`campaign:create`、`config:edit`）；
- 中间件根据请求路径与方法映射到所需权限，检查当前用户角色是否具备，不具备返回 403。

### 5.3 权限矩阵

| 功能 | admin | analyst | operator | viewer | 外部系统 |
| --- | :---: | :---: | :---: | :---: | :---: |
| 登录 | ✓ | ✓ | ✓ | ✓ | — |
| 数据采集（API） | ✓ | ✓ | — | — | ✓（API Key） |
| CSV 导入 / Mock 生成 | ✓ | ✓ | — | — | — |
| 数据清洗 | ✓ | ✓ | — | — | — |
| 画像生成 | ✓ | ✓ | — | — | — |
| 画像查询 | ✓ | ✓ | ✓ | ✓ | — |
| 人群筛选 | ✓ | ✓ | ✓ | ✓ | — |
| 营销活动管理 | ✓ | — | ✓ | — | — |
| 效果统计 | ✓ | — | ✓ | ✓ | — |
| 标签/营销规则配置 | ✓ | ✓ | — | — | — |
| 用户与角色管理 | ✓ | — | — | — | — |
| 审计日志 | ✓ | — | — | — | — |

### 5.4 登录时序图

```mermaid
sequenceDiagram
    participant U as 用户(Web)
    participant API as API/中间件
    participant AS as 认证服务
    participant AR as AuthRepository
    participant DB as MySQL

    U->>API: POST /api/auth/login (用户名, 密码)
    API->>AS: Login(username, password)
    AS->>AR: FindByUsername(username)
    AR->>DB: SELECT sys_user WHERE username=?
    DB-->>AR: 用户记录(含密码哈希, 角色ID)
    AR-->>AS: 用户记录
    AS->>AS: bcrypt 比对密码
    alt 密码错误
        AS-->>API: 认证失败
        API-->>U: 401 用户名或密码错误
    else 密码正确
        AS->>AS: 生成 JWT(用户ID, 角色ID, exp)
        AS->>AR: 记录登录审计日志
        AR->>DB: INSERT audit_log
        AS-->>API: Token
        API-->>U: 200 {token, 用户信息}
    end
```

### 5.5 权限校验时序图

```mermaid
sequenceDiagram
    participant U as 用户(Web)
    participant MW as 鉴权中间件
    participant H as Handler
    participant S as 业务服务
    participant DB as MySQL

    U->>MW: 请求 /api/profile/generate (Bearer Token)
    MW->>MW: 解析 JWT(验签, 检查 exp)
    alt Token 无效或过期
        MW-->>U: 401 未登录/登录已过期
    else Token 有效
        MW->>MW: 取角色ID, 检查是否具备 profile:generate 权限
        alt 无权限
            MW-->>U: 403 无操作权限
        else 有权限
            MW->>H: 放入用户上下文, 放行
            H->>S: Generate()
            S->>DB: 业务读写
            S-->>H: 结果
            H-->>U: 200 {code:0, data}
        end
    end
```

### 5.6 安全措施汇总

| 措施 | 实现方式 |
| --- | --- |
| 密码存储 | bcrypt 加盐哈希，禁止明文 |
| Token 签名 | HMAC-SHA256，密钥来自配置文件 |
| Token 过期 | JWT `exp` 声明，如 24 小时 |
| 越权防护 | RBAC 中间件，按权限标识放行 |
| 采集鉴权 | 独立 API Key，与调用方绑定 |
| 审计 | 关键操作写 `audit_log`（操作人、时间、动作、IP） |
| 输入校验 | Handler 层参数校验，非法输入返回 400 |

### 5.7 Redis 缓存设计

Redis 在本系统中只承担**缓存与状态**职责，不替代 MySQL 做持久化。聚焦三类用途：

#### （1）Key 设计

| Key 模式 | 值 | TTL | 用途 |
| --- | --- | --- | --- |
| `profile:{userID}` | 用户画像 JSON（基础信息 + 标签列表） | 30 分钟 | 画像查询缓存，命中直接返回 |
| `config:tag_rules` | 启用的标签规则列表 JSON | 1 小时 | 规则缓存，改配置时主动更新 |
| `auth:fail:{username}` | 登录失败次数 | 15 分钟 | 防暴力破解，达阈值锁定 |
| `auth:blacklist:{tokenHash}` | 1（标记已登出） | 与 Token 剩余有效期一致 | 支持主动登出/强制下线 |
| `collect:batch:{batchNo}` | 1（标记已处理） | 24 小时 | 采集幂等，防重复提交 |

#### （2）缓存读写策略（Cache-Aside）

**查询流程**：先查 Redis → 命中则返回；未命中则查 MySQL → 计算结果写入 Redis（设 TTL）→ 返回。

**更新流程**：画像重新生成 / 规则修改后，主动删除对应 Key，下次查询自动回填，保证数据新鲜。

```mermaid
graph LR
    Q[查询请求] --> R{命中 Redis?}
    R -->|是| RET[直接返回缓存数据]
    R -->|否| M[查 MySQL]
    M --> W[回填 Redis 并设 TTL]
    W --> RET
```

> 纯文本版：`查询 → 查 Redis → 命中则返回 / 未命中则查 MySQL → 回填 Redis → 返回`。

#### （3）为什么这三个场景值得用 Redis

- **画像缓存**：画像生成涉及多表 JOIN + 聚合，是最高频的查询，缓存收益最大；
- **规则缓存**：规则不常变但每次画像计算都要读，缓存后实现热加载、免重启；
- **会话增强**：弥补 JWT 无状态无法主动失效的短板，是工业界标准做法。

---

## 6. 数据库设计

### 6.1 ER 图

```mermaid
erDiagram
    SYS_USER ||--o{ USER_BEHAVIOR : "产生(业务用户)"
    SYS_USER ||--o{ SYS_USER : "由管理员创建"
    SYS_ROLE ||--o{ SYS_USER : "分配给"
    SYS_ROLE ||--o{ SYS_PERMISSION : "包含"
    USERS ||--o{ RAW_BEHAVIOR : "产生"
    USERS ||--o{ USER_BEHAVIOR : "产生"
    USERS ||--o{ USER_TAG : "拥有"
    TAG_RULE ||--o{ USER_TAG : "生成"
    USERS ||--o{ CAMPAIGN_TARGET : "被选中"
    MARKETING_CAMPAIGN ||--o{ CAMPAIGN_TARGET : "包含"
    SYS_USER ||--o{ AUDIT_LOG : "操作"
```

> 说明：`SYS_USER` 是系统登录账号（管理员/分析师/运营等），`USERS` 是被分析的电商消费者，二者是完全不同的实体，切勿混淆。

### 6.2 数据表详细设计

#### （1）业务数据表

**`users` 电商用户表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK, AUTO_INCREMENT | 用户 ID |
| `name` | VARCHAR(64) | NOT NULL | 用户昵称 |
| `phone` | VARCHAR(20) | UNIQUE | 手机号 |
| `email` | VARCHAR(64) | — | 邮箱 |
| `city` | VARCHAR(32) | — | 所在城市 |
| `level` | TINYINT | DEFAULT 1 | 会员等级 |
| `register_time` | DATETIME | NOT NULL | 注册时间 |
| `created_at` | DATETIME | DEFAULT NOW | 创建时间 |

**`raw_behavior` 原始行为表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK, AUTO_INCREMENT | 主键 |
| `batch_no` | VARCHAR(32) | INDEX | 采集批次号 |
| `user_id` | BIGINT | NOT NULL, FK→users | 用户 ID |
| `behavior_type` | VARCHAR(16) | NOT NULL | view/favorite/cart/purchase |
| `item_id` | VARCHAR(64) | — | 商品 ID |
| `amount` | DECIMAL(10,2) | — | 金额 |
| `event_time` | DATETIME | NOT NULL | 行为时间 |
| `source` | VARCHAR(16) | — | app/csv/mock |
| `created_at` | DATETIME | DEFAULT NOW | 入库时间 |

**`user_behavior` 清洗行为表**：字段与原始表类似，增加 `is_valid`、`clean_batch` 字段，去掉 `source` 依赖，用于画像计算。

**`tag_rule` 标签规则表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK | 主键 |
| `rule_name` | VARCHAR(64) | NOT NULL | 规则名称，如"高价值客户" |
| `condition_expr` | VARCHAR(255) | NOT NULL | 条件表达式，如 `total_amount>=5000` |
| `priority` | INT | DEFAULT 0 | 优先级 |
| `enabled` | TINYINT | DEFAULT 1 | 是否启用 |

**`user_tag` 用户标签表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK | 主键 |
| `user_id` | BIGINT | FK→users | 用户 ID |
| `tag_name` | VARCHAR(64) | NOT NULL | 标签名 |
| `weight` | DECIMAL(5,2) | DEFAULT 1 | 标签权重 |
| `update_time` | DATETIME | — | 更新时间 |

**`marketing_campaign` 营销活动表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK | 主键 |
| `campaign_name` | VARCHAR(64) | NOT NULL | 活动名称 |
| `target_condition` | VARCHAR(255) | NOT NULL | 目标人群条件（标签组合） |
| `content` | VARCHAR(255) | — | 营销内容 |
| `status` | TINYINT | DEFAULT 0 | 0草稿 1进行中 2已结束 |
| `start_time` / `end_time` | DATETIME | — | 起止时间 |
| `created_by` | BIGINT | FK→sys_user | 创建人 |

**`campaign_target` 活动目标表**

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | BIGINT | PK | 主键 |
| `campaign_id` | BIGINT | FK→campaign | 活动 ID |
| `user_id` | BIGINT | FK→users | 目标用户 |
| `push_status` | TINYINT | DEFAULT 0 | 0待推送 1已推送 2已转化 |

#### （2）认证授权与系统表

**`sys_user` 系统账号表**：`id`, `username`(UNIQUE), `password_hash`(bcrypt), `real_name`, `role_id`(FK→sys_role), `status`, `created_at`

**`sys_role` 角色表**：`id`, `role_code`(admin/analyst/operator/viewer), `role_name`, `description`

**`sys_permission` 权限表**：`id`, `perm_code`(如 `profile:generate`), `perm_name`, `description`

**`role_permission` 角色权限关联表**：`role_id`, `permission_id`（联合主键）

**`sys_config` 系统配置表**：`id`, `config_key`(UNIQUE), `config_value`, `remark`

**`audit_log` 审计日志表**：`id`, `user_id`, `action`, `target`, `ip`, `created_at`

### 6.3 索引设计

| 表 | 索引 | 用途 |
| --- | --- | --- |
| `raw_behavior` | `idx_batch(batch_no)`, `idx_user_time(user_id, event_time)` | 批次查询、按用户查行为 |
| `user_behavior` | `idx_user_type(user_id, behavior_type)` | 画像聚合计算 |
| `user_tag` | `idx_tag(tag_name)`, `idx_user(user_id)` | 人群筛选、画像查询 |
| `campaign_target` | `idx_campaign(campaign_id)`, `idx_user(user_id)` | 活动效果统计 |
| `sys_user` | `uk_username(username)` | 登录查询 |

---

## 7. 核心流程设计

### 7.1 数据采集流程

**流程说明**：外部系统或页面发起采集请求 → 网关统一校验 → 合法数据写入原始表并记录批次 → 触发清洗服务 → 返回采集结果（成功数/失败数）。

```mermaid
flowchart LR
    A["外部埋点 / CSV / Mock"] --> B["数据接入网关"]
    B --> C{"字段校验"}
    C -->|不通过| D["记录错误日志<br/>返回失败明细"]
    C -->|通过| E["写入 raw_behavior<br/>生成批次号"]
    E --> F["标记批次状态=已采集"]
    F --> G["触发清洗分析"]
    G --> H["返回采集结果"]
```

### 7.2 数据清洗与分析流程

**流程说明**：读取原始表 → 去重（相同用户+商品+时间+行为）→ 过滤无效记录（用户不存在、金额异常、时间非法）→ 按用户与行为类型分类统计 → 写入清洗表。

```mermaid
flowchart LR
    A["读取 raw_behavior"] --> B["去重处理"]
    B --> C["过滤无效记录"]
    C --> D["按用户/行为类型<br/>分类统计"]
    D --> E["写入 user_behavior"]
    E --> F["更新批次状态=已清洗"]
```

### 7.3 用户画像生成流程

**流程说明**：加载启用的标签规则 → 读取清洗后行为数据 → 对每个用户逐规则计算 → 生成/更新标签 → 提供画像查询。

```mermaid
flowchart LR
    A["加载启用的 tag_rule"] --> B["读取 user_behavior"]
    B --> C["按用户逐规则计算"]
    C --> D{"命中规则?"}
    D -->|是| E["生成/更新 user_tag"]
    D -->|否| F["跳过"]
    E --> G["画像查询可用"]
```

### 7.4 精准营销流程

**流程说明**：运营人员创建活动并选择标签条件 → 系统按条件筛选目标用户 → 生成目标清单 → 模拟执行推送 → 统计触达与转化效果。

```mermaid
flowchart LR
    A["创建营销活动"] --> B["选择标签筛选条件"]
    B --> C["查询匹配用户"]
    C --> D["写入 campaign_target"]
    D --> E["模拟推送<br/>更新push_status"]
    E --> F["统计活动效果"]
```

### 7.5 登录与权限流程

见 5.4 登录时序图与 5.5 权限校验时序图：用户输入密码 → bcrypt 校验 → 签发 JWT → 中间件验签与权限判断 → 放行或拒绝。

---

## 8. 时序图设计

### 8.1 数据采集时序图

```mermaid
sequenceDiagram
    participant 外部 as 外部系统/Web
    participant API as API 表现层
    participant MW as 鉴权中间件
    participant CS as 采集服务
    participant RP as Repository
    participant DB as MySQL

    外部->>API: POST /api/collect (API Key + 行为数据)
    API->>MW: 校验 API Key
    MW-->>API: 通过
    API->>CS: Collect(batch)
    CS->>CS: 字段校验
    CS->>RP: SaveRaw(batch)
    RP->>DB: INSERT raw_behavior (事务)
    DB-->>RP: OK
    CS->>RP: 更新批次状态
    CS-->>API: 采集结果(成功数/失败数)
    API-->>外部: 200 {code:0, data}
```

### 8.2 数据清洗时序图

```mermaid
sequenceDiagram
    participant 分析师 as 分析师(Web)
    participant API as API
    participant CLN as 清洗服务
    participant RP as Repository
    participant DB as MySQL

    分析师->>API: POST /api/data/clean
    API->>CLN: Clean()
    CLN->>RP: 读取 raw_behavior
    RP->>DB: SELECT
    DB-->>RP: 原始记录
    CLN->>CLN: 去重/过滤/统计
    CLN->>RP: 写入 user_behavior
    RP->>DB: INSERT
    CLN-->>API: 清洗结果
    API-->>分析师: 完成
```

### 8.3 用户画像生成时序图

```mermaid
sequenceDiagram
    participant 用户 as 分析师(Web)
    participant API as API
    participant PS as 画像服务
    participant RE as 标签规则引擎
    participant RP as Repository
    participant DB as MySQL

    用户->>API: POST /api/profile/generate
    API->>PS: Generate()
    PS->>RP: 加载 tag_rule(enabled=1)
    RP->>DB: SELECT tag_rule
    DB-->>RP: rules
    PS->>RP: 读取 user_behavior
    RP->>DB: SELECT user_behavior
    DB-->>RP: behaviors
    PS->>RE: Evaluate(behaviors, rules)
    RE-->>PS: 用户标签集合
    PS->>RP: 保存 user_tag
    RP->>DB: INSERT/UPDATE user_tag
    DB-->>RP: OK
    PS-->>API: 生成结果
    API-->>用户: 完成
```

### 8.4 精准营销时序图

```mermaid
sequenceDiagram
    participant 运营 as 运营人员(Web)
    participant API as API
    participant MS as 营销服务
    participant PS as 画像服务
    participant RP as Repository
    participant DB as MySQL

    运营->>API: POST /api/campaign (标签条件)
    API->>MS: CreateCampaign(condition)
    MS->>PS: 按标签筛选用户
    PS->>RP: 查询 user_tag JOIN users
    RP->>DB: SELECT
    DB-->>RP: 用户列表
    PS-->>MS: 目标用户
    MS->>RP: 保存活动与目标人群
    RP->>DB: INSERT campaign / campaign_target
    DB-->>RP: OK
    MS-->>API: 活动ID
    API-->>运营: 创建成功
```

---

## 9. 接口设计（RESTful API）

### 9.1 认证接口

| 方法 | 路径 | 说明 | 权限 |
| --- | --- | --- | --- |
| POST | `/api/auth/login` | 用户登录，返回 JWT | 公开 |
| GET | `/api/auth/profile` | 获取当前登录用户信息 | 已登录 |

### 9.2 数据采集与清洗接口

| 方法 | 路径 | 说明 | 权限 |
| --- | --- | --- | --- |
| POST | `/api/collect` | 采集行为数据（批量 JSON） | `data:collect`（外部系统用 API Key） |
| POST | `/api/data/import` | CSV 文件导入 | `data:collect` |
| POST | `/api/data/mock` | 生成模拟数据 | `data:collect` |
| POST | `/api/data/clean` | 执行数据清洗与分析 | `data:clean` |

### 9.3 画像接口

| 方法 | 路径 | 说明 | 权限 |
| --- | --- | --- | --- |
| POST | `/api/profile/generate` | 生成用户画像 | `profile:generate` |
| GET | `/api/profile/:userID` | 查询用户画像 | `profile:view` |
| GET | `/api/users/by-tag?tag=...` | 按标签筛选用户 | `profile:view` |

### 9.4 营销接口

| 方法 | 路径 | 说明 | 权限 |
| --- | --- | --- | --- |
| POST | `/api/campaign` | 创建营销活动 | `campaign:create` |
| GET | `/api/campaign` | 活动列表 | `campaign:view` |
| POST | `/api/campaign/:id/push` | 模拟执行推送 | `campaign:create` |
| GET | `/api/campaign/:id/result` | 活动效果统计 | `campaign:view` |

### 9.5 配置与系统接口

| 方法 | 路径 | 说明 | 权限 |
| --- | --- | --- | --- |
| GET/POST/PUT/DELETE | `/api/config/rules` | 标签规则管理 | `config:edit` |
| GET/POST | `/api/config/system` | 系统参数配置 | `config:edit` |
| GET/POST | `/api/admin/users` | 用户与角色管理 | `admin:user` |
| GET | `/api/admin/audit-logs` | 审计日志查询 | `admin:audit` |

### 9.6 统一响应与错误码

所有接口统一使用 `web/handler_wrapper.go` 中的 `FinalResponse`：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | int | 业务状态：`1` 成功，`0` 失败 |
| `err_code` | int | 业务错误码，成功时为 `0`，失败时见下表 |
| `err_msg` | string | 提示信息，成功时通常为 `ok` |
| `data` | object / array / null | 业务数据；代码中使用 `omitempty`，失败时可缺失 |

**成功响应**：

```json
{
  "status": 1,
  "err_code": 0,
  "err_msg": "ok",
  "data": { "batchNo": "B202611230001", "success": 100, "failed": 0 }
}
```

**失败响应**：

```json
{
  "status": 0,
  "err_code": 10021,
  "err_msg": "token 无效或已过期"
}
```

**错误码约定**：

| 错误码 | 常量名 | 含义 |
| --- | --- | --- |
| `1000` | `ErrcodeMockError` | mock 失败默认码 |
| `1001` | `ErrcodeMockSuccess` | mock 成功默认码 |
| `10000` | `ErrCodeParamBind` | 请求参数绑定或校验失败 |
| `10001` | `ErrCodeInternal` | 服务内部错误 |
| `10020` | `ErrCodeTokenMissing` | 请求缺少 token |
| `10021` | `ErrCodeTokenInvalid` | token 无效或已过期 |

HTTP 状态码通常为 `200`；鉴权失败等场景为 `401`。错误码定义以 `utils/errcode/code.go` 为准，新增业务错误码时需同步更新 `code.go` 与 `code_msg.go`，接口文档编写以 `docs/api/spec.md` 为准。

---

## 10. 非功能性设计

### 10.1 日志设计

- **访问日志**：中间件记录请求方法、路径、耗时、状态码；
- **错误日志**：采集校验失败、数据库异常等记录详细信息与上下文；
- **审计日志**：登录、规则修改、活动创建等关键操作写入 `audit_log`，包含操作人、时间、IP。

### 10.2 异常处理

- Handler 层统一 `recover`，避免 panic 导致服务退出；
- 业务错误使用自定义错误类型，映射为统一错误码与可读消息；
- 数据库操作失败返回 `10001`（`ErrCodeInternal`），并记录日志，不向前端暴露 SQL 细节。

### 10.3 配置管理

`config/config.yaml` 示例结构：

```yaml
server:
  port: 8080
mysql:
  host: 127.0.0.1
  port: 3306
  database: ecommerce_marketing
  user: root
  password: "******"
  max_open_conns: 20
redis:
  host: 127.0.0.1
  port: 6379
  password: ""
  db: 0
  pool_size: 20
jwt:
  secret: "your-secret-key"
  expire_hours: 24
collect:
  max_batch_size: 10000
  api_key: "external-system-key"
```

---

## 11. 测试方案（黑盒测试）

> 黑盒测试不关注内部代码，只从接口与页面输入/输出验证功能正确性。

### 11.1 功能测试用例

| 编号 | 测试对象 | 输入 | 预期输出 | 覆盖需求 |
| --- | --- | --- | --- | --- |
| TC-01 | 用户登录 | 正确用户名密码 | 200，返回 JWT | FR-5 / 认证 |
| TC-02 | 用户登录 | 错误密码 | 401，提示用户名或密码错误 | 认证 |
| TC-03 | 权限控制 | viewer 调用画像生成 | 403，无操作权限 | 安全 |
| TC-04 | 数据采集 | 合法批量数据 | 成功入库，返回成功条数 | FR-1.1 |
| TC-05 | 数据采集 | 非法字段数据 | 返回失败明细，记录错误日志 | FR-1.4 |
| TC-06 | CSV 导入 | 格式正确的 CSV | 解析入库，返回统计 | FR-1.2 |
| TC-07 | Mock 生成 | 指定用户数 100 | 生成对应用户与行为 | FR-1.3 |
| TC-08 | 数据清洗 | 含重复记录的数据 | 去重后写入 user_behavior | FR-2 |
| TC-09 | 画像生成 | 高消费用户行为 | 生成"高价值客户"标签 | FR-3.2 |
| TC-10 | 画像查询 | 存在的用户 ID | 返回基本信息 + 标签列表 | FR-3.3 |
| TC-11 | 人群筛选 | 标签=高价值客户 | 返回匹配用户列表 | FR-4.1 |
| TC-12 | 营销活动 | 合法活动参数 | 创建成功，生成目标清单 | FR-4.2/4.3 |
| TC-13 | 效果统计 | 已有活动 ID | 返回触达/转化统计 | FR-4.5 |
| TC-14 | 规则配置 | 新增标签规则 | 保存成功，画像按新规则计算 | FR-5.1 |
| TC-15 | 用户管理 | 管理员创建分析师账号 | 新账号可登录且权限正确 | FR-5.4 |

### 11.2 接口测试

- 使用 Postman / curl 对全部 API 进行正常参数、边界参数、异常参数测试；
- 验证统一响应结构、状态码、错误码是否符合约定；
- 验证未携带 Token、Token 过期、越权访问三种情况均被正确拒绝。

### 11.3 性能测试

| 场景 | 数据量 | 预期 |
| --- | --- | --- |
| 批量采集 | 1 万条行为 | 成功入库，无数据丢失 |
| 画像查询 | 10 万级行为库 | 响应时间 < 2s |
| 并发访问 | 20 并发请求 | 均正常响应，无错误 |

### 11.4 页面测试

- 验证 Web 页面各功能按钮、表单、列表展示是否正常；
- 验证登录后才能访问受保护页面，退出登录后跳转登录页；
- 验证不同角色登录后看到的菜单与可执行操作符合权限矩阵。

---

## 12. 后续实现路线（本次设计阶段不含代码）

| 阶段 | 任务 | 产出 |
| --- | --- | --- |
| 1 | 建库建表，编写 SQL 脚本 | `docs/schema.sql` |
| 2 | 搭建 Go 项目骨架，实现配置加载、MySQL 与 Redis 连接池 | 可启动的空服务 |
| 3 | 实现 Repository 层与领域实体 | 数据可增删改查 |
| 4 | 实现认证服务与 JWT/RBAC 中间件，接入 Redis 会话增强 | 登录与权限可用 |
| 5 | 实现采集（API/CSV/Mock）与清洗服务 | 数据接入链路打通 |
| 6 | 实现标签引擎与画像服务，接入画像缓存 | 画像可生成可查询 |
| 7 | 实现营销服务与效果统计 | 营销闭环打通 |
| 8 | 实现配置管理与审计日志，规则缓存热加载 | 管理端可用 |
| 9 | 集成 Swagger 文档；在独立前端仓开发 Web 页面 | 前端工程可用 |
| 10 | 配置 Nginx 静态托管前端 + 反向代理后端，前后端联调 | 可演示的完整系统 |
| 11 | 编写并执行黑盒测试用例，整理测试报告 | 测试文档 |
| 12 | （可选）编写 docker-compose.yml，验证一键部署 | 部署脚本 |

---

## 附录：关键设计决策说明（答辩备查）

1. **为什么用 Go 而不是 Java？** 题目允许自主选择语言；Go 在并发处理与部署上更轻量，适合数据采集与接口服务。
2. **为什么不开发一个电商系统？** 本系统定位是营销平台，属于数据链路下游；通过标准采集接口对接上游即可，Mock 生成器仅用于演示，避免重复造轮子且更符合真实分工。
3. **为什么用 JWT + RBAC？** 前后端分离场景 JWT 无状态易扩展；RBAC 是企业通用模型，能清晰表达四类角色的权限边界。
4. **为什么要区分 raw_behavior 与 user_behavior？** 保留原始数据可追溯、可重清洗；清洗表专供画像计算，职责分离、性能更好。
5. **画像规则为什么可配置？** 运营无需改代码即可调整标签定义，体现"系统配置管理"需求，也更贴近真实系统。
6. **为什么引入 Redis？** 画像查询高频且计算重、规则每次画像都要读、JWT 无状态无法主动失效——这三点用缓存解决收益明确，是互联网后端标配，不引入 Kafka/ClickHouse 等重组件，避免过度设计。
7. **为什么 Docker 是可选的？** 部署方式不影响系统功能与技术含量；本地直接装 MySQL/Redis 即可完成开发与答辩，Docker 仅作为答辩时的一键演示加分项，不增加学习与开发负担。
8. **为什么前后端完全分离？** 前端独立仓、独立构建部署，通过 Nginx 静态托管 + 反向代理，是互联网标准部署形态；前后端同源避免跨域，职责清晰、便于独立迭代，也比"前端塞进后端仓"更贴近真实工程实践。
