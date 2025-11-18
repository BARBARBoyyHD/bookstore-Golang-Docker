package getbooksdetail

import (
    database "bookstore/pkg/db/mysql"
    "bookstore/pkg/models/books"
    "net/http"

    "github.com/gin-gonic/gin"
)

func BookDetails(c *gin.Context) {

    // URL param: /books/:id
    id := c.Param("id")

    query := `
        SELECT book_id, title, author, publication_year, genre, price, stock_count
        FROM books
        WHERE book_id = ?
    `

    row := database.DB.QueryRow(query, id)

    var book books.Book
    err := row.Scan(
        &book.ID,
        &book.Title,
        &book.Author,
        &book.PublicationYear,
        &book.Genre,
        &book.Price,
        &book.StockCount,
    )

    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
        return
    }

    c.JSON(http.StatusOK, book)
}
