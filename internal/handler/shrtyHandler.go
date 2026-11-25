package handler

import (
	"fmt"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "welcome to shorty!")
}

func Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Shorty is running!")
}
