package post

import (
	database "bookstore/pkg/db/mysql"
	"bookstore/pkg/models/books"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PostBooks(request *gin.Context) {
    var body books.BookForm

    if err := request.ShouldBindJSON(&body); err != nil {
        request.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    query := `
        INSERT INTO books (title, author, publication_year, genre, price, stock_count)
        VALUES (?, ?, ?, ?, ?, ?)
    `

    _, err := database.DB.Exec(query,
        body.Title,
        body.Author,
        body.PublicationYear,
        body.Genre,
        body.Price,
        body.StockCount,
    )

    if err != nil {
        request.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    request.JSON(http.StatusOK, gin.H{"message": "Book created successfully"})
}
