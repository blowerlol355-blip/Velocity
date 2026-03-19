package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Document struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
}

func main() {
	docs := []Document{
		// SPORTS
		{ID: "201", Title: "Evolución de la F1", Content: "La Fórmula 1 ha pasado de motores V12 a sistemas híbridos ultra eficientes.", Category: "Sports"},
		{ID: "202", Title: "Táctica de Fútbol Moderno", Content: "El 'Gegenpressing' y el juego posicional dominan el fútbol europeo actual.", Category: "Sports"},
		{ID: "203", Title: "Impacto de Michael Jordan", Content: "Jordan transformó la NBA en una marca global y cambió la cultura del baloncesto.", Category: "Sports"},
		{ID: "204", Title: "Entrenamiento de Triatlón", Content: "Combinar natación, ciclismo y carrera requiere una planificación de carga precisa.", Category: "Sports"},
		{ID: "205", Title: "Historia de los Mundiales", Content: "Desde Uruguay 1930 hasta Qatar 2022, el fútbol ha unido a naciones.", Category: "Sports"},
		
		// COOKING
		{ID: "301", Title: "Secretos de la Pizza Neapolitana", Content: "La clave está en la fermentación larga de la masa y el horno a 450 grados.", Category: "Cooking"},
		{ID: "302", Title: "Corte de Sushi Profesional", Content: "El arte del sashimi requiere cuchillos extremadamente afilados y pescado fresco.", Category: "Cooking"},
		{ID: "303", Title: "Especias en la Cocina India", Content: "El curry no es una especia, sino una mezcla compleja de comino, cúrcuma y cilantro.", Category: "Cooking"},
		{ID: "304", Title: "Técnicas de Pastelería Francesa", Content: "El macaron perfecto debe tener una base lisa y un interior tierno.", Category: "Cooking"},
		{ID: "305", Title: "Vinos para Maridaje", Content: "Los tintos robustos combinan con carnes rojas, mientras los blancos con mariscos.", Category: "Cooking"},

		// RELOAD TECH TOO (to maintain category consistency)
		{ID: "101", Title: "Kubernetes Cluster", Content: "Orquestación de microservicios con escalado automático.", Category: "Tech"},
		{ID: "110", Title: "Inteligencia Artificial", Content: "Desarrollo de redes neuronales profundas para visión.", Category: "Tech"},
	}

	client := &http.Client{Timeout: 10 * time.Second}

	for _, doc := range docs {
		data, _ := json.Marshal(doc)
		resp, err := client.Post("http://localhost:8080/index", "application/json", bytes.NewBuffer(data))
		if err != nil {
			fmt.Printf("Error indexando %s: %v\n", doc.Title, err)
			continue
		}
		resp.Body.Close()
		fmt.Printf("Documento indexado: [%s] Category:%s - %s\n", doc.ID, doc.Category, doc.Title)
	}

	fmt.Println("\n¡Seed de Deportes y Cocina finalizado!")
}
