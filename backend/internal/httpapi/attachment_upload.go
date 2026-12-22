// Приём вложений через multipart-запрос и проверка файла.
package httpapi

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func registerAttachmentUpload(mux *http.ServeMux, store appeals.Store) {
	mux.HandleFunc("POST /api/appeals/attachments", func(w http.ResponseWriter, r *http.Request) {
		number := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		appeal, err := store.ByTracking(r.Context(), number)
		if err != nil {
			fail(w, 404, "Обращение недоступно")
			return
		}
		// Ограничиваем размер тела HTTP-запроса.
		r.Body = http.MaxBytesReader(w, r.Body, 11*1024*1024)
		if err = r.ParseMultipartForm(1024 * 1024); err != nil {
			fail(w, 413, "Файл слишком большой или запрос некорректен")
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, header, err := r.FormFile("file")
		if err != nil {
			fail(w, 400, "Выберите файл")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, 10485761))
		if err != nil || len(data) > 10485760 || len(data) == 0 {
			fail(w, 400, "Размер файла должен быть от 1 байта до 10 МБ")
			return
		}
		// Определяем тип по содержимому, а не только по расширению.
		media := http.DetectContentType(data)
		allowed := strings.HasPrefix(media, "image/") || strings.HasPrefix(media, "audio/") || media == "video/webm" || media == "application/pdf"
		if !allowed {
			fail(w, 400, "Разрешены изображения, PDF и аудиозаписи")
			return
		}
		name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
		if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 255 || strings.ContainsAny(name, "\r\n\x00") {
			fail(w, 400, "Некорректное имя файла")
			return
		}
		// Передаём проверенный файл для записи в базу.
		attachment, err := store.Upload(r.Context(), appeal.ID, name, media, data)
		switch {
		case errors.Is(err, appeals.ErrClosed):
			fail(w, 409, "Обращение завершено")
		case errors.Is(err, appeals.ErrInvalid):
			fail(w, 400, "В обращении допускается до пяти файлов")
		case err != nil:
			fail(w, 503, "Файл не сохранён")
		default:
			writeJSON(w, 201, attachment)
		}
	})
}
