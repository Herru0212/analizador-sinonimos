package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"unicode"
)

type TokenResult struct {
	Original string
	Sinonimo string
}

type PageData struct {
	Resultados []TokenResult
	Total      int
	Diccionario map[string]string // Para mostrar la lista permitida
}

var basePairs = map[string]string{
	"Rápido": "Veloz", "Feliz": "Contento", "Triste": "Afligido",
	"Bonito": "Hermoso", "Inteligente": "Listo", "Fácil": "Sencillo",
	"Difícil": "Complicado", "Grande": "Enorme", "Pequeño": "Diminuto",
	"Cerca": "Próximo",
}

var lookup = make(map[string]string)

func init() {
	for k, v := range basePairs {
		lookup[strings.ToLower(k)] = v
		lookup[strings.ToLower(v)] = k
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Diccionario: basePairs}

	if r.Method == http.MethodPost {
		input := r.FormValue("palabras")
		words := strings.FieldsFunc(input, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})

		for _, w := range words {
			lowerW := strings.ToLower(w)
			if sinonimo, exists := lookup[lowerW]; exists {
				data.Resultados = append(data.Resultados, TokenResult{
					Original: w,
					Sinonimo: sinonimo,
				})
				data.Total++
			}
		}
	}

	tmpl := template.Must(template.New("lexer").Parse(htmlTemplate))
	tmpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Servidor iniciado en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Lexer Pro</title>
    <style>
        body { font-family: 'Segoe UI', sans-serif; background: #f4f7f6; display: flex; gap: 20px; padding: 40px; justify-content: center; }
        .main-card { background: white; padding: 25px; border-radius: 12px; shadow: 0 4px 15px rgba(0,0,0,0.1); width: 500px; }
        .sidebar { background: #2c3e50; color: white; padding: 20px; border-radius: 12px; width: 250px; }
        h2, h3 { margin-top: 0; color: #1a73e8; }
        .sidebar h3 { color: #ecf0f1; border-bottom: 1px solid #7f8c8d; padding-bottom: 10px; }
        textarea { width: 100%; height: 60px; padding: 10px; border: 1px solid #ddd; border-radius: 5px; box-sizing: border-box; }
        button { width: 100%; padding: 12px; background: #1a73e8; color: white; border: none; border-radius: 5px; margin-top: 10px; cursor: pointer; }
        .res-table, .dict-table { width: 100%; border-collapse: collapse; margin-top: 15px; font-size: 0.9rem; }
        .res-table th { background: #1a73e8; color: white; }
        th, td { padding: 10px; border: 1px solid #eee; text-align: left; }
        .total-box { margin-top: 15px; padding: 10px; background: #e8f0fe; border-radius: 5px; text-align: center; font-weight: bold; }
        .dict-table td { color: #bdc3c7; border-color: #34495e; }
    </style>
</head>
<body>
    <div class="sidebar">
        <h3>Diccionario</h3>
        <table class="dict-table">
            {{range $left, $right := .Diccionario}}
            <tr><td>{{$left}} ↔ {{$right}}</td></tr>
            {{end}}
        </table>
    </div>

    <div class="main-card">
        <h2>Lexer de Sinónimos</h2>
        <form method="POST">
            <textarea name="palabras" placeholder="Escribe palabras del diccionario (ej: feliz rapido)..." required></textarea>
            <button type="submit">Analizar</button>
        </form>

        {{if .Resultados}}
        <table class="res-table">
            <thead>
                <tr><th>Entrada</th><th>Token Salida</th></tr>
            </thead>
            <tbody>
                {{range .Resultados}}
                <tr><td>{{.Original}}</td><td><strong>{{.Sinonimo}}</strong></td></tr>
                {{end}}
            </tbody>
        </table>
        <div class="total-box">Palabras analizadas en esta tanda: {{.Total}}</div>
        {{end}}
    </div>
</body>
</html>
`
