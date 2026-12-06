# freeOnline 产品章程（草案 v0.1 · 待批准）

> 状态：**草案**。批准后才进入首个纵向切片的实施。
> 事实来源：代码与构建实测（2026-12-06），不是愿望清单。
> 方法论：复用 idea-editor 的六阶段演进法（审计 → 基线 → 切片 → 门禁 → 发布闭环）。

## 1. 现状审计（章程的立足点）

freeOnline **不是空目录**——它是一个可构建的完整 Web 应用：

| 维度 | 实测事实 | 证据 |
|---|---|---|
| 后端 | Gin Web 服务，模块名 `report-config`，`go 1.25.0`，**可构建**（GOWORK=off 全绿） | `backend/go.mod`、`go build ./...` exit 0 |
| 分层 | controllers / handlers / models / repository / services / routes / middleware / conf——经典三层，**无 cmd→app→domain 分层** | `backend/` 目录清单 |
| 领域 | 数据源管理、报表 CRUD、SQL 解析/测试、报表预览、AI 生成 SQL、表单设计、登录鉴权 | `controllers/` 15+ 端点、`models/` 5 个模型、前端 9 个视图 |
| 数据源目标 | MySQL、PostgreSQL、Oracle、SQL Server（模型注释），驱动：go-sql-driver、go-ora、modernc/sqlite、lib/pq | `models/data_source.go`、go.mod |
| 数据库 | 内置 SQLite（应用启动即初始化）+ 用户配置的外部数据源 | `app.go`、`models/` |
| 前端 | Vue 3 + Element Plus + Vite 6，**可构建** | `frontend/package.json`、`npm run build` |
| 测试 | **后端 0 个 `_test.go`，前端 0 个测试文件** | 递归计数 |
| CI | 无 `.github` | 目录检查 |
| B5 | govulncheck：后端 5 条（`x/net@v0.53.0` 4 条 + `gin-contrib/cors@v1.5.0` 1 条）；npm audit：前端 9 条（8 high） | `docs/current/PROPOSALS-2026-12-05/B5-DEPENDENCY-AUDIT-2026-12-06.md` |
| git | 独立仓，远程 `github.com/Ben-guanzhi/freeOnline`，仅 2 个提交 | `git log` |

**对方法论的修正**：原假设「近乎为空、需建骨架」不成立。切片应是**特征测试先行固定既有行为**，
不是从零搭骨架。

## 2. 目标用户

1. **实施/运营人员**——为客户项目配置报表，不懂编程但会写简单 SQL。
2. **开发人员**——复用报表引擎生成带数据源的配置化页面，减少重复胶水代码。
3. （潜在）**AI 辅助使用者**——已有 `AIGenerateSql` 端点，用 AI 从自然语言生成 SQL。

## 3. 核心场景（按现有端点归纳，非新增承诺）

1. **配置数据源**：登记 MySQL/PostgreSQL/Oracle/SQL Server 连接（CRUD 已有）。
2. **写并验证 SQL**：编辑 SQL → 服务端解析（ParseSql）→ 连数据源试跑（TestSql）。
3. **配置报表**：把一条验证过的 SQL 绑成报表定义（Report CRUD + FormDesign/FormConfig）。
4. **预览报表**：ReportPreview 拉取真实数据渲染。
5. **SQL 生成器**：独立工具页（SQLGenerator.vue）+ AI 生成入口。

## 4. 非目标（近期不做）

- **不接 dbcore / host-sdk**——P6-D06 已裁定独立产品；`database/sql` + 各家驱动足够 MVP。
- 不做组件级报表设计器（拖拽式）——现有 FormDesign 保持表单粒度。
- 不做权限体系升级（现有 JWT 登录 + 单角色即可）。
- 不做多租户、不做国际化、不做移动端。
- 不把 AI 能力做成产品卖点——它是工具页的一个按钮，不是路线图主轴。

## 5. 最小技术栈与发布物（确认现状，不引入新框架）

| 层 | 现状 | 章程立场 |
|---|---|---|
| 后端 | Go + Gin + viper + swaggo（Swagger 文档自动生成） | 保持；go 1.25.0 **需升**（工作区 CI 矩阵要求 1.26/1.27，见 §7） |
| 前端 | Vue 3 + Element Plus + Vite 6 | 保持 |
| 存储 | SQLite（内置，零配置） | 保持；外部数据源通过驱动直连 |
| 发布物 | ① 后端单二进制 + `frontend/dist` 静态托管（或 embed）；② Docker 镜像（后端） | 待首个切片后定 |
| 测试 | 0 → 逐步补 | 第一切片强制先行 |

