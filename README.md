# 📚 **Bookstore API**

A clean and modern **Golang REST API** built using **Gin**, powered by **MySQL**, containerized with **Docker**, and includes **phpMyAdmin** for DB management.

---

## ✨ **Tech Stack**

| Layer | Technology |
|------|------------|
| ⚙️ Backend | Go (Golang) `v1.25` |
| 🚀 Framework | Gin Web Framework |
| 🗄️ Database | MySQL (Dockerized) |
| 🧰 ORM / SQL | go-sql-driver/mysql |
| 🔧 Dev Tools | Air (Hot Reloading) |
| 🐳 Containerization | Docker + Docker Compose |
| 🎛️ DB UI | phpMyAdmin |

---

## 📁 **Folder Structure**
```
📦 project-root
├── 📂 cmd
│ └── 📂 api
├── 📂 internal
│ ├── 📂 controllers
│ │ ├── 📂 delete
│ │ ├── 📂 detail
│ │ ├── 📂 get
│ │ ├── 📂 post
│ │ └── 📂 update
│ ├── 📂 routes
│ └── 📂 services
├── 📂 pkg
│ ├── 📂 db
│ │ └── 📂 mysql
│ ├── 📂 handlers
│ ├── 📂 lib
│ ├── 📂 middleware
│ ├── 📂 models
│ │ └── 📂 books
│ └── 📂 utils
└── 📂 tmp
```

---

## 🏗️ **Features**

✔️ CRUD Books (Create, Read, Update, Delete)  
✔️ RESTful architecture  
✔️ Hot Reloading using Air  
✔️ Environment variables support  
✔️ MySQL database + phpMyAdmin UI  
✔️ Dockerized multi-service setup  
✔️ Clean folder structure (Controllers → Services → Models)  

---

## 🐳 **Docker Setup**

This project includes full Docker Compose support.

### **📦 Services**
- **MySQL** → `mysql:latest`
- **phpMyAdmin** → Database management GUI
- **Go API** → Runs with Air hot reload

---

## 🚀 **Getting Started**

### 1️⃣ Clone the Repository
```sh
git clone https://github.com/your-username/bookstore.git
cd bookstore

cp .env.example .env

docker-compose up --build

| Service        | URL                                            |
| -------------- | ---------------------------------------------- |
| 🌐 API         | [http://localhost:8080](http://localhost:8080) |
| 🛢️ MySQL      | localhost:8081                                 |
| 🖥️ phpMyAdmin | [http://localhost:8082](http://localhost:8082) |

| Method | Endpoint     | Description     |
| ------ | ------------ | --------------- |
| GET    | `/books`     | Fetch all books |
| GET    | `/books/:id` | Get book detail |
| POST   | `/books`     | Add new book    |
| PUT    | `/books/:id` | Update book     |
| DELETE | `/books/:id` | Delete book     |
```

```
go mod tidy
air -c .air.toml
```
🖼️ Project Flow

📦 Request →
🎛️ Gin Router →
🧠 Controller →
🔧 Service →
🗄️ MySQL Database