# Go + Gin + GORM 入门项目详细讲解

> 本文件详细讲解 bubble 项目的后端代码，适合 Go 新手学习

---

## 项目概述

这是一个**待办事项管理应用**（Todo List），采用典型的**前后端分离**架构：
- 后端：Go + Gin + GORM + MySQL
- 前端：Vue.js（已打包的静态文件）

---

## 第一部分：Go 基础语法

### 1.1 包声明和导入

```go
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/jinzhu/gorm"
    _ "github.com/jinzhu/gorm/dialects/mysql"
)
```

| 知识点 | 说明 |
|--------|------|
| `package main` | Go 程序必须从 `main` 包开始，表示这是一个可执行程序 |
| `import` | 导入外部包，就像 Python 的 `import` 或 Node.js 的 `require` |
| `"net/http"` | Go 标准库，处理 HTTP 协议 |
| `"github.com/gin-gonic/gin"` | 第三方 Web 框架 Gin |
| `"github.com/jinzhu/gorm"` | 第三方 ORM 框架 GORM |
| `_ "github.com/jinzhu/gorm/dialects/mysql"` | 下划线 `_` 表示只导入包但不直接使用，目的是**注册 MySQL 驱动** |

> **为什么用下划线？**  
> GORM 的 MySQL 驱动包内部会注册自己到 GORM，我们需要导入它，但不需要直接调用它的函数。

---

### 1.2 变量声明

```go
var (
    DB *gorm.DB
)
```

| 知识点 | 说明 |
|--------|------|
| `var` | 声明全局变量 |
| `DB` | 变量名（数据库连接对象） |
| `*gorm.DB` | **指针类型**，指向 GORM 的 DB 对象 |
| `*` | Go 的指针，和 C/C++ 类似 |

> **为什么用全局变量？**  
> 方便在各个路由处理函数中访问数据库连接。

---

### 1.3 结构体定义

```go
// 待办事项 对象
type Todo struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Status bool   `json:"status"`
}
```

| 知识点 | 说明 |
|--------|------|
| `type ... struct` | 定义结构体，类似于其他语言的"类" |
| `ID int` | 整数字段，存储待办事项的 ID |
| `Title string` | 字符串字段，存储待办标题 |
| `Status bool` | 布尔字段，存储完成状态 |
| `` `json:"id"` `` | **结构体标签（Tag）**，用于 JSON 序列化 |

> **结构体标签是什么？**  
> 有点像 Python 的装饰器或 Java 的注解。`json:"id"` 表示当这个结构体转成 JSON 时，字段名用 `"id"` 而不是 `"ID"`。

---

## 第二部分：GORM 数据库操作

### 2.1 连接数据库函数

```go
func initMysql() (err error) {
    dsn := "root:123456@tcp(127.0.0.1:3306)/bubble?charset=utf8mb4&parseTime=True&loc=Local"
    DB, err = gorm.Open("mysql", dsn)
    if err != nil {
        return
    }

    return DB.DB().Ping()
}
```

**逐行解析：**

```go
func initMysql() (err error) {
```
- `func` 定义函数
- `initMysql` 函数名
- `() ` 空参数
- `(err error)` **返回值**，返回一个 error

---

**DSN 字符串详解：**
```
root:123456@tcp(127.0.0.1:3306)/bubble?charset=utf8mb4&parseTime=True&loc=Local
```
| 部分 | 含义 |
|------|------|
| `root` | MySQL 用户名 |
| `123456` | MySQL 密码 |
| `tcp(127.0.0.1:3306)` | 通过 TCP 协议连接本机 3306 端口 |
| `/bubble` | 数据库名 |
| `charset=utf8mb4` | 字符集，支持 emoji |
| `parseTime=True` | 自动解析时间类型 |
| `loc=Local` | 使用本地时区 |

---

```go
DB, err = gorm.Open("mysql", dsn)
```
- `gorm.Open("mysql", dsn)` 打开 MySQL 连接
- 返回两个值：`DB`（数据库对象）和 `err`（错误）
- Go 支持**多返回值**

---

```go
if err != nil {
    return
}
```
- 如果有错误，直接返回
- Go 中 `nil` 表示空值/无错误

---

```go
return DB.DB().Ping()
```
- `DB.DB()` 获取原生的 Go 数据库对象
- `Ping()` 测试连接是否成功
- 返回可能出现的错误

