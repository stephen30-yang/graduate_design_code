# 接口文档规范

本文档用于统一 `docs/api` 下接口文档的目录、命名、字段描述与返回结构。当前项目仍处于基建阶段，接口文档先以“前后端字段能对齐、接口未实现时能支持 mock 联调”为目标。

> `docs/design.md` 第 9.6 节已同步为本规范使用的返回结构，接口文档编写以本规范为准。

---

## 1. 接口文档目录编排

```text
docs/api/
├── spec.md                    # 本规范，只放规范，不放具体接口
└── interface/                 # 所有接口文档
    ├── 登录账号/
    │   ├── 用户登录.md
    │   └── 获取当前用户信息.md
    ├── 数据采集/
    │   ├── 行为数据批量上报.md
    │   └── CSV批量导入.md
    ├── 用户画像/
    │   └── 查询用户画像.md
    ├── 营销活动/
    │   └── 创建营销活动.md
    └── 公共能力/
        └── Mock数据.md
```

约定：

- `docs/api` 是接口文档根目录。
- `spec.md` 只放编写规范，不放具体接口说明。
- `interface/` 下按**业务模块**建一级目录，业务模块尽量与 `docs/design.md` 中的划分保持一致。
- 一个接口一个 `.md` 文件，文件名使用接口中文名，不使用 `接口1.md` 这类占位名称。
- 目录名和文件名统一使用中文；接口路径、字段名、错误码保持英文或代码中的原始写法。
- 如果同一接口存在多个版本，在文件名后加版本后缀，例如 `查询用户画像_v2.md`。

---

## 2. 单个接口文档范式

每个接口文档必须包含以下章节，顺序固定。没有内容的章节写 `无`，不要直接删除章节。

```text
# 接口基本信息
# 接口命名
# Header 头
# URI 参数
# Body 参数
# 返回数据
# 请求与响应示例
```

### 2.1 接口基本信息

| 字段 | 内容 |
| --- | --- |
| 接口名称 | 用户登录 |
| 隶属业务模块 | 登录账号 |
| mock 操作 | 支持 / 不支持，默认不支持 |
| 接口状态 | 设计中 / 已实现 / 已废弃 |
| 最后更新 | 2026-12-18 |

说明：

- **接口名称**：中文名称，和文件名保持一致。
- **mock 操作**：标注该接口是否支持通过 `/v1/mock_data` 获取模拟数据。
- **接口状态**：基建阶段可以写 `设计中`；后端实现完成后改为 `已实现`。

### 2.2 接口命名

| 项目 | 内容 |
| --- | --- |
| 接口标识 | `auth.login` |
| 请求方式 | `POST` |
| 接口路径 | `/api/auth/login` |
| 接口说明 | 使用用户名和密码登录，登录成功后返回 JWT |

约定：

- **接口标识**建议使用 `模块.动作` 形式，例如 `auth.login`、`profile.query`、`campaign.create`。
- **请求方式**使用大写：`GET` / `POST` / `PUT` / `PATCH` / `DELETE`。
- **接口路径**以 `/api/` 开头，路径参数使用 `:参数名`，例如 `/api/profile/:userID`。

### 2.3 Header 头

必须使用表格，格式如下：

| 参数名称 | 参数值 | 是否必须 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `Content-Type` | `application/json` | 是 | - | `application/json` | 请求体为 JSON 时填写 |
| `Authorization` | `Bearer <token>` | 否 | - | `Bearer eyJhbGciOi...` | 需要登录的接口必填 |
| `X-Trace-ID` | 字符串 | 否 | 服务端生成 | `9f3c1a...` | 链路追踪 ID，可透传 |

说明：

- 鉴权方式按接口实际约定填写；当前代码中的 `AuthMiddleware` 读取 `Authorization: Bearer <token>`，如果接口设计为 URI token，则在“URI 参数”章节写明。
- 不涉及鉴权的接口，`Authorization` 一行写 `无` 或直接省略。
- `X-Trace-ID` 由 `web/middleware/trace.go` 生成或透传，并写回响应头。

### 2.4 URI 参数

本项目不区分“Query 参数”，URL 中的参数统一称为 **URI 参数**。包括两类：

