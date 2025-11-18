package getbookslist

import (
    database "bookstore/pkg/db/mysql"
    "bookstore/pkg/models/books"
    "net/http"
    "github.com/gin-gonic/gin"
)

func GetAllBooks(c *gin.Context) {
    query := `
        SELECT book_id, title, author, publication_year, genre, price, stock_count
        FROM books
    `

    rows, err := database.DB.Query(query)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    defer rows.Close()

    var results []books.Book // or BookResponse

    for rows.Next() {
        var b books.Book
        err := rows.Scan(
            &b.ID,
            &b.Title,
            &b.Author,
            &b.PublicationYear,
            &b.Genre,
            &b.Price,
            &b.StockCount,
        )
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }

        results = append(results, b)
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Success Retrieve Data",
        "data":    results,
    })
}
