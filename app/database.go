package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	psqlInfo := getDBConnectionString()
	log.Printf("Connecting to DB with: %s", psqlInfo)
	log.Printf("Connecting to DB with: %s", psqlInfo) // Логирование строки подключения
	var err error
	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS posts (
            id SERIAL PRIMARY KEY,
            title TEXT NOT NULL,
            content TEXT NOT NULL
        );
    `)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
}

func getDBConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
}

func getPosts() ([]Post, error) {
	rows, err := db.Query("SELECT id, title, content FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func createPost(title, content string) (*Post, error) {
	p := &Post{}
	err := db.QueryRow(
		"INSERT INTO posts (title, content) VALUES ($1, $2) RETURNING id, title, content",
		title, content).Scan(&p.ID, &p.Title, &p.Content)
	if err != nil {
		return nil, err
	}
	return p, nil
}
