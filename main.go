package main

import (
	"bookstore/internal/routes"
	database "bookstore/pkg/db/mysql"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
  router := gin.Default()
   if err := database.Connect(); err != nil {
        log.Fatal("❌ Failed to connect database: ", err)
    }
    log.Println("✅ Database connected")
  routes.BookRoutes(router)
  router.GET("/", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "this API run : http://localhost:8080",
    })
  })
  router.Run(":8080") // listens on 0.0.0.0:8080 by default
}