---

### 2.2 数据库表迁移

```go
DB.AutoMigrate(&Todo{})
```

| 知识点 | 说明 |
|--------|------|
| `&Todo{}` | `&` 取地址，创建 Todo 实例的指针 |
| `AutoMigrate()` | GORM 的**自动迁移**功能，会自动创建/更新表结构 |

> **会发生什么？**  
> GORM 会自动创建一张叫 `todos` 的表（自动变复数），包含 `id`, `title`, `status` 字段。

---

### 2.3 CRUD 操作详解

#### 2.3.1 创建数据

```go
DB.Create(&todo)
```
- `Create()` 插入一条新记录

#### 2.3.2 查询数据

```go
DB.Find(&todoList)
```
- `Find()` 查询所有记录，结果存入 `todoList`

#### 2.3.3 条件查询

```go
DB.Where("id=?", id).First(&todo)
```
- `Where("id=?", id)` SQL 条件：`WHERE id = ?`
- `First(&todo)` 取第一条记录

#### 2.3.4 更新数据

```go
DB.Save(&todo)
```
- `Save()` 更新记录（如果存在则更新，不存在则创建）

#### 2.3.5 删除数据

```go
DB.Where("id=?", id).Delete(Todo{})
```
- `Delete()` 删除符合条件的所有记录

---

## 第三部分：Gin Web 框架

### 3.1 初始化路由引擎

```go
r := gin.Default()
```
- `gin.Default()` 创建一个默认的路由引擎
- 自动加载日志和恢复中间件（处理崩溃）
- 返回 `*gin.Engine` 指针

---

### 3.2 配置静态文件和模板

```go
r.Static("/static", "static")      // 静态文件目录
r.LoadHTMLGlob("templates/*")       // HTML 模板目录
```

| 代码 | 作用 |
|------|------|
| `r.Static("/static", "static")` | 访问 `/static/css/app.css` 时，去 `static/css/app.css` 找文件 |
| `r.LoadHTMLGlob("templates/*")` | 加载 `templates` 目录下的所有 HTML 文件 |

---

### 3.3 定义路由

```go
r.GET("/", func(c *gin.Context) {
    c.HTML(http.StatusOK, "index.html", nil)
})
```

| 知识点 | 说明 |
|--------|------|
| `r.GET("/")` | 监听 GET 请求，路径是 `/` |
| `func(c *gin.Context)` | 匿名函数（闭包），处理请求 |
| `c` | **上下文对象**，包含请求和响应信息 |
| `c.HTML()` | 渲染 HTML 模板 |
| `http.StatusOK` | HTTP 状态码 200 |
| `"index.html"` | 模板文件名（在 templates 目录下） |
| `nil` | 传给模板的数据（类似 Vue 的 data） |

---

### 3.4 路由分组

```go
v1Group := r.Group("v1")
```
- `r.Group("v1")` 创建一个路由组
- 所有这个组的路由都会带前缀 `/v1`

例如：
- `POST /v1/todo`
- `GET /v1/todo`
- `PUT /v1/todo/:id`

---

## 第四部分：HTTP 请求处理

### 4.1 处理函数详解

#### POST - 添加数据

```go
v1Group.POST("/todo", func(c *gin.Context) {
    // 1. 创建空的结构体实例
    var todo Todo
    
    // 2. 从请求体中解析 JSON 数据，绑定到 todo
    c.BindJSON(&todo)
    
    // 3. 存入数据库
    if err = DB.Create(&todo).Error; err != nil {
        // 4. 如果失败，返回错误 JSON
        c.JSON(http.StatusOK, gin.H{"error": err.Error()})
    } else {
        // 5. 成功则返回创建的 todo
        c.JSON(http.StatusOK, todo)
    }
})
```

**关键点：**

| 代码 | 含义 |
|------|------|
| `var todo Todo` | 声明一个空的结构体 |
| `c.BindJSON(&todo)` | 把请求的 JSON 数据解析到 `todo`（需要指针） |
| `DB.Create(&todo)` | 插入数据库，返回的 `Error` 是错误信息 |
| `gin.H{"error": ...}` | `gin.H` 是 `map[string]interface{}` 的别名 |

---

#### GET - 获取所有数据

