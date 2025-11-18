package delete

import (
	database "bookstore/pkg/db/mysql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func DeleteBook(c *gin.Context) {
	id := c.Param("id") // Correct way to get URL param

	query := `DELETE FROM books WHERE book_id = ?`
	_, err := database.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Book deleted successfully",
		"id":      id,
	})
}
