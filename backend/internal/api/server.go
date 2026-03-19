package api

import (
	"encoding/json"
	"log"
	"net/http"
	"velocity/internal/embedder"
	"velocity/internal/engine"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for simplicity
	},
}

type Server struct {
	engine   *engine.Engine
	embedder *embedder.Embedder
	router   *gin.Engine
}

func NewServer(eng *engine.Engine, emb *embedder.Embedder) *Server {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	server := &Server{
		engine:   eng,
		embedder: emb,
		router:   r,
	}

	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	s.router.POST("/index", s.handleIndex)
	s.router.GET("/search", s.handleSearch)
	s.router.GET("/ws", s.handleWS)
}

func (s *Server) handleIndex(c *gin.Context) {
	var doc engine.Document
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate embedding on the fly if missing
	if len(doc.Vector) == 0 {
		vec, err := s.embedder.Compute(doc.Content)
		if err == nil {
			doc.Vector = vec
		}
	}

	if err := s.engine.AddDocument(c.Request.Context(), doc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "indexed", "id": doc.ID})
}

func (s *Server) handleSearch(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query 'q'"})
		return
	}

	// Dynamic Embed for Search Query
	queryVec, _ := s.embedder.Compute(q)
	results := s.engine.Search(q, queryVec)

	var docs []engine.Document
	categories := make(map[string]int)
	for _, res := range results {
		doc, err := s.engine.GetDocument(res.DocID)
		if err == nil {
			docs = append(docs, doc)
			if doc.Category != "" {
				categories[doc.Category]++
			}
		}
	}

	// Simple Category suggestion if multiple docs share the same category
	var suggestions []string
	for cat, count := range categories {
		if count > 0 {
			suggestions = append(suggestions, cat)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"results":     docs,
		"suggestions": suggestions,
	})
}

func (s *Server) handleWS(c *gin.Context) {
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer ws.Close()

	for {
		mt, message, err := ws.ReadMessage()
		if err != nil {
			break
		}

		q := string(message)
		queryVec, _ := s.embedder.Compute(q)
		results := s.engine.Search(q, queryVec)
		var docs []engine.Document
		cats := make(map[string]int)
		for _, res := range results {
			doc, _ := s.engine.GetDocument(res.DocID)
			docs = append(docs, doc)
			if doc.Category != "" {
				cats[doc.Category]++
			}
		}

		var suggestions []string
		for c := range cats {
			suggestions = append(suggestions, c)
		}

		msg := gin.H{
			"query":       q,
			"results":     docs,
			"suggestions": suggestions,
		}

		resp, _ := json.Marshal(msg)
		if err = ws.WriteMessage(mt, resp); err != nil {
			break
		}
	}
}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}
