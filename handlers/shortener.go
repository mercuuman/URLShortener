package handlers

import (
	"URLShortener/database"
	"URLShortener/utils"
	"encoding/json"
	"net/http"
)

func ShortenerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}
	originalUrl := r.FormValue("url")
	if originalUrl == "" {
		http.Error(w, "URL не указан", http.StatusBadRequest)
		return
	}
	shortUrl := utils.GenerateShort()

	err := database.InsertUrl(originalUrl, shortUrl)
	if err != nil {
		http.Error(w, "Не удалось создать короткий URL", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"short_url": shortUrl})
}

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	shortUrl := r.URL.Path[1:]
	originalUrl, err := database.GetOriginalUrl(shortUrl)
	if err != nil {
		http.Error(w, "URL не найден", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, originalUrl, http.StatusTemporaryRedirect)
}
