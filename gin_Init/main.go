package main

import (
	"fmt"
	"gin-study/gin_Init/res"
	"net/http"

	"github.com/gin-gonic/gin"
)

func M1(c *gin.Context) {
	fmt.Println("M1")
	c.Next()
	c.String(200, "M1")
}
func main() {
	r := gin.Default()

	r.GET("/index", func(c *gin.Context) {
		res.OKWithMsg("success", c)
	})

	r.GET("/filedownload", func(c *gin.Context) {
		c.Header("Content-Type", "application/octet-stream")
		c.Header("Content-Disposition", "attachment; filename=main.go")
		c.File("main.go")
	})

	r.Static("/static", "./static")

	// 查询参数用c.Query()获取 http://localhost:8080/query?userId=123&key=1&key=2
	r.GET("/query", func(c *gin.Context) {
		userId := c.Query("userId")
		keyList := c.QueryArray("key")
		c.JSON(http.StatusOK, gin.H{
			"userId":  userId,
			"keyList": keyList,
		})
		fmt.Println(userId, keyList)
	})

	// 动态参数用c.Param()获取 http://localhost:8080/query/1
	r.GET("/query/:userId", func(c *gin.Context) {
		userId := c.Param("userId")
		c.JSON(http.StatusOK, gin.H{
			"userId": userId,
		})
		fmt.Println(userId)
	})

	// 表单参数使用c.PostForm() 或者 c.GetPostForm获取
	r.POST("/form", func(c *gin.Context) {
		userId := c.PostForm("userId")
		// userId 可以用c.GetPostForm("userId")获取
		c.JSON(http.StatusOK, gin.H{
			"userId": userId,
		})
		fmt.Println(userId)
	})

	// 单文件上传
	r.POST("/upload", func(c *gin.Context) {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(fileHeader.Filename) // 文件名
		fmt.Println(fileHeader.Size)     // 文件大小，单位是字节

		// file, _ := fileHeader.Open() // 打开文件
		// byteData, _ := io.ReadAll(file)

		// os.WriteFile("xxx.jpg", byteData, 0666)
		c.SaveUploadedFile(fileHeader, "uploads/"+fileHeader.Filename)
	})

	// 多文件上传
	r.POST("/Multiupload", func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil {
			fmt.Println(err)
			return
		}

		for _, fileHeaders := range form.File {
			for _, header := range fileHeaders {
				c.SaveUploadedFile(header, "uploads/"+header.Filename)
			}
		}
	})

	// 参数绑定 使用c.ShouldBindQuery绑定查询参数
	r.GET("/bind_param", func(c *gin.Context) {
		type User struct {
			Name string `form:"name"`
			Age  int    `form:"age"`
		}

		var user User
		// err := c.ShouldBindJSON(&user)
		if err := c.ShouldBindQuery(&user); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(user)
	})

	// 动态参数绑定 使用c.ShouldBindUri绑定动态参数
	r.GET("/bind_param/:name/:age", func(c *gin.Context) {
		type User struct {
			Name string `uri:"name"`
			Age  int    `uri:"age"`
		}

		var user User
		// err := c.ShouldBindJSON(&user)
		if err := c.ShouldBindUri(&user); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(user)
	})

	// 不能解析x-www-form-urlencoded的格式
	// 表单参数绑定 使用c.ShouldBind绑定表单参数
	// r.GET("/bind_param/:name/:age", func(c *gin.Context) {
	// 	type User struct {
	// 		Name string `form:"name"`
	// 		Age  int    `form:"age"`
	// 	}

	// 	var user User
	// 	// err := c.ShouldBindJSON(&user)
	// 	if err := c.ShouldBind(&user); err != nil {
	// 		fmt.Println(err)
	// 		return
	// 	}
	// 	fmt.Println(user)
	// })

	// json参数绑定 使用c.ShouldBindJSON绑定json参数
	r.GET("/bind_json", func(c *gin.Context) {
		type User struct {
			// required 表示必填 min=2,max=10 表示字符串长度在2到10之间
			Name string `json:"name" binding:"required,min=2,max=10"`
			Age  int    `json:"age" binding:"required"`
		}

		var user User
		if err := c.ShouldBindJSON(&user); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(user)
	})

	// 中间件
	r.GET("/midware", M1, func(c *gin.Context) {
		c.String(http.StatusOK, "midware")
	})
	r.Run("0.0.0.0:8080")

}
