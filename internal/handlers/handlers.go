package handlers

import (
	
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)


func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загруженный файл
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	
	err := r.ParseMultipartForm(5 << 20)
	if err != nil {
		http.Error(w, "Ошибка парсинга формы", http.StatusInternalServerError)
		return
	}

	// 2. Получаем файл из формы (ключ "myFile" должен совпадать с name="myFile" в HTML!)
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка получения файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// 3. Читаем данные из файла
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	inputData := string(fileBytes)
	convertedResult, err := service.ConvertAvto(inputData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	
	timestamp := time.Now().UTC().String()
	timestamp = strings.ReplaceAll(timestamp, " ", "_")
	timestamp = strings.ReplaceAll(timestamp, ":", "-")

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	newFileName := timestamp + ext

	outLetter, err := os.Create(newFileName)
	if err != nil {
		http.Error(w, "Ошибка создания локального файла", http.StatusInternalServerError)
		return
	}
	defer outLetter.Close()

	
	_, err = outLetter.WriteString(convertedResult)
	if err != nil {
		http.Error(w, "Ошибка записи в файл", http.StatusInternalServerError)
		return
	}

	
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(convertedResult))
}