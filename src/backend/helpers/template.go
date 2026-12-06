package helpers

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aas-uas/src/backend/models"
)

var pageTemplates = loadPageTemplates()

// viewDir mencari direktori src/view dengan menelusuri ke atas dari CWD.
func viewDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return filepath.Join("src", "view")
	}
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, "src", "view")
		if _, err := os.Stat(filepath.Join(candidate, "layouts", "header.html")); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join("src", "view")
}

func loadPageTemplates() map[string]*template.Template {
	dir := viewDir()

	base := template.New("").Funcs(template.FuncMap{
		"formatRp":       formatRp,
		"formatTime":     formatTime,
		"join":           strings.Join,
		"isAdmin":        func(u *models.User) bool { return u != nil && u.Role == "Admin" },
		"isStaffOrAdmin": func(u *models.User) bool { return u != nil && (u.Role == "Staff" || u.Role == "Admin") },
	})

	base, err := base.ParseGlob(filepath.Join(dir, "layouts", "*.html"))
	if err != nil {
		log.Fatalf("template: gagal memuat layout: %v", err)
	}

	pages := []string{"index.html", "login.html", "cart.html", "orders.html", "staff.html", "admin.html"}
	out := make(map[string]*template.Template, len(pages))
	for _, page := range pages {
		clone, err := base.Clone()
		if err != nil {
			log.Fatalf("template: gagal clone untuk %s: %v", page, err)
		}
		tmpl, err := clone.ParseFiles(filepath.Join(dir, page))
		if err != nil {
			log.Fatalf("template: gagal memuat %s: %v", page, err)
		}
		out[page] = tmpl
	}
	return out
}

// Render mengeksekusi template halaman dan menulis HTML ke response.
func Render(w http.ResponseWriter, page string, data any) {
	tmpl, ok := pageTemplates[page]
	if !ok {
		http.Error(w, "template tidak ditemukan: "+page, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, page, data); err != nil {
		log.Printf("template: gagal render %s: %v", page, err)
		http.Error(w, "gagal render halaman", http.StatusInternalServerError)
	}
}

// formatRp memformat angka menjadi "Rp 85.000".
func formatRp(v any) string {
	var n int64
	switch x := v.(type) {
	case int64:
		n = x
	case int:
		n = int64(x)
	case int32:
		n = int64(x)
	case float64:
		n = int64(x)
	case float32:
		n = int64(x)
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "Rp -" + b.String()
	}
	return "Rp " + b.String()
}

// formatTime memformat waktu menjadi "02 Jan 2006 15:04".
func formatTime(v any) string {
	switch t := v.(type) {
	case time.Time:
		return t.Format("02 Jan 2006 15:04")
	case *time.Time:
		if t == nil {
			return "-"
		}
		return t.Format("02 Jan 2006 15:04")
	default:
		return "-"
	}
}
