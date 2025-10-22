package main

import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    // HTML básico con mensaje e imagen
    html := `
    <!DOCTYPE html>
    <html lang="es">
    <head>
        <meta charset="UTF-8">
        <title>Alumno UOC</title>
        <style>
            body {
                font-family: Arial, sans-serif;
                text-align: center;
                margin-top: 60px;
                background-color: #f4f4f4;
            }
            h1 {
                color: #003366;
            }
            img {
                margin-top: 20px;
                border-radius: 10px;
                box-shadow: 0px 0px 10px rgba(0,0,0,0.3);
            }
        </style>
    </head>
    <body>
        <h1>Soy alumno de la UOC</h1>
        <img src="/static/uoc.png" alt="Logo UOC" width="250">
    </body>
    </html>
    `
    fmt.Fprint(w, html)
}

func main() {
    // Servir archivos estáticos (como la imagen)
    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    // Ruta principal
    http.HandleFunc("/", handler)

    fmt.Println("Servidor web en ejecución en http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