## 6. 基线承诺（复用 EVOLVE-BASELINE B1–B8 口径）

- **B2 本地五门**（gofmt/vet/build/test/race）在首个切片完成时对改动包生效。
- **特征测试先行**：每片先固定既有行为再改代码；绑定契约（前端调用的 REST 形状）零变更。
- **边界门禁**：暂以「controllers 只调 services、repository 不 import controllers」为方向，
  待切片过程中按实际依赖关系正式化（不预先发明规则）。
- **B5 欠账**：`x/net` 升级 + `gin-contrib/cors` 升级列入首个切片的收尾验证
  （govulncheck 转绿为切片完成标准之一）。

## 7. 首个纵向切片（提案，待批准后实施）

**切片 F1 · 数据源管理的测试基线**（对应核心场景 1，是所有其他场景的地基）

| 项 | 内容 |
|---|---|
| 交付 | `data_source` 域的特征测试（service/repository 层，SQLite 内存库）+ B5 依赖修复 |
| 先行 | 特征测试**先写先绿**，锁定 CreateDataSource/UpdateDataSource/DeleteDataSource/GetDataSources 的当前行为 |
| 边界 | 不改 REST 契约、不改前端 |
| 验收 | ① `go build ./...`（GOWORK=off）绿；② 新增测试绿；③ govulncheck 对 backend 报 0；④ `go vet` 绿 |
| 工作量 | 1 个会话 |
| 回滚 | git revert 单提交 |

后续切片（未排期）：F2 报表 CRUD 测试基线 → F3 SQL Parse/Test 服务层测试 → F4 发布物决定。

### F1 状态：已完成（2026-12-06，提交 077ab36）

- 特征测试 13 个（repository 内存语义 5 + conf 连接层 8），全部先于改动编写并转绿。
- B5 修复：`x/net` 0.53.0→0.63.0、`gin-contrib/cors` 1.5.0→1.7.11，govulncheck 报 0。
- **切片过程中发现两个产品缺陷（按方法论钉住未修，留待 F1.1）**：
  1. 内存模式下 `CreateDataSource` 静默丢弃条目（数据源仅在 MySQL 路径持久化）；
  2. Oracle 分支 `sql.Open("ora")` 驱动名错误（go-ora v2 注册名是 `"oracle"`），Open 即失败——Oracle 路径从未可用。
- 未做：前端 9 条 npm 漏洞修复（F2 前置）、go 1.25.0 升级（待排期）。

### 后续进度（2026-12-06，均已提交）

| 提交 | 内容 |
|---|---|
| `11d4cbe` | **F1.1**：修复 F1 发现的两个缺陷——Oracle 驱动名 `ora`→`oracle`；内存模式数据源持久化 + 原子 ID（不再碰撞）。测试先行，red→green，含 race 验证 |
| `eeefb96` | 前端依赖修复：`npm audit fix` 消除 9 条漏洞（8 high），build 仍绿 |
| `e1a1a1d` | go 指令 1.26.10（tidy 自动提的）→ **1.27.0** + `toolchain go1.27.4`，对齐 CI 矩阵；build/vet/test/race/govulncheck 全绿 |
| `84f70a5` | **F2**：报表 CRUD 特征测试 7 个（内存模式），锁定既有行为 |

**仍存在的已知缺陷**（记录，未修，留待后续切片）：
- 报表 ID 仍用 `time.Now().UnixNano()`——F1.1 只修了数据源 ID，未修报表 ID。
  两个快速创建的报表可能共用一个 ID：内存模式两条都存、`GetByID` 返回第一条；
  MySQL 模式第二条 INSERT 撞主键、仅记日志。**留作 F2.1**。

## 8. 需要批准的决策点

1. 章程本文是否批准（批准后 F1 才开始）。
2. §7 的切片选择是否符合你的预期（替代项：先修 B5 依赖不写测试；或先做报表 CRUD）。
3. go 1.25.0 → 1.26/1.27 的升级时机（进 F1 还是单独一步）。
