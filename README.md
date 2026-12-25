# 郑同学-试卷手写批阅系统

基于 Go + SQLite 的轻量级试卷手写批阅系统，支持教师发布试卷任务、学生手写作答、教师红笔手写批注与评分，前后端一体、单文件部署，无需独立数据库和前端构建流程。

## 功能特性

### 教师端
- **基础数据管理**：科目、试卷（支持多页图片）、班级、学生、教师账号的增删改查
- **批量导入导出**：教师/学生名单 CSV 模板下载、批量导入与 CSV 导出
- **任务发布**：按「全部学生 / 指定班级 / 指定学生」分配任务，可设置考试类型与截止时间
- **批阅进度**：实时查看提交数、已批阅数、待批阅数
- **手写批阅**：红笔批注、橡皮擦、无限画板拖拽与缩放、图层合成导出 PNG
- **评分与草稿**：填写分数、评语，支持「保存草稿（批阅中）」与「完成批阅（已批阅）」

### 学生端
- **任务中心**：查看分配给自己的任务、截止时间与完成状态
- **手写作答**：支持鼠标与触控手写、铅笔/橡皮、画布拖拽缩放，底图与笔迹分层合成
- **草稿与提交**：可反复保存作答草稿，提交后不可修改
- **成绩查看**：查看分数、教师评语与手写批注图片

### 系统与数据
- 前端静态资源通过 `go:embed` 嵌入可执行文件，部署只需一个二进制
- SQLite（纯 Go 驱动 `modernc.org/sqlite`，无需 CGO），开启 WAL 模式与忙等待
- 密码使用 bcrypt 哈希，登录签发随机 Bearer Token，按角色（teacher / student）鉴权
- 默认端口 `:10016`，数据目录自动创建于运行目录下的 `data/`

## 技术栈

| 层次 | 技术 |
| --- | --- |
| 后端 | Go 1.26.1、Gin v1.12.0、database/sql |
| 存储 | SQLite（modernc.org/sqlite）、本地文件系统（上传图片） |
| 前端 | 原生 HTML / CSS / JavaScript、Canvas 手写画板 |
| 部署 | `go:embed` 嵌入式前端，单二进制运行 |

## 快速开始

### 环境要求
- Go 1.26.1 及以上（仅编译时需要）

### 运行

```bash
# 直接运行
go run .

# 或编译后运行（Windows）
go build -o examserver.exe .
.\examserver.exe
```

启动后浏览器访问：<http://localhost:10016>

首次启动会自动在程序当前工作目录创建 `data/` 及上传子目录，初始化 SQLite 表结构、默认账号与示例科目/班级。

### 默认账号

| 角色 | 账号 | 密码 |
| --- | --- | --- |
| 教师 | `teacher`、`teacher2` | `teacher123` |
| 学生 | `student1` ~ `student5` | `student123` |

> 生产使用前请通过教师端管理功能修改默认密码。

## 使用流程

1. 教师登录 → 创建科目、上传试卷图片（可多页）→ 创建班级并导入学生
2. 教师发布任务，选择试卷与作答范围（全部 / 班级 / 指定学生）
3. 学生登录 → 打开任务 → 在手写画板上作答 → 保存并提交
4. 教师进入任务的批阅列表 → 打开学生答卷 → 红笔批注、填写分数与评语 → 保存草稿或完成批阅
5. 学生在「我的作答」中查看成绩与批阅痕迹

## 目录结构

```text
.
├── main.go                 # 入口、路由注册、嵌入式前端
├── db.go                   # SQLite 建表与默认数据初始化
├── auth.go                 # 登录、会话、角色鉴权、修改密码
├── org.go                  # 科目/试卷/班级/学生/教师管理及 CSV 批量导入
├── tasks.go                # 任务与批阅相关接口
├── answer.go               # 学生任务、作答保存与提交
├── helpers.go              # 通用工具函数
├── go.mod / go.sum         # Go 依赖
├── web/                    # 前端页面（go:embed 嵌入）
│   ├── index.html          # 登录页
│   ├── teacher.html        # 教师端
│   ├── student.html        # 学生端
│   └── static/
│       ├── app.js          # 通用请求与 UI 工具
│       ├── board.js        # 无限手写画板引擎
│       └── common.css      # 公共样式
├── LICENSE                 # MIT 开源协议
└── README.md
```

## 数据与运行目录

运行时会在工作目录生成 `data/`（数据库 `exam.db` 及 `-wal`/`-shm` 文件、`uploads/papers`、`uploads/answers`、`uploads/grades`），这些目录与编译产物均已在 `.gitignore` 中排除，仓库不包含任何测试数据或个人作答图片。

## 主要 API

- 认证：`POST /api/login`、`POST /api/logout`、`GET /api/me`、`POST /api/change-password`
- 教师端：`/api/subjects`、`/api/papers`、`/api/classes`、`/api/students`、`/api/teachers`、`/api/tasks`、`/api/submissions/:id/grade`、`/api/*/import`
- 学生端：`/api/student/tasks`、`/api/student/tasks/:id`、`/api/student/submissions/:id/save`、`/api/student/submissions/:id/submit`、`/api/student/submissions`
- 静态资源：`/uploads/*`（本地上传文件）、`/`（嵌入式前端页面）

## 开源协议

本项目采用 [MIT License](LICENSE) 开源。
