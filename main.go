package main

import (
	"html/template"
	"net/http"
	"strconv"
)

func validarCedula(cedula string) bool {

	if len(cedula) != 10 {
		return false
	}

	provincia, err := strconv.Atoi(cedula[:2])

	if err != nil || provincia < 1 || provincia > 24 {
		return false
	}

	tercer := int(cedula[2] - '0')

	if tercer > 5 {
		return false
	}

	suma := 0

	for i := 0; i < 9; i++ {

		num := int(cedula[i] - '0')

		if i%2 == 0 {

			num *= 2

			if num > 9 {
				num -= 9
			}
		}

		suma += num
	}

	verificador := 10 - suma%10

	if verificador == 10 {
		verificador = 0
	}

	return verificador == int(cedula[9]-'0')

}

func inicio(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(
		template.ParseFiles(
			"templates/index.html",
		),
	)

	mensaje := ""

	if r.Method == "POST" {

		cedula := r.FormValue("cedula")

		if validarCedula(cedula) {
			mensaje = "✅ Datos válidos"
		} else {
			mensaje = "❌ Cédula inválida"
		}

	}

	tmpl.Execute(
		w,
		mensaje,
	)

}

func main() {

	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(
				http.Dir("static"),
			),
		),
	)

	http.HandleFunc(
		"/",
		inicio,
	)

	http.ListenAndServe(
		":8080",
		nil,
	)

}
