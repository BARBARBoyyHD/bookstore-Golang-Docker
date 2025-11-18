package routes

import (
	"bookstore/internal/controllers/post"
	"bookstore/internal/controllers/get"
	"bookstore/internal/controllers/delete"
	"bookstore/internal/controllers/detail"
	"bookstore/internal/controllers/update"
	


	"github.com/gin-gonic/gin"
)

func BookRoutes(router *gin.Engine) {
	router.POST("/books/post",post.PostBooks)
	router.GET("/books",getbookslist.GetAllBooks)
	router.GET("/books/:id",getbooksdetail.BookDetails)
	router.DELETE("/books/:id",delete.DeleteBook)
	router.PUT("/books/:id",update.UpdateBooks)
}	