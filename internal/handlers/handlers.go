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

func RootHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	} else {
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		file, handler, err := r.FormFile("myFile")
		if err != nil {
			http.Error(w, "ошибка при получении файла", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		read, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		morse := service.MorseIdintification(string(read))
		if len(morse) < 1 {
			http.Error(w, "не удалось конвертировать", http.StatusInternalServerError)
			return
		}

		dirPath := "/Users/vladimir/go_projects/final-tasks/sprint-six-finale-task/myFile"
		err = os.MkdirAll(dirPath, 0755)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		root, err := os.OpenRoot(dirPath)
		if err != nil {
			http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
			return
		}
		defer root.Close()

		ext := filepath.Ext(handler.Filename)

		dst, err := root.Create(time.Now().UTC().String() + ext)
		if err != nil {
			http.Error(w, "ошибка при создании файла", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		fmt.Fprint(dst, morse)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(morse))
	}
}
