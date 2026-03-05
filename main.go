package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// --- 1. Models (Database Tables) ---

type Post struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AuthorID  string    `gorm:"index" json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
	// ฟิลด์เสมือน (Virtual Fields) ที่คำนวณจาก Subquery
	LikeCount    int64 `gorm:"-" json:"like_count"`
	CommentCount int64 `gorm:"-" json:"comment_count"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index" json:"post_id"`
	AuthorID  string    `json:"author_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type Like struct {
	PostID uint   `gorm:"primaryKey"`
	UserID string `gorm:"primaryKey"`
}

type Follow struct {
	FollowerID  string `gorm:"primaryKey"`
	FollowingID string `gorm:"primaryKey"`
}

var db *gorm.DB

// --- 2. Database Connection ---

func initDB() {
	// dsn ต้องตรงกับ docker-compose.yml
	dsn := "host=localhost user=user password=password dbname=mini_facebook port=5432 sslmode=disable"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ เชื่อมต่อ Database ล้มเหลว:", err)
	}

	// สร้าง Table อัตโนมัติ
	db.AutoMigrate(&Post{}, &Comment{}, &Like{}, &Follow{})
	log.Println("✅ Database Migrated & Connected")
}

// --- 3. Handlers ---

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Required Header: X-User-ID", http.StatusUnauthorized)
		return
	}

	var in struct {
		Content string `json:"content"`
	}
	json.NewDecoder(r.Body).Decode(&in)

	post := Post{AuthorID: userID, Content: in.Content, CreatedAt: time.Now()}
	db.Create(&post)
	renderJSON(w, http.StatusCreated, post)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	postID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	userID := r.Header.Get("X-User-ID")

	result := db.Where("id = ? AND author_id = ?", postID, userID).Delete(&Post{})
	if result.RowsAffected == 0 {
		http.Error(w, "ไม่พบโพสต์หรือคุณไม่มีสิทธิ์ลบ", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func CreateComment(w http.ResponseWriter, r *http.Request) {
	postID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	userID := r.Header.Get("X-User-ID")
	var in struct {
		Text string `json:"text"`
	}
	json.NewDecoder(r.Body).Decode(&in)

	comment := Comment{PostID: uint(postID), AuthorID: userID, Text: in.Text, CreatedAt: time.Now()}
	db.Create(&comment)
	renderJSON(w, http.StatusCreated, comment)
}

func ToggleLike(w http.ResponseWriter, r *http.Request) {
	postID, _ := strconv.Atoi(chi.URLParam(r, "id"))
	userID := r.Header.Get("X-User-ID")

	var like Like
	res := db.Where("post_id = ? AND user_id = ?", postID, userID).First(&like)
	if res.Error == gorm.ErrRecordNotFound {
		db.Create(&Like{PostID: uint(postID), UserID: userID})
		w.Write([]byte("Liked"))
	} else {
		db.Delete(&like)
		w.Write([]byte("Unliked"))
	}
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	myID := r.Header.Get("X-User-ID")
	targetID := chi.URLParam(r, "id")

	db.FirstOrCreate(&Follow{FollowerID: myID, FollowingID: targetID})
	w.Write([]byte("Followed " + targetID))
}

func GetFeed(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	var posts []Post
	query := db.Model(&Post{}).
		Select("posts.*, (SELECT COUNT(*) FROM likes WHERE likes.post_id = posts.id) as like_count, (SELECT COUNT(*) FROM comments WHERE comments.post_id = posts.id) as comment_count").
		Where("author_id = ? OR author_id IN (SELECT following_id FROM follows WHERE follower_id = ?)", userID, userID).
		Order("created_at DESC").
		Limit(limit)

	if cursor != "" {
		if t, err := time.Parse(time.RFC3339, cursor); err == nil {
			query = query.Where("created_at < ?", t)
		}
	}

	query.Find(&posts)

	nextCursor := ""
	if len(posts) > 0 {
		nextCursor = posts[len(posts)-1].CreatedAt.Format(time.RFC3339)
	}

	renderJSON(w, http.StatusOK, map[string]interface{}{
		"data":        posts,
		"next_cursor": nextCursor,
	})
}

func renderJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// --- 4. Main ---

func main() {
	initDB()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/posts", func(r chi.Router) {
		r.Post("/", CreatePost)
		r.Delete("/{id}", DeletePost)
		r.Post("/{id}/like", ToggleLike)
		r.Post("/{id}/comments", CreateComment)
	})

	r.Get("/feed", GetFeed)
	r.Post("/users/{id}/follow", FollowUser)

	log.Println("🚀 Server is running on :8080")
	http.ListenAndServe(":8080", r)
}