- 路径参数：URI 路径中的动态片段，例如 `/api/profile/:userID` 中的 `userID`；
- 查询参数：URI 中 `?` 后面的键值参数，例如 `/api/users?userid=1111&token=xasd` 中的 `userid` 和 `token`。

必须使用表格，格式如下：

| 参数名称 | 是否必须 | 示例 | 备注 |
| --- | --- | --- | --- |
| `userID` | 是 | `10001` | 路径参数，来自 `/api/profile/:userID` |
| `userid` | 是 | `1111` | 查询参数，来自 `?userid=1111` |
| `token` | 否 | `xasd` | 查询参数，来自 `?token=xasd`；如接口采用 Header 鉴权，则不在 URI 中填写 |

如果没有 URI 参数，写 `无`。

### 2.5 Body 参数

必须使用表格，格式如下：

| 名称 | 类型 | 是否必须 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `username` | string | 是 | - | `admin` | 用户名 |
| `password` | string | 是 | - | `123456` | 密码，文档中只写示例，不写真实密码 |

约定：

- 类型使用 `string`、`int`、`int64`、`float64`、`bool`、`array`、`object` 等通用名称。
- 嵌套对象使用点号描述，例如 `user.name`、`user.age`。
- 数组使用 `array<string>`、`array<object>` 等形式。
- 没有请求体的接口写 `无`。

### 2.6 返回数据

所有接口统一使用 `web/handler_wrapper.go` 中的 `FinalResponse` 结构：

```json
{
  "status": 1,
  "err_code": 0,
  "err_msg": "ok",
  "data": {}
}
```

字段说明：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | int | 业务状态：`1` 成功，`0` 失败 |
| `err_code` | int | 业务错误码，成功时通常为 `0`，失败时见下方错误码表 |
| `err_msg` | string | 提示信息，成功时通常为 `ok` |
| `data` | object / array / null | 业务数据；代码中使用 `omitempty`，失败时可缺失 |

约定：

- HTTP 状态码通常为 `200`；鉴权失败等场景按 `utils/errcode/code.go` 返回 `401`。
- 正常业务成功使用 `status=1`、`err_code=0`。
- 失败时 `status=0`，`err_code` 取错误码表中的值。
- `data` 的字段结构必须根据实际接口写清楚，不能只写“返回数据”。

当前错误码以 `utils/errcode/code.go` 为准：

| 错误码 | 常量名 | 含义 |
| --- | --- | --- |
| `1000` | `ErrcodeMockError` | mock 失败默认码 |
| `1001` | `ErrcodeMockSuccess` | mock 成功默认码 |
| `10000` | `ErrCodeParamBind` | 请求参数绑定或校验失败 |
| `10001` | `ErrCodeInternal` | 服务内部错误 |
| `10020` | `ErrCodeTokenMissing` | 请求缺少 token |
| `10021` | `ErrCodeTokenInvalid` | token 无效或已过期 |

新增业务错误码时，必须同步更新 `utils/errcode/code.go` 和 `utils/errcode/code_msg.go`，并在接口文档中列出。

### 2.7 请求与响应示例

每个接口至少提供一个**成功响应示例**；失败分支较多时，补充常见失败示例。

成功示例：

```json
{
  "status": 1,
  "err_code": 0,
  "err_msg": "ok",
  "data": {
    "token": "eyJhbGciOi...",
    "user_id": 10001
  }
}
```

失败示例：

```json
{
  "status": 0,
  "err_code": 10000,
  "err_msg": "请求参数错误"
}
```

---

## 3. mock 操作规范

### 3.1 目的

当前后端接口尚未全部实现。为了避免前端在页面里写死数据，约定提供一个统一的 mock 接口，让前端在后端接口未完成时也能按既定字段联调。

mock 接口的目标：

- 可以接受任意接口，不管该接口后端是否已经实现；
- 根据前端在 `resp_template` 中传入的类型标识符，生成对应字段的默认值；
- 外层响应仍使用统一返回结构，变化的只有 `data`；
- 支持“返回成功”和“返回失败”两种标准模式。

### 3.2 mock 接口

