# RuoYi-Go 重写进度与说明

将 RuoYi-Vue-Java 3.9.2 用 Go（Gin + GORM）重写，分层布局参考 Laravel：
`app/Http/Controllers`、`app/Http/Middleware`、`app/Models`、`app/Repositories`、`app/Services`、
`app/Entities`、`app/Console`、`app/Support`（通用组件）、`app/Infrastructure`（外部资源适配）、
`routes/`、`bootstrap/`、`config/`、`database/sql`。

## 技术选型对照

| Java 组件 | Go 实现 |
|---|---|
| Spring Boot + Spring MVC | gin |
| MyBatis + PageHelper | GORM + `app/Support/page` 分页封装 |
| Spring Security + JWT (HS512) | gin 中间件 + `golang-jwt/jwt/v5`（密钥与 Java 完全一致：SHA512(secret)） |
| Redis (Lettuce) | `go-redis/v9`（`app/Infrastructure/redisx`） |
| Kaptcha 验证码 | `base64Captcha`（math/char，逻辑同 KaptchaTextCreator） |
| POI Excel | `excelize`（`app/Infrastructure/excel`，`excel:"列名"` 标签替代 @Excel） |
| Quartz 定时任务 | 自研秒级调度器 `app/Console`（cron 解析兼容 Quartz 语法）+ `sys_job` 持久化 |
| oshi 服务器监控 | gopsutil/v3 + Go runtime（JVM 字段名保留以兼容前端） |
| AOP @Log / @DataScope / @RateLimiter / @RepeatSubmit | gin 中间件 + Service 层 SQL 片段拼接 |
| AsyncManager 线程池 | goroutine（日志先构建快照再异步落库） |
| i18n messages.properties | `app/Support/i18n` 内嵌消息表（key 与 Java 一致） |
| BCrypt 密码 | `golang.org/x/crypto/bcrypt`（与 Java BCryptPasswordEncoder 互通） |

## 已完成重写的模块（全部编译 / vet / 单测通过）

1. **登录认证**：`/login`、`/logout`、`/register`、`/captchaImage`、`/getInfo`、`/getRouters`
   - JWT HS512 + Redis 会话 `login_tokens:{uuid}`（30 分钟过期、剩余 20 分钟自动续期）
   - 登录前置校验（空值/长度/IP 黑名单/验证码开关）、密码错误 5 次锁定 10 分钟
   - 密码过期提醒、初始密码提醒、路由构建（Layout/ParentView/InnerLink/内链替换全量逻辑）
2. **用户管理** `/system/user/*`（列表/导出/导入/模板/详情/增改删/重置密码/状态/授权角色/部门树）
3. **角色管理** `/system/role/*`（含数据权限 dataScope、授权用户、角色部门树、权限变更刷新在线用户）
4. **菜单管理** `/system/menu/*`（树/下拉树/角色菜单树/排序/父子循环校验/路由唯一校验）
5. **部门管理** `/system/dept/*`（树/排除子节点/排序/停用子部门校验）
6. **岗位管理** `/system/post/*`
7. **字典管理** `/system/dict/type/*`、`/system/dict/data/*`（Redis 缓存 `sys_dict:{type}` + 刷新缓存）
8. **参数管理** `/system/config/*`（缓存 `sys_config:{key}` + 刷新缓存 + configKey 查询）
9. **通知公告** `/system/notice/*`（列表/增改删/顶部公告/已读标记/批量已读/已读用户列表，含 `sys_notice_read`）
10. **个人信息** `/system/user/profile`（查询/修改/改密/头像上传，含旧头像清理与缓存刷新）
11. **监控**：登录日志、操作日志、在线用户（含强退）、服务器监控、缓存监控（info/dbSize/commandStats/键值清理）
12. **定时任务** `/monitor/job/*`、`/monitor/jobLog/*`（暂停/恢复/立即执行/cron 校验/任务日志/并发禁止）
13. **通用**：`/common/upload`、`/common/uploads`、`/common/download`、`/common/download/resource`
14. **基础设施**：CORS、XSS 过滤（仅 JSON）、防重复提交、限流、操作日志、全局异常、静态资源 `/profile`
15. **数据权限 DataScope**：ALL / CUSTOM / DEPT / DEPT_AND_CHILD / SELF 五种范围完整翻译

## ❌ 不能重写的部分（原因与替代方案）

