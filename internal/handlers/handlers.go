package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// findHTMLFile ищет index.html в возможных расположениях
func findHTMLFile() (string, error) {
	// Возможные расположения файла
	possiblePaths := []string{
		"index.html",
		"./index.html",
		"../index.html",
		"../../index.html",
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("index.html not found in any of the expected locations")
}

// RootHandler обрабатывает корневой эндпоинт и возвращает HTML страницу
func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Находим HTML файл
	htmlPath, err := findHTMLFile()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error finding HTML file: %v", err), http.StatusInternalServerError)
		return
	}

	// Читаем и возвращаем HTML файл
	htmlContent, err := os.ReadFile(htmlPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading HTML file: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(htmlContent)
}

// UploadHandler обрабатывает загрузку файла и конвертацию
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим multipart форму с максимальным размером 10MB
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, fmt.Sprintf("Error parsing form: %v", err), http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting file from form: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	fileContent, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading file: %v", err), http.StatusInternalServerError)
		return
	}

	// Конвертируем содержимое в строку
	input := string(fileContent)

	// Используем функцию автоопределения из пакета service
	result, err := service.Convert(input)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error converting text: %v", err), http.StatusInternalServerError)
		return
	}

	// Создаем локальный файл для результата
	outputFilename := generateOutputFilename(header.Filename)
	err = os.WriteFile(outputFilename, []byte(result), 0644)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error writing result file: %v", err), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Conversion successful!\n\nInput: %s\n\nOutput: %s\n\nResult saved to: %s",
		input, result, outputFilename)
}

// generateOutputFilename генерирует имя для выходного файла
func generateOutputFilename(originalFilename string) string {
	// Получаем расширение оригинального файла
	ext := filepath.Ext(originalFilename)
	if ext == "" {
		ext = ".txt"
	}

	// Генерируем уникальное имя на основе времени
	timestamp := time.Now().UTC().Format("20060102_150405")
	baseName := filepath.Base(originalFilename)
	nameWithoutExt := baseName[:len(baseName)-len(ext)]

	return fmt.Sprintf("%s_converted_%s%s", nameWithoutExt, timestamp, ext)
}
