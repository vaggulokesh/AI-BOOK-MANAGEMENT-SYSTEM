AI-Powered Agentic Bookstore & Inventory Management System
An end-to-end full-stack e-commerce and inventory management platform integrated with Autonomous Agentic AI Infrastructure built in Go and Python.

This repository combines a traditional MERN Stack (MongoDB, Express, React, Node.js) web application with dual high-performance AI agent engines capable of autonomous task execution, tool calling, dynamic pricing calculations, RAG vector memory retrieval, and self-evaluating response loops.

Architecture Overview
Plaintext
                               +----------------------------------------+
                               |            REACT FRONTEND              |
                               |   Vite + Tailwind CSS + Flowbite       |
                               +----------------------------------------+
                                         |                    |
                         REST / JSON     |                    | Agentic Chat
                         Requests        v                    v
+------------------------------------------+        +-----------------------------------+
|               EXPRESS API                |        |        AGENTIC AI LAYERS          |
|  Node.js + MongoDB Atlas + Firebase Auth |        |                                   |
|  - CRUD Book Inventory Operations        |        |  +-----------------------------+  |
|  - Category Filtering & Order Rules      |        |  |   Go AI Microservice (8080) |  |
|  - Protected Admin Dashboard Routes      |        |  +-----------------------------+  |
+------------------------------------------+        |  | Python AI Engine & RAG      |  |
                                                    |  +-----------------------------+  |
                                                    |  - Intent Routing                 |
                                                    |  - Multi-Turn Tool Execution      |
                                                    |  - Vector Memory & Reflection     |
                                                    +-----------------------------------+
Key Features
1. MERN Web Application & Storefront
Customer Storefront: Dynamic home page, SwiperJS book covers carousel, category filtering, search, and customer reviews.

Admin Dashboard: Secure inventory management dashboard to upload, edit metadata, update stock levels, and delete book entries.

Authentication & Authorization: Protected client/admin routing using Firebase Authentication (Email/Password and Google OAuth).

Database Layer: MongoDB Atlas cluster with flexible document schema storing book metadata, pricing, stock levels, and direct PDF view links.

2. Go Agentic AI Engine (/go-agent)
Multi-Turn Orchestration Loop: Drives tool-calling iterations, context retention, and execution limits.

Vector Memory & RAG: In-memory vector store utilizing Cosine Similarity for semantic document and review searches.

Intent Routing & Self-Reflection: Automatically classifies user request intents and runs critique loops to eliminate hallucinations.

High-Performance Telemetry: Concurrent logging and metrics tracking (token counts, tool execution latency).

3. Python Agentic AI Engine (/python-agent)
Dynamic Task Planner: Converts complex user queries into structured multi-step JSON execution plans before invoking tools.

Abstract Tool Framework: Standardized OpenAI-compliant function schema generation for domain services (Catalog, Orders, Dynamic Pricing).

Composite Guardrails: Double-pass input filtering and output content validation.

Integrated API Server: Embedded HTTP server for serving agent reasoning loops.

