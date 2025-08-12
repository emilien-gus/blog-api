package main

type Post struct {
	ID      int    `json:"id" db:"id"`
	Title   string `json:"title db:"title"`
	Content string `json:"content" db: "content"`
}

type PostCreate struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}
