package Controlador

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"
	"tls-check/Api"
)

type ItemCache struct {
	Data      any
	CreatedAt time.Time
}

type ErrorCache struct {
	Message string `json:"error"`
	IsFinal bool   `json:"is_final"`
}

var (
	cacheResultados = make(map[string]ItemCache)
	cacheMutex      sync.RWMutex
	semaforoGroup   = make(chan struct{}, 5)
	cacheTTL        = time.Hour //se descarta despues de 1 hora
)

func obtenerDeCache(dominio string) (any, bool) {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	item, ok := cacheResultados[dominio]
	if !ok {
		return nil, false
	}

	if time.Since(item.CreatedAt) > cacheTTL {
		return nil, false
	}

	return item.Data, true
}

func guardarEnCache(dominio string, data interface{}) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	cacheResultados[dominio] = ItemCache{
		Data:      data,
		CreatedAt: time.Now(),
	}
}

func IniciarFront() {
	tmplCache := make(map[string]*template.Template)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		view := r.URL.Query().Get("view")
		if view != "single" && view != "multiple" {
			view = "single"
		}

		contentTemplate := "single_analysis.html"
		if view == "multiple" {
			contentTemplate = "multiple_analysis.html"
		}

		if tmpl, ok := tmplCache[contentTemplate]; ok {
			tmpl.ExecuteTemplate(w, "layout.html", nil)
			return
		}

		files := []string{
			filepath.Join("templates", "layout.html"),
			filepath.Join("templates", "security_results.html"),
			filepath.Join("templates", contentTemplate),
		}

		tmpl, err := template.ParseFiles(files...)
		if err != nil {
			http.Error(w, "Error: "+err.Error(), http.StatusInternalServerError)
			log.Printf("Template error: %v", err)
			return
		}

		tmplCache[contentTemplate] = tmpl

		if err := tmpl.ExecuteTemplate(w, "layout.html", nil); err != nil {
			log.Printf("Execute error: %v", err)
		}
	})

	http.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}

		var req struct{ Domain string }
		json.NewDecoder(r.Body).Decode(&req)
		dominio := strings.TrimSpace(req.Domain)

		if res, ok := obtenerDeCache(dominio); ok {
			json.NewEncoder(w).Encode(res)
			return
		}

		esperarDisponibilidad()
		resultado, err := Api.Analizar(dominio)
		if err != nil {
			fmt.Println(err)
			http.Error(w, err.Error(), 500)
			return
		}

		guardarEnCache(dominio, resultado)
		json.NewEncoder(w).Encode(resultado)
	})

	http.HandleFunc("/api/group", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}

		var req struct{ Domain string }
		json.NewDecoder(r.Body).Decode(&req)
		dominio := strings.TrimSpace(req.Domain)

		if res, ok := obtenerDeCache(dominio); ok {
			if errObj, isErr := res.(ErrorCache); isErr {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(errObj)
				return
			}
			json.NewEncoder(w).Encode(res)
			return
		}

		semaforoGroup <- struct{}{}
		defer func() { <-semaforoGroup }()

		esperarDisponibilidad()

		resultado, err := Api.Analizar(dominio)
		if err != nil {
			msg := err.Error()
			errData := ErrorCache{Message: msg, IsFinal: true}
			guardarEnCache(dominio, errData)
			fmt.Println(err)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errData)
			return
		}

		guardarEnCache(dominio, resultado)
		json.NewEncoder(w).Encode(resultado)
	})

	log.Println("Server: http://localhost:8281")
	log.Fatal(http.ListenAndServe(":8281", nil))
}

func extraerInfo() (int, int) {
	resultado, err := Api.Informacion()
	if err != nil {
		return 0, 500000
	}
	// numero de intentos definido intencionalmente menos los intentos actuales, tiempo hasta el siguiente intento
	return 5 - resultado.CurrentAssessments, resultado.NewAssessmentCoolOff
}

func esperarDisponibilidad() {
	for {
		intentosRestantes, tiempoEspera := extraerInfo()

		if intentosRestantes > 0 {
			return
		}

		fmt.Printf("Sin intentos. Esperando %d ms...\n", tiempoEspera)
		time.Sleep(time.Duration(tiempoEspera) * time.Millisecond)
	}
}

func LimpiarCache() {
	go func() {
		for {
			time.Sleep(40 * time.Minute) //cada 40 minutos se eliminan respuestas que teoricamente ya estan terminadas
			cacheMutex.Lock()
			for dominio, item := range cacheResultados {
				if time.Since(item.CreatedAt) > cacheTTL {
					delete(cacheResultados, dominio)
				}
			}
			cacheMutex.Unlock()
		}
	}()
}