Project Directory Structure
Plaintext
bookstore-system/
├── client/                      # React + Vite Frontend
│   ├── src/
│   │   ├── components/          # Shared UI Components (Navbar, Footer, BookCards)
│   │   ├── dashboard/           # Admin Layout, Upload, Edit, & Manage Book Pages
│   │   ├── contexts/            # Firebase AuthContext & Private Routes
│   │   └── home/                # Banner, BestSellers, PromoBanner, Reviews
│   └── package.json
│
├── server/                      # Node.js + Express REST API
│   ├── index.js                 # API Endpoints & MongoDB Connection
│   └── package.json
│
├── go-agent/                    # Go Agentic AI Service
│   ├── cmd/
│   │   ├── agent/main.go        # CLI Execution entry point
│   │   └── server/main.go       # HTTP REST API Server (port 8080)
│   ├── config/config.go         # Application configuration & env parsing
│   ├── pkg/
│   │   ├── agent/               # Orchestrator, Planner, Router, Evaluator, Guardrails
│   │   ├── bookstore/           # Catalog, Orders, Reviews, Shipping domain services
│   │   ├── memory/              # Vector Memory & Conversation context
│   │   ├── models/              # OpenAI LLM client & Mock clients
│   │   ├── telemetry/           # Structured Logger & Metrics collector
│   │   └── tools/               # Inventory, Pricing, Review, & Shipping tools
│   └── go.mod
│
└── python-agent/                # Python Agentic AI Engine
    ├── config.py                # Environment configuration loader
    ├── telemetry.py             # Structured Logger & Token Metrics collector
    ├── models.py                # LLM Client & ChatCompletion primitives
    ├── memory.py                # Conversation Memory store
    ├── vector_store.py          # Vector memory & Cosine Similarity search
    ├── tools_base.py            # Abstract BaseTool class & ToolRegistry
    ├── planner.py               # Step-by-step task execution planner
    ├── guardrails.py           # Content filter & output validation guardrails
    ├── evaluator.py             # LLM self-evaluation QA critique engine
    ├── domain_catalog.py        # Catalog Data Service
    ├── domain_orders.py         # Order Data Service
    ├── domain_tools.py          # Inventory & Dynamic Pricing tool implementations
    ├── orchestrator.py          # Multi-turn Agent loop execution engine
    ├── api_server.py            # HTTP Server wrapper
    └── main.py                  # CLI demonstration entry point
Tech Stack
Frontend: React, Vite, Tailwind CSS, Flowbite React, SwiperJS, React Router DOM, React Icons

Backend: Node.js, Express.js, Cors, Firebase Admin SDK

Database: MongoDB Atlas

Agentic AI Languages: Go (v1.20+), Python (v3.10+)

AI Capabilities: Tool Calling, Agent Reflection Loops, RAG Vector Search, Task Planning, Dynamic Pricing Engines

Prerequisites & Setup
Requirements
Node.js: v18.x or higher

Go: v1.20 or higher

Python: v3.10 or higher

MongoDB: Active MongoDB Atlas Connection URI

OpenAI API Key: For Agentic AI execution

Environment Variables
MERN Backend (server/.env)
Code snippet
PORT=5000
MONGODB_URI=mongodb+srv://<username>:<password>@cluster.mongodb.net/book-inventory
Client (client/.env.local)
Code snippet
VITE_FIREBASE_API_KEY=your_firebase_api_key
VITE_FIREBASE_AUTH_DOMAIN=your_project.firebaseapp.com
VITE_FIREBASE_PROJECT_ID=your_project_id
Go / Python Agent Services
Code snippet
OPENAI_API_KEY=your_openai_api_key
LLM_MODEL=gpt-4o
LLM_BASE_URL=https://api.openai.com/v1
TEMPERATURE=0.2
MAX_ITERATIONS=10
Quick Start Guide
1. Run MERN Backend Server
Bash
cd server
npm install
npm start
# Server running at http://localhost:5000
2. Run MERN Frontend Client
Bash
cd client
npm install
npm run dev
# App running at http://localhost:5173
3. Run Go Agentic AI Microservice
Bash
cd go-agent

# Run CLI agent demo
go run cmd/agent/main.go

# Or run the production HTTP API Server
go run cmd/server/main.go
# Agent Server running at http://localhost:8080
4. Run Python Agentic AI Engine
Bash
cd python-agent

# Run CLI agent demo
python main.py

# Or start the HTTP API Server
python api_server.py
# Agent Server running at http://localhost:8080
API Documentation
Express Backend Endpoints
POST /upload-book – Insert a new book record into MongoDB.

GET /all-books – Retrieve all books or filter by category (?category=fiction).

GET /book/:id – Fetch metadata for a single book.

PATCH /book/:id – Update specific book record fields.

DELETE /book/:id – Remove a book from the inventory.

Agentic AI Chat Endpoint
POST /v1/chat

Sample Request Payload:

JSON
{
  "message": "Do you have 'The Go Programming Language' in stock? What is the final quote if I order 10 copies?"
}
Sample Response Payload:

JSON
{
  "status": "SUCCESS",
  "category": "CATALOG_QUERY",
  "response": "Yes, 'The Go Programming Language' is currently in stock (20 copies available). For a bulk order of 10 copies, you receive a 15% discount. The total quote is $361.25 ($36.12 per unit)."
}