1. **ruoyi-generator 代码生成器**（整体未重写）
   - 原因：Velocity 模板（`.vm`）生成 Java/Spring/MyBatis 代码与前端页面，在 Go 项目中无意义；
     重写等价于重新设计一套 Go+Gin+GORM 模板。
   - 后续：`gen_table` / `gen_table_column` 表结构已随 SQL 脚本保留，可基于 `text/template` 新增 Go 模板。
2. **Druid 数据库连接池监控**（`/druid` 页面）
   - 原因：Druid 是 Java 连接池专有功能；Go 使用 `database/sql` 连接池。
   - 替代：`DB().Stats()` 可提供连接池统计，或使用 `net/http/pprof`。
3. **Swagger API 文档**（springdoc）
   - 原因：Go 对应方案 swaggo 需为全部接口补注解并执行 `swag init`。
   - 后续：引入 `swaggo/gin-swagger` 后补注解即可。
4. **动态多数据源**（@DataSource 主从切换）
   - 原因：Java 版默认单库，主从配置处于注释状态；无实际使用场景。
   - 后续：在 `config/database.go` 增加 slave 配置，GORM 多实例切换即可。
5. **Spring devtools 热重载**：开发期特性，Go 可用 air 等工具（不在项目内实现）。

## ⚠️ 已知行为差异（语义等价，实现不同）

1. **验证码渲染**：base64Captcha 干扰线样式与 Java Kaptcha 视觉不同；答题逻辑、Redis key（`captcha_codes:{uuid}`，2 分钟）一致。
2. **服务器监控**：JVM 指标使用 Go runtime（`runtime.MemStats`/`runtime.Version`），JSON 字段名保持 Java 原名以兼容前端。
3. **XSS 过滤**：仅对 `application/json` 请求体做 `<`/`>` 转义（Java 为逐字段转义），防护范围一致。
4. **定时任务**：自研调度器兼容 Quartz cron 语法（`?`、`L`、`W` 不支持、`#` 不支持），`misfire_policy` 保留字段但不生效；
   `concurrent='1'` 通过执行锁禁止重叠；服务重启按 `sys_job` 状态重新装载。
5. **上传返回 URL**：使用请求 Host 拼接（Java 使用本机 IP:port），更适配反向代理场景。
6. **上传文件命名**：日期目录 + 原文件名 + 时间序列（对应 Java `extractFilename`）；头像使用 UUID 命名。
7. **字典/参数/公告列表分页**：先按条件查询再内存分页（仍返回 `total/rows/code/msg`），SQL 条件与 Java 一致。
8. **操作日志**：记录路由模板 + 请求参数，不记录 Java 类名/方法名。
9. **租户/多语言**：Java 版 messages 仅中文，Go 保持同一份中文消息表。

## 环境与运行

- 本机 Go 1.24.13 安装的标准库源码不完整（`src/runtime`、`src/unsafe` 等缺失），项目通过
  `go.mod` 的 `toolchain go1.27.4` 自动下载完整工具链到模块缓存，可直接 `go build` / `go test`。
  如需彻底修复本机环境：重新下载 `go1.24.13.windows-amd64.zip` 完整解压覆盖 GOROOT。
- **配置文件（项目根目录）**：
  - `.env`：本地实际配置（已被 `.gitignore` 忽略，不入库）
  - `.env.example`：配置模板（入库），首次部署执行 `copy .env.example .env` 后按需修改
  - 配置优先级：`config/*.go` 默认值 → `.env` → 操作系统环境变量（后者覆盖前者）；
    `config/` 为 Go 代码（`types.go` 结构定义、`defaults.go` 默认值、`load.go` 加载与覆盖、`env.go` 解析 .env），
    不使用 YAML；仅改 `.env` 即可覆盖全部配置。
- 初始化数据库：导入 `database/sql/ry_20260417.sql` 与 `database/sql/quartz.sql`（与 Java 版同一份表结构与初始数据）。
- 常用 `.env` 键：`SERVER_PORT`、`DB_HOST/DB_PORT/DB_DATABASE/DB_USERNAME/DB_PASSWORD`、
  `REDIS_HOST/REDIS_PORT/REDIS_PASSWORD`、`TOKEN_SECRET/TOKEN_EXPIRE_TIME`、`APP_PROFILE`（上传目录）。
- 启动：`go run main.go`（默认端口 8080）。
- 验证：`go build ./...`、`go vet ./...`、`go test ./...` 全部通过。

