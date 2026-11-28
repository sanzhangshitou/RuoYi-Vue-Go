# RuoYi-Go

基于 **Go（Gin + GORM）** 重写的 [RuoYi-Vue](https://gitee.com/y_project/RuoYi-Vue) 3.9.2 后台管理框架后端。
接口路径、权限标识、数据表结构与 Java 版保持一致，可直接对接 RuoYi-Vue3 前端。

## 功能特性

- **登录认证**：JWT（HS512）+ Redis 会话（30 分钟过期、剩余 20 分钟自动续期）、图形验证码、密码错误锁定
- **系统管理**：用户、角色、菜单、部门、岗位、字典、参数、通知公告（含已读记录）、个人信息
- **数据权限**：全部 / 自定义 / 本部门 / 本部门及以下 / 仅本人 五种范围
- **系统监控**：在线用户（含强退）、操作日志、登录日志
- **通用能力**：Excel 导入导出、文件上传下载、头像上传
- **中间件**：鉴权、权限校验、操作日志、防重复提交、限流、XSS 过滤、CORS

## 技术栈

| 能力 | 实现 |
|---|---|
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) |
| 配置 | [godotenv](https://github.com/joho/godotenv) 解析 `.env` + `config/*.go` 默认值 |
| ORM | [GORM](https://gorm.io/) + MySQL |
| 缓存 / 会话 | [go-redis](https://github.com/redis/go-redis) |
| 认证 | [golang-jwt](https://github.com/golang-jwt/jwt)（HS512） |
| 密码 | bcrypt（与 Java `BCryptPasswordEncoder` 互通） |
| 验证码 | base64Captcha（math / char） |
| Excel | [excelize](https://github.com/qax-os/excelize) |
| 日志 | zap + lumberjack |

## 目录结构

```
.
├── app
│   ├── Entities             # 视图对象（RouterVo / OnlineUser…）
│   ├── Http
│   │   ├── Controllers      # Common / Monitor / System
│   │   └── Middleware       # 认证、权限、操作日志、限流、XSS、CORS
│   ├── Infrastructure       # 外部资源适配（db / redisx / captcha / excel / fileutil）
│   ├── Models               # GORM 模型
│   ├── Repositories         # 数据访问层
│   ├── Services             # 业务逻辑（Auth / System / Monitor / Async）
│   └── Support              # 通用支撑组件（response / exception / page / i18n / logger / identity / netx / useragent / text）
├── bootstrap                # 应用启动引导
├── config                   # Go 配置（types / defaults / load / env）
├── database/sql             # 初始化 SQL（表结构与初始数据）
├── routes                   # 路由注册（web / system / monitor / common）
├── .env.example             # 配置模板
├── go.mod
└── main.go
```

## 快速开始

**环境要求**：Go 1.24+、MySQL 5.7+、Redis 5+

```bash
# 1. 准备配置（按需修改数据库 / Redis 连接）
cp .env.example .env          # Windows: copy .env.example .env

# 2. 初始化数据库
mysql -u root -p < database/sql/ry_20260417.sql
mysql -u root -p < database/sql/quartz.sql

# 3. 安装依赖并启动
go mod download
go run main.go
```

启动后访问 `http://localhost:8080`，默认账号：`admin / admin123`。

> 若本机 Go 的 GOROOT 标准库不完整，`go.mod` 已声明 `toolchain go1.27.4`，构建时会自动下载完整工具链。

## 配置说明

配置优先级（后者覆盖前者）：

```
config/*.go 默认值  →  项目根目录 .env（godotenv 解析）  →  操作系统环境变量
```

`.env` 不存在时静默使用默认值；已存在的系统环境变量不会被 `.env` 覆盖。

常用配置项（详见 [.env.example](.env.example)）：

| 配置项 | 说明 | 默认值 |
|---|---|---|
| `SERVER_PORT` | 服务端口 | `8080` |
| `DB_HOST` / `DB_PORT` | MySQL 地址 | `localhost` / `3306` |
| `DB_DATABASE` / `DB_USERNAME` / `DB_PASSWORD` | 数据库与账号 | `ry-vue` / `root` |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_PASSWORD` | Redis 地址与密码 | `localhost` / `6379` |
| `TOKEN_SECRET` / `TOKEN_EXPIRE_TIME` | JWT 密钥 / 有效期（分钟） | `30` |
| `APP_PROFILE` | 文件上传根目录 | `D:/ruoyi/uploadPath` |
| `PASSWORD_MAX_RETRY_COUNT` / `PASSWORD_LOCK_TIME` | 密码错误次数 / 锁定时长（分钟） | `5` / `10` |

## 接口概览

| 模块 | 路径前缀 | 说明 |
|---|---|---|
| 认证 | `/login`、`/logout`、`/getInfo`、`/getRouters`、`/captchaImage` | 登录与权限信息 |
| 用户 | `/system/user` | 增删改查、导入导出、重置密码、授权角色 |
| 角色 | `/system/role` | 增删改查、数据权限、授权用户 |
| 菜单 | `/system/menu` | 树结构、下拉树、角色菜单树 |
| 部门 | `/system/dept` | 树结构、排序、停用校验 |
| 岗位 | `/system/post` | 增删改查 |
| 字典 | `/system/dict/type`、`/system/dict/data` | 含 Redis 缓存 |
| 参数 | `/system/config` | 含 Redis 缓存 |
| 公告 | `/system/notice` | 含公告已读 |
| 个人中心 | `/system/user/profile` | 资料、改密、头像 |
| 监控 | `/monitor/*` | 在线用户、操作日志、登录日志 |
| 通用 | `/common/*` | 上传、下载 |

> 与 Webman 版本对齐：定时任务（`/monitor/job*`）、服务器监控（`/monitor/server`）、
> 缓存监控（`/monitor/cache*`）未实现，对应菜单已在前端隐藏。

## 与 Java 版的一致性

- 接口路径、权限字符串（如 `system:user:list`）、返回结构（`code/msg/data/rows/total`）一致
- Redis key 一致：`login_tokens:`、`captcha_codes:`、`sys_config:`、`sys_dict:` 等
- 未实现项（代码生成器、Druid 监控页、Swagger、动态多数据源等）及行为差异见 [todo.md](todo.md)

## 开发与验证

```bash
gofmt -l .        # 格式检查（应无输出）
go build ./...    # 编译
go vet ./...      # 静态检查
go test ./...     # 单元测试
```

## 致谢与许可

本项目基于 [RuoYi-Vue](https://gitee.com/y_project/RuoYi-Vue)（MIT License，Copyright (c) 2018 ruoyi）重写，感谢原作者。

本项目采用 [MIT License](LICENSE) 开源。
