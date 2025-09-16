# Production Notes API 
A production-ready REST API built with Go and Gorilla Mux, secured with session-based authentication and CSRF protection, backed by PostgreSQL, and fully containerized with Docker.

---

## 🚀 Features  
- Modular Go API with Gorilla Mux routing
- Secure session management & CSRF protection
- PostgreSQL integration for persistence
- Docker & Docker Compose for local and production environments
- Scalable project structure

---

## 📂 Project Structure  
bash
- api/        → HTTP handlers & routes
- db/         → Database logic
- helpers/    → Utility functions
- types/      → Shared structs & DTOs
- main.go     → Entrypoint

---

## ⚙️ Getting Started  

### Prerequisites  
- Go (>=1.20 recommended)
Docker & Docker Compose

### Run with Docker  
- git clone https://github.com/VincentSamuelPaul/productionapi.git
- cd your-repo
- docker-compose up --build

---

## 🔐 Security  
- Sessions → secure cookies  
- CSRF protection → required for state-changing requests  

---
