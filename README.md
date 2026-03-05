# 🚀 Mini Facebook Feed API (Golang + PostgreSQL)

API ระบบฟีดขนาดเล็กที่รองรับการสร้างโพสต์, คอมเมนต์, กดไลก์ และระบบติดตามผู้ใช้ โดยใช้เทคนิค **Cursor-Based Pagination** เพื่อประสิทธิภาพสูงสุด

## ✨ Features
- **Post Management:** สร้างและลบโพสต์
- **Engagement:** ระบบ Like/Unlike และ Comment
- **Social Graph:** ระบบ Follow ผู้ใช้คนอื่น
- **Smart Feed:** ดึงข้อมูลโพสต์จากตัวเองและคนที่ติดตามเท่านั้น
- **Cursor Pagination:** โหลดข้อมูลแบบต่อกัน (Infinite Scroll Friendly)

## 🛠 Tech Stack
- **Language:** Go (Golang)
- **Database:** PostgreSQL
- **ORM:** GORM
- **Router:** Chi Router
- **Container:** Docker & Docker Compose

## 🚀 How to Run

1. **Clone project**
   ```bash
   git clone <your-repo-url>
   cd mini-facebook-feed-api
2. Start Database (Docker)
   docker-compose up -d
3. Install Dependencies
   go mod tidy
4. Run Server
   go run main.go

Server จะทำงานที่พอร์ต http://localhost:8080

