package update

import (
	database "bookstore/pkg/db/mysql"
	"bookstore/pkg/models/books"
	"github.com/gin-gonic/gin"

	"net/http"	
)

func UpdateBooks(request *gin.Context){
	id := request.Param("id")

	var body books.BookForm
	if err := request.ShouldBindJSON(&body); err != nil {
		request.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE books SET title = ?, author = ?, publication_year = ?, genre = ?, price = ?, stock_count = ? WHERE book_id = ?`

	_, err := database.DB.Exec(query,
		body.Title,
		body.Author,
		body.PublicationYear,
		body.Genre,
		body.Price,
		body.StockCount,
		id,
	)

	if err != nil {
		request.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	request.JSON(http.StatusOK, gin.H{"message": "Book updated successfully"})
}