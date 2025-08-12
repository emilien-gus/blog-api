package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	f, err := os.OpenFile("/var/log/blogapi/gin.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Не удалось открыть файл лога: %v", err)
	}
	defer f.Close()

	router := gin.New()

	router.Use(gin.LoggerWithWriter(f))

	gin.DefaultWriter = f

	initDB()
	defer db.Close()

	r := gin.Default()

	r.GET("/posts", getPostsHandler)
	r.POST("/posts", createPostHandler)

	log.Println("Server starting on :8000")
	r.Run(":8000")
}
