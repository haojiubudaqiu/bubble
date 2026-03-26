/*
 * @Author: haojiubudaqiu 262876729@qq.com
 * @Date: 2026-03-25 20:11:43
 * @LastEditors: haojiubudaqiu 262876729@qq.com
 * @LastEditTime: 2026-03-26 09:25:56
 * @FilePath: \GO-litile\bubble\main.go
 * @Description: 这是默认设置,请设置`customMade`, 打开koroFileHeader查看配置 进行设置: https://github.com/OBKoro1/koro1FileHeader/wiki/%E9%85%E7%BD%AE
 */
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	DB *gorm.DB
)

// 待办事项 对象
type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status bool   `json:"status"`
}

func initMysql() (err error) {
	dsn := "root:123456@tcp(127.0.0.1:3306)/bubble?charset=utf8mb4&parseTime=True&loc=Local"
	DB, err = gorm.Open("mysql", dsn)
	if err != nil {
		return
	}

	return DB.DB().Ping()
}

func main() {

	//创建数据库
	//sql:CREATE DATABASE bubble;

	//连接数据库
	err := initMysql()
	if err != nil {
		panic(err)
	}
	defer DB.Close() //程序退出，关闭数据库连接
	//模型绑定
	DB.AutoMigrate(&Todo{}) //创建一个Todos的表

	//r 是路由引擎（相当于网站的总调度器）
	r := gin.Default()
	//告诉gin框架模板文件引用的静态文件去哪里找
	r.Static("/static", "static")
	//告诉gin框架去哪
	// 里找模板文件
	r.LoadHTMLGlob("templates/*")
	//定义一个 GET 请求
	r.GET("/", func(c *gin.Context) {
		//返回一个 HTML 页面给浏览器
		c.HTML(http.StatusOK, "index.html", nil)
	})

	//v1版本
	v1Group := r.Group("v1")
	{
		//代办事项
		//添加
		v1Group.POST("/todo", func(c *gin.Context) {
			//前端页面填写待办事项 点击提交 会发请求到这里
			//从请求中把数据拿出来
			var todo Todo
			c.BindJSON(&todo)

			//存入数据库，返回响应
			if err = DB.Create(&todo).Error; err != nil { //如果创建失败，返回error
				c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			} else { //创建成功则把todo给前端返回
				c.JSON(http.StatusOK, todo)
			}
		})

		//查看
		//查看所有的待办事项
		v1Group.GET("/todo", func(c *gin.Context) {
			//查询todo这个表里的所有数据
			var todoList []Todo
			if err = DB.Find(&todoList).Error; err != nil {
				c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			} else {
				c.JSON(http.StatusOK, todoList)
			}
		})
		//查看某一个待办事项
		v1Group.GET("/todo/:id", func(c *gin.Context) {

		})
		//修改
		v1Group.PUT("/todo/:id", func(c *gin.Context) {
			id, ok := c.Params.Get("id")
			if !ok {
				c.JSON(http.StatusOK, gin.H{"error": "无效的id"})
				return
			}

			var todo Todo
			if err = DB.Where("id=?", id).First(&todo).Error; err != nil {
				c.JSON(http.StatusOK, gin.H{"error": err.Error()})
				return
			}
			c.BindJSON(&todo)
			if err = DB.Save(&todo).Error; err != nil {
				c.JSON(http.StatusOK, gin.H{"error": err.Error()})
			} else {
				c.JSON(http.StatusOK, todo)
			}
		})

		//删除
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

	}

	r.Run()
}
