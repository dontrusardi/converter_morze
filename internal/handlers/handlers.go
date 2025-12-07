package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func ReturnHandler(res http.ResponseWriter, req *http.Request) {
	
	file, err := os.Open("index.html")
	if err != nil {
		http.Error(res, "error open file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	res.Header().Set("Content-type", "text/html; charset=utf-8")
	if _, err := io.Copy(res, file); err != nil {
		http.Error(res, "error copy file", http.StatusInternalServerError)
	}
}

func ConversionHandler(res http.ResponseWriter, req *http.Request) {
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		http.Error(res, "error parsing", http.StatusInternalServerError)
		return
	}

	file, header, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "error receiving file form", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(res, "error reading file", http.StatusInternalServerError)
		return
	}

	convResult, err := service.AutomaticDetection(string(fileData))
	if err != nil {
		http.Error(res, "error in service.AutomaticDetection", http.StatusInternalServerError)
		return
	}

	timestamp := time.Now().UTC().Format("20060102_150405")
	localFile := timestamp + filepath.Ext(header.Filename)
	log.Println("Creating file:", localFile)
	// Добавил проверку, так как с .String не работало, так как там запрещенные символы в названии.

	locFile, err := os.Create(localFile)
	if err != nil {
		log.Println("Error creating file:", err) // Это тоже для проверки, но как я понял нужно логировать каждую ошибку
		http.Error(res, "error creating file", http.StatusInternalServerError)
		return
	}
	defer locFile.Close()

	_, err = locFile.WriteString(convResult)
	if err != nil {
		http.Error(res, "error writing to file", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = res.Write([]byte(convResult))
	if err != nil {
		log.Println("error writing response:", err)
	}

}

func main() {
	http.HandleFunc("/", ReturnHandler)
	http.HandleFunc("/upload", ConversionHandler)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}