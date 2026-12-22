// HTTP-обработчики получения метаданных и скачивания содержимого файлов с проверкой доступа.
package httpapi

import (
	"mime"
	"net/http"

	"github.com/anatolyevichdan-glitch/tochka/backend/internal/appeals"
)

func registerAttachmentRead(mux *http.ServeMux, store appeals.Store) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		appealID, employeeID, ok := attachmentAccess(w, r, store)
		if !ok {
			return
		}
		access := ` AND ($2='' OR EXISTS(SELECT 1 FROM appeals a WHERE a.id=attachments.appeal_id AND
			(a.expert_id::text=$2 OR EXISTS(SELECT 1 FROM appeal_colleagues c WHERE c.appeal_id=a.id AND c.employee_id::text=$2))))`
		if fileID := r.PathValue("file"); fileID != "" {
			if !uuidPattern.MatchString(fileID) {
				fail(w, 400, "Некорректный файл")
				return
			}
			var name, media string
			var data []byte
			err := store.Pool.QueryRow(r.Context(), `SELECT original_name,media_type,content FROM attachments
				JOIN attachment_content ON attachment_id=attachments.id WHERE appeal_id=$1 AND attachments.id=$3`+access, appealID, employeeID, fileID).Scan(&name, &media, &data)
			if err != nil {
				fail(w, 404, "Файл недоступен")
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
			w.Header().Set("Content-Type", media)
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
			w.Write(data)
			return
		}
		rows, err := store.Pool.Query(r.Context(), `SELECT id,original_name,media_type,size_bytes FROM attachments WHERE appeal_id=$1`+access+` ORDER BY created_at,id`, appealID, employeeID)
		if err != nil {
			fail(w, 503, "Файлы недоступны")
			return
		}
		defer rows.Close()
		result := make([]appeals.Attachment, 0)
		for rows.Next() {
			var item appeals.Attachment
			if err = rows.Scan(&item.ID, &item.Name, &item.Type, &item.Size); err != nil {
				fail(w, 503, "Файлы недоступны")
				return
			}
			result = append(result, item)
		}
		if rows.Err() != nil {
			fail(w, 503, "Файлы недоступны")
			return
		}
		writeJSON(w, 200, result)
	}
	mux.HandleFunc("GET /api/appeals/attachments", handler)
	mux.HandleFunc("GET /api/appeals/attachments/{file}", handler)
	mux.HandleFunc("GET /api/staff/appeals/{id}/attachments", handler)
	mux.HandleFunc("GET /api/staff/appeals/{id}/attachments/{file}", handler)
}