| 项目 | 内容 |
| --- | --- |
| 接口路径 | `/v1/mock_data` |
| 请求方式 | `POST`，具体以最终实现为准 |
| 隶属业务模块 | 公共能力 |
| 状态 | 设计中 |

建议请求体：

| 字段 | 类型 | 是否必须 | 默认值 | 示例 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `target_path` | string | 是 | - | `/api/auth/login` | 要 mock 的目标接口路径 |
| `target_method` | string | 否 | - | `POST` | 目标接口请求方式 |
| `mock_mode` | string | 否 | `success` | `success` / `error` | mock 返回模式 |
| `resp_template` | object | 是 | - | `{"token":"$string"}` | 目标接口的响应结构，前端把 resp 当成 req 传入，字段值必须带 3.3 规定的类型标识符 |

请求示例：

```json
{
  "target_path": "/api/auth/login",
  "target_method": "POST",
  "mock_mode": "success",
  "resp_template": {
    "token": "$string",
    "user_id": "$number",
    "created_at": "$datetime",
    "tags": "$array<string>",
    "profile": {
      "nickname": "$string",
      "age": "$number"
    }
  }
}
```

### 3.3 mock 默认值规则

后端统一规定类型标识符。前端在 `resp_template` 中传字段时，**必须在字段值上带上标识符**，后端根据标识符生成默认值，而不是直接使用前端传的值。

| 字段类型 | 标识符 | 默认值 |
| --- | --- | --- |
| `string` | `$string` | `""` |
| `int` / `int64` / `float64` | `$number` | `0` |
| `bool` | `$bool` | `false` |
| `array` | `$array` | `[]` |
| `object` | `$object` | `{}`；如果传的是嵌套对象，则按字段递归生成 |
| 时间 / 日期字符串 | `$datetime` | `"2026-01-01 00:00:00"` |

补充约定：

- 数组可以写成 `$array<string>`、`$array<number>`、`$array<object>`，后端按 `$array` 前缀识别，默认返回 `[]`。
- 如果想让后端递归生成对象，前端传嵌套对象即可，对象内的字段值继续使用标识符，例如 `{"profile":{"nickname":"$string","age":"$number"}}`。
- 如果只传 `$object` 而没有内部结构，后端返回 `{}`。
- 未带标识符的字段，后端统一按 `$string` 处理；建议在前端传参时全部带上标识符，避免 mock 结果不符合预期。

### 3.4 mock 响应示例

成功模式：

```json
{
  "status": 1,
  "err_code": 1001,
  "err_msg": "mock success",
  "data": {
    "token": "",
    "user_id": 0,
    "created_at": "2026-01-01 00:00:00",
    "tags": [],
    "profile": {
      "nickname": "",
      "age": 0
    }
  }
}
```

失败模式：

```json
{
  "status": 0,
  "err_code": 1000,
  "err_msg": "mock error"
}
```

说明：

- `1001`、`1000` 是 mock 专用码，仅用于标识 mock 成功 / 失败，不参与正常业务错误码判断。
- 前端传的是类型标识符，后端返回的 `data` 是标识符对应的默认值，不会把 `$string`、`$number` 这类标识符原样返回。
- 前端联调时按 `status` 判断成功失败；`err_code` 用于识别是否来自 mock。
- 如果后续调整 mock 实现，必须同步更新本节和 `utils/errcode/code.go`。

---

## 4. 编写检查清单

写完一个接口文档后，逐项检查：

- [ ] 文档位于 `interface/<业务模块>/` 下；
- [ ] 一个接口一个文件，文件名是接口中文名；
- [ ] 七个章节齐全，空章节写 `无`；
- [ ] Header、URI、Body 参数都使用表格；URI 参数统一包含路径参数和 `?key=value` 参数；
- [ ] token 的传递位置已写明：Header 鉴权写在 Header，URI 鉴权写在 URI 参数；
- [ ] 返回结构与 `FinalResponse` 一致；
- [ ] 错误码来自 `utils/errcode/code.go`，没有随意编造；
- [ ] `data` 字段结构写清楚，没有只写“返回数据”；
- [ ] mock 支持状态已标注；
- [ ] mock 请求的 `resp_template` 中，每个字段都带了 3.3 规定的类型标识符；
- [ ] 请求与响应示例至少各有一个成功示例。
