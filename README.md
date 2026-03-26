# Bubble 待办事项管理系统

一个基于 Go 语言 + Gin Web 框架 + MySQL 数据库的待办事项（Todo List）管理应用，前端采用 Vue.js 构建。适合学习 Go Web 开发及前后端分离架构的入门项目。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.26.1 + Gin v1.12.0 |
| 数据库 | MySQL + GORM ORM |
| 前端 | Vue.js 2.x (已打包) |

## 项目结构

```
bubble/
├── main.go              # 后端主程序入口
├── go.mod               # Go 模块依赖
├── go.sum               # 依赖校验文件
├── static/              # 前端静态资源
│   ├── css/             # 样式文件
│   ├── js/              # JavaScript 文件
│   └── fonts/          # 字体文件
└── templates/           # HTML 模板
    └── index.html       # 入口页面
```

## 功能特性

- ✅ **添加待办** - 创建新的待办事项
- ✅ **查看待办** - 列表展示所有待办事项
- ✅ **修改待办** - 更新待办事项内容及状态
- ✅ **删除待办** - 删除不需要的待办事项

## API 接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/v1/todo` | 获取所有待办事项 |
| POST | `/v1/todo` | 添加新待办事项 |
| PUT | `/v1/todo/:id` | 更新指定待办事项 |
| DELETE | `/v1/todo/:id` | 删除指定待办事项 |

### 数据模型

```go
type Todo struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`   // 待办标题
    Status bool   `json:"status"`  // 完成状态
}
```

## 环境要求

- Go 1.18+
- MySQL 5.7+
- Git

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/你的用户名/bubble.git
cd bubble
```

### 2. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE bubble CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

修改 `main.go` 中的数据库连接信息（第 31 行）：

```go
dsn := "用户名:密码@tcp(127.0.0.1:3306)/bubble?charset=utf8mb4&parseTime=True&loc=Local"
```

### 3. 安装依赖

```bash
go mod tidy
```

### 4. 启动服务

```bash
go run main.go
```

服务启动后，访问 http://localhost:8080

## 项目预览

启动成功后，浏览器打开 `http://localhost:8080`，即可看到待办事项管理界面。

## 核心代码说明

### 初始化数据库连接

```go
func initMysql() (err error) {
    dsn := "root:123456@tcp(127.0.0.1:3306)/bubble?charset=utf8mb4&parseTime=True&loc=Local"
    DB, err = gorm.Open("mysql", dsn)
    // ...
}
```

### 路由配置

```go
r := gin.Default()
r.Static("/static", "static")
r.LoadHTMLGlob("templates/*")

v1Group := r.Group("v1")
{
    v1Group.POST("/todo", addTodo)
    v1Group.GET("/todo", getTodos)
    v1Group.PUT("/todo/:id", updateTodo)
    v1Group.DELETE("/todo/:id", deleteTodo)
}
```

## 注意事项

1. 首次启动时，GORM 会自动创建 `todos` 数据表
2. 确保 MySQL 服务已启动
3. 默认端口为 8080，如需修改请更改 `main.go` 最后的 `r.Run()`

## 学习参考

- [Gin 官方文档](https://gin-gonic.com/)
- [GORM 官方文档](https://gorm.io/)
- [Vue.js 官方文档](https://vuejs.org/)

## License

MIT License
