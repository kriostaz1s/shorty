package handler

import (
	"fmt"
	"io"
	"net/http"
	"shorty/internal/service"
	"strings"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}
func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	originalUrl := string(body)
	shortenUrl, err := h.service.ShortenURL(r.Context(), originalUrl)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	_, err = fmt.Fprint(w, shortenUrl)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
	}
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortenUrl := strings.TrimPrefix(r.URL.Path, "/")
	if shortenUrl == "" {
		Home(w, r)
		return
	}
	originalUrl, err := h.service.GetOriginalURL(r.Context(), shortenUrl)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	http.Redirect(w, r, originalUrl, http.StatusFound)
}

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "welcome to shorty!")
}

func Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Shorty is running!")
}