### 联调验证记录（2026-11-28）

已使用 `.env` 中的远程 MySQL（8.163.55.21:3366/ry_20260417）与 Redis（8.163.55.21:6699）完成实际联调，验证通过：

- 登录全流程：验证码生成（math）→ Redis 校验 → 登录成功签发 JWT → `/getInfo`、`/getRouters`
- 系统模块列表：用户/角色/菜单/部门/岗位/字典/参数/公告/个人中心
- 监控模块：在线用户、服务器监控（CPU/内存/磁盘）、缓存监控（info/dbSize/commandStats）、操作日志、登录日志
- 定时任务：`sys_job` 装载 3 个任务、列表查询正常
- Excel 导出：角色/岗位/登录日志导出均返回合法 xlsx
- 参数校验：非法提交返回中文提示（如“岗位编码不能为空”）
- 操作日志与登录日志成功落库

联调中发现并修复的问题：

1. `config/*.yml` 存在 `database:`/`redis:`/`token:` 根节点但结构体无对应包装层，导致 yaml 配置不生效（已随 YAML 移除改为 Go 配置）
2. 服务器监控 CPU 总使用率误用累计 tick 数（已改为 `1 - idle/total`，实测 23.03% 合理）
3. 登录日志 `status` 误写 `Success/Error`（表字段 char(1)）导致插入失败，已映射为 `0/1`
4. 登录日志未记录浏览器/操作系统，已改为从请求 User-Agent 解析
5. 验证码乱码 / 前端无法显示 / 尺寸过宽：
   - base64Captcha 默认在 9 种艺术花体中随机选字体，已固定为 `wqy-microhei` 清晰字体
   - 尺寸与 Java 版 `CaptchaConfig` 对齐：**160×60**（此前误设 200×48），
     数学验证码无噪点（对应 Kaptcha `NoNoise`），字符验证码保留少量噪点，不画干扰线
   - 返回格式与 Java 版对齐：`img` 为**裸 base64（JPEG）**，不含 `data:image/...;base64,` 前缀；
     前端 RuoYi-Vue3 会自行拼接 `data:image/gif;base64,`（此前返回完整 data URI 导致重复前缀无法显示）
6. 端口占用时 `go run main.go` 静默退出：已改为先 `net.Listen` 绑定端口，失败时打印明确错误并以非 0 退出
7. 「用户管理」等菜单页面一直显示“正在加载页面，请稍候！”：
   - 根因：`BuildMenus` 的 `newMetaVo` 无条件把菜单 `path` 写入 `meta.link`，而 Java 版 `MetaVo(title, icon, noCache, link)`
     仅在 `StringUtils.ishttp(link)` 成立（http/https 外链）时才赋值
   - 前端 `AppMain.vue` 以 `route.meta.link` 判定内链，`link` 非空则不渲染组件，改由 `IframeToggle` 用该地址渲染 iframe
     （地址是 `user` 这种相对路径，故 iframe 永远加载不出来）
   - 已修复：`newMetaVo` 仅在 `isHTTP(link)` 时赋值 `Link`；修复后 `/getRouters` 普通菜单不再返回 `link`，用户管理/角色管理页面正常出数据

### 第二轮全面审计与修复（2026-11-28，对照 Java 原版逐模块核对）

已修复（均已编译 + 接口实测）：

