package books

import "time"

type Book struct {
	ID             int       `json:"book_id"`
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	PublicationYear int      `json:"publication_year"`
	Genre          string    `json:"genre"`
	Price          int       `json:"price"`
	StockCount     int       `json:"stock_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type BookForm struct{
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	PublicationYear int      `json:"publication_year"`
	Genre          string    `json:"genre"`
	Price          int       `json:"price"`
	StockCount     int       `json:"stock_count"`
}