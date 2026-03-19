# 🚀 Velocity Search Engine

Velocity is a high-performance Hybrid Search Engine (Full-Text + Vector) built with **Go** and **React**.

## 🏗️ Architecture

- **Core Engine**: Written in Go with advanced concurrency (`errgroup`, `sync.RWMutex`).
- **Hybrid Search**: Combines inverted index (text) with k-NN (cosine similarity on vectors).
- **Semantical Suggestions**: Intelligently recommends related topics based on result categories.
- **Dynamic Content**: Includes pre-loaded datasets for Tech, Sports, and Cooking.
- **Storage**: Persistent Key-Value store using **BadgerDB** (LSM Tree).
- **Frontend**: Ultra-premium UI with **React 18**, **Framer Motion**, and **Tailwind CSS**.
- **Real-time**: Native WebSockets for instant search results as you type.

## 🛠️ Tech Stack

### Backend (Go)
- **Gin**: High-performance HTTP routing.
- **BadgerDB**: Embeddable KV store with high write throughput.
- **Onnxruntime-go**: Interface for vector embedding generation.
- **Gorilla WebSocket**: Bi-directional communication.

### Frontend (React)
- **Vite**: Ultra-fast build tool.
- **Tailwind CSS**: Modern utility-first styling.
- **Framer Motion**: Smooth micro-animations.
- **Lucide**: Developer-centric icons.

## 🚀 Running the Project

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for local development)

### One-Click Launch (Docker)
```bash
docker-compose up --build
```

### Local Development

**1. Backend**
```bash
cd backend
go run cmd/velocity/main.go
```

**2. Frontend**
```bash
cd frontend
npm install
npm run dev
```

## 🧪 Search API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/index` | Index a new document |
| GET | `/search?q=...` | Search using Hybrid Ranking |
| WS | `/ws` | Real-time search socket |

## 🎨 Color Palette
- **Fondo**: `#0A0A0A`
- **Acento**: `#00ADD8` (Go Cyan)
- **Éxito**: `#10B981`

---
Developed as a premium developer tool demonstration.