1. `/unlockscreen` 缺失导致锁屏无法解锁：新增 `POST /unlockscreen`（校验密码，文案与 `SysIndexController` 一致）
2. 登录 IP 黑名单规则不一致：改为按 `;` 分隔，支持 `*` 通配与 `a-b` 网段（对应 `IpUtils.isMatchedIp`），文案改为「很遗憾，访问IP已被列入系统黑名单」
3. 权限拒绝返回 code 500 → 改为 403（对应 `GlobalExceptionHandler`）；401 文案补上请求 URI
4. 无权限用户 `roles/permissions`、`getRouters`.`data` 返回 `null` → 改为空数组（避免前端 `filterAsyncRouter(null)` / `permissions.some` 报错）
5. Excel 导出空文件（定时任务、调度日志）：`Export` 目标工作表不存在时先建表；实测导出 6KB+
6. 角色「改状态 / 改数据权限」会把 `role_sort`、父子联动重置为 0：改为先按主键回填原值再更新（对应 Mapper 的 null 判断）
7. 公告/参数新增 `create_time` 为 NULL：服务层写入当前时间；公告修改不再清空 `remark`、`update_time` 改为 `sysdate()`
8. 字典类型改名不同步字典数据：旧值改为按 `dict_id` 查询（对应 `updateDictDataType`）；删除提示改为 `字典名称已分配,不能删除`
9. 字典/参数/公告/字典数据/定时任务缺少 Bean Validation：补齐非空校验（文案与 Java 实体注解一致，含 `Cron执行表达式不能为空`）
10. 列表筛选条件失效：`SysConfig/SysDictType/SysDictData/SysNotice` 缺少 `form` 标签导致 `ShouldBind` 取不到查询参数（实测参数/字典/公告按名称筛选均无效），已补齐
11. 公告新增报 `Unknown column 'is_read'`：`IsRead` 改为只读列 `gorm:"column:is_read;->"`
12. 定时任务列表缺 `nextValidTime`：按 cron 计算并随列表/详情返回（格式 `yyyy-MM-dd HH:mm:ss`）
13. 菜单列表多过滤 `sys_role.status = 0`：与 `selectMenuListByUserId` 对齐移除
14. 参数列表缺少创建时间区间筛选：补 `params[beginTime]/params[endTime]`
15. 操作日志：失败操作（panic）不再丢失（status=1 + errorMsg），请求参数剔除 `password/oldPassword/newPassword/confirmPassword`
16. 上传目录少 `/upload`：上传路径改为 `profile/upload`，访问地址 `/profile/upload/...`（对应 `RuoYiConfig.getUploadPath`）

仍存在的已知差异（未改，影响较小或需重构）：

- 字典/参数/公告列表为内存分页，且忽略 `orderByColumn/isAsc`；Java 用 PageHelper 支持排序
- cron 表达式不支持 `W/#/LW`；misfire 策略未实现（固定按当前时间重算）；`invokeTarget` 白名单比 Java 严格（未放行 `com.ruoyi` 前缀 Bean）
- 时间字段 JSON 输出 RFC3339（Java 为 `yyyy-MM-dd HH:mm:ss`），列表经 `parseTime` 正常，详情弹窗显示格式不同
- 操作日志 `method` 记录路由模板（Java 为 `类.方法`），未记录 `jsonResult`
- 验证码关闭时仍生成 `uuid/img` 并写 Redis（Java 直接返回 `captchaEnabled=false`）
- 无效 token 调 `/logout` 返回 401（Java 恒 200）；IP 解析未兼容 `Proxy-Client-IP` 等请求头
- 服务器监控 `cpu.total`、`jvm.version`、`osName` 等取值与 Java 不同（页面未展示）
- 公告删除 0 行时恒返回成功；用户详情不存在时省略 `data` 字段；操作日志 `businessType=0` 无法作为筛选项

> 说明：当前数据库中「系统工具」「若依官网」及监控部分子菜单 `status=1`（停用），因此 `/getRouters` 只返回「系统管理」「系统监控」两个顶级路由，属数据状态而非代码问题。

### 按 Webman 版本裁剪（2026-11-28）

Webman 版未实现、且前端菜单已隐藏的模块，Go 版同步移除（`Excel 导入导出` 属于页面按钮级功能，本次保留）：

- **定时任务 / 调度日志**：删除 `routes/monitor_job.go`、`app/Console`（调度器/cron 解析/任务注册表）、
  `app/Services/Quartz`、`app/Repositories/Quartz`、两个任务控制器及 `SysJob` / `SysJobLog` 模型；
  `bootstrap` 不再初始化调度器
- **服务器监控**：删除 `/monitor/server` 路由、`server_cache_controller.go` 中的服务监控实现、
  `server_service.go`、`sysinfo_{linux,windows,other}.go`、`Entities/server.go`
- **缓存监控**：删除 `/monitor/cache*` 7 个路由、`cache_service.go`、`Entities/sys_cache.go`
- `README.md` 功能与目录说明已同步；数据库中的 `sys_job`、`sys_job_log` 表与相关菜单/权限保留（不影响运行，可后续按需清理）

验证：`go build ./...`、`go vet ./...` 通过；`/monitor/job*`、`/monitor/server`、`/monitor/cache*` 返回 404，
其余系统管理、个人中心、在线用户、操作日志、登录日志、公告、通用上传下载接口全部 200。
