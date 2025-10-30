package handlers

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

var indexHTML []byte

type Handlers struct {
	logger *log.Logger
}

func NewHandlers(logger *log.Logger) *Handlers {
	return &Handlers{logger: logger}
}

func (h *Handlers) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.New("index").Parse(string(indexHTML))
	if err != nil {
		h.logger.Printf("Template parse error: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, nil)
}

func (h *Handlers) UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	h.logger.Printf("Upload request | Content-Type: %s", r.Header.Get("Content-Type"))

	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		http.Error(w, "Expected multipart/form-data", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		h.logger.Printf("FormFile('myFile') error: %v", err)
		http.Error(w, "Ошибка: выберите файл (поле должно быть name=\"myFile\")", http.StatusBadRequest)
		return
	}
	defer file.Close()

	h.logger.Printf("File uploaded: %s (%d bytes)", header.Filename, header.Size)

	data, err := io.ReadAll(file)
	if err != nil {
		h.logger.Printf("Read error: %v", err)
		http.Error(w, "Не удалось прочитать файл", http.StatusInternalServerError)
		return
	}
	originalText := string(data)

	result, err := service.DetectAndConvert(originalText)
	if err != nil {
		h.logger.Printf("Conversion error: %v", err)
		http.Error(w, "Ошибка конвертации", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	filename := fmt.Sprintf("output_%s%s", time.Now().UTC().Format("20060102T150405Z"), ext)
	if err := os.WriteFile(filename, []byte(result), 0644); err != nil {
		h.logger.Printf("Save error: %v", err)
		http.Error(w, "Не удалось сохранить результат", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "УСПЕШНО!\n")
	fmt.Fprintf(w, "Файл сохранён как: %s\n\n", filename)

	fmt.Fprintf(w, "Исходный текст: %s\n", originalText)
	fmt.Fprintf(w, "Морзе: %s", result)
}