```go
v1Group.GET("/todo", func(c *gin.Context) {
    var todoList []Todo  // 切片，存储多条记录
    if err = DB.Find(&todoList).Error; err != nil {
        c.JSON(http.StatusOK, gin.H{"error": err.Error()})
    } else {
        c.JSON(http.StatusOK, todoList)
    }
})
```

| 知识点 | 说明 |
|--------|------|
| `[]Todo` | Todo 类型的**切片**（类似动态数组） |
| `DB.Find()` | 查询所有记录 |

---

#### PUT - 更新数据

```go
v1Group.PUT("/todo/:id", func(c *gin.Context) {
    // 1. 从 URL 中获取 id 参数
    id, ok := c.Params.Get("id")
    if !ok {
        c.JSON(http.StatusOK, gin.H{"error": "无效的id"})
        return
    }

    // 2. 先从数据库查这条记录
    var todo Todo
    if err = DB.Where("id=?", id).First(&todo).Error; err != nil {
        c.JSON(http.StatusOK, gin.H{"error": err.Error()})
        return
    }
    
    // 3. 用请求中的新数据覆盖
    c.BindJSON(&todo)
    
    // 4. 保存更新
    if err = DB.Save(&todo).Error; err != nil {
        c.JSON(http.StatusOK, gin.H{"error": err.Error()})
    } else {
        c.JSON(http.StatusOK, todo)
    }
})
```

| 知识点 | 说明 |
|--------|------|
| `:id` | URL 参数，表示动态参数 |
| `c.Params.Get("id")` | 获取 URL 中的 `id` 参数 |
| `c.BindJSON(&todo)` | 用新数据覆盖原有值 |

---

#### DELETE - 删除数据

```go
v1Group.DELETE("/todo/:id", func(c *gin.Context) {
    id, ok := c.Params.Get("id")
    if !ok {
        c.JSON(http.StatusOK, gin.H{"error": "无效的id"})
        return
    }
    if err = DB.Where("id=?", id).Delete(Todo{}).Error; err != nil {
        c.JSON(http.StatusOK, gin.H{"error": err.Error()})
    } else {
        c.JSON(http.StatusOK, gin.H{id: "deleted"})
    }
})
```

---

### 4.2 启动服务器

```go
r.Run()
```
- 默认监听 `8080` 端口
- 也可以 `r.Run(":3000")` 指定端口

---

## 第五部分：defer 延迟执行

```go
defer DB.Close()
```

- `defer` 关键字：延迟执行，**函数结束前**执行
- 确保程序退出时一定关闭数据库连接
- 类似其他语言的 `try-finally` 或 `with` 语句

---

## 流程图：请求处理流程

```
浏览器 (前端)
    │
    │ 1. HTTP 请求 (POST /v1/todo)
    ▼
Gin 路由
    │
    │ 2. 匹配路由 POST /v1/todo
    ▼
处理函数 func(c *gin.Context)
    │
    ├── 3. c.BindJSON(&todo)  解析 JSON
    │
    ├── 4. DB.Create(&todo)   写入 MySQL
    │
    └── 5. c.JSON()           返回响应
```

---

## 完整请求示例

**添加待办：**
```
POST http://localhost:8080/v1/todo
Content-Type: application/json

{"title": "学习 Go", "status": false}
```

**响应：**
```json
{"id": 1, "title": "学习 Go", "status": false}
```

---

## 核心知识点总结

| 技术 | 作用 |
|------|------|
| Go + Gin | 处理 HTTP 请求和响应 |
| GORM | 操作 MySQL 数据库（不用写 SQL） |
| RESTful API | 标准的增删改查接口设计 |
| JSON | 前后端数据交换格式 |

---

## 扩展学习

### 推荐的 Go 学习资源

1. **Go 官方文档**: https://go.dev/doc/
2. **Gin 框架文档**: https://gin-gonic.com/
3. **GORM 文档**: https://gorm.io/

### 建议的下一步学习

1. 了解 Gin 的**中间件**机制
2. 学习 GORM 的**关联查询**（一对多、多对多）
3. 尝试添加**用户认证**功能
4. 学习如何**分离控制器**（controller）代码

---

## 致谢

本项目是一个完整的 **Web 服务端入门模板**，掌握了这些，你就可以：
1. 接收前端请求
2. 操作数据库
3. 返回 JSON 数据

这就是现代 Web 开发的基本模式！🎉
