package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrations embed.FS

const brand = "Kopi Reka"
const confirmation = "Terima kasih! Tim kemitraan kami akan menghubungi Anda melalui WhatsApp."

type config struct {
	adminEmail, adminPassword, sessionSecret, webOrigin string
	crmMode, crmURL, crmToken, callbackToken            string
	demoFailFirst                                       bool
}

type app struct {
	db     *sql.DB
	cfg    config
	client *http.Client
}

type leadInput struct {
	Name     string `json:"name"`
	WhatsApp string `json:"whatsapp"`
	Source   string `json:"utm_source"`
	Medium   string `json:"utm_medium"`
	Campaign string `json:"utm_campaign"`
	Content  string `json:"utm_content"`
	Term     string `json:"utm_term"`
}

var whatsappPattern = regexp.MustCompile(`^628[0-9]{8,11}$`)

func normalizeWhatsApp(raw string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(raw))
	if strings.HasPrefix(cleaned, "+62") {
		cleaned = "62" + strings.TrimPrefix(cleaned, "+62")
	}
	if strings.HasPrefix(cleaned, "08") {
		cleaned = "62" + cleaned[1:]
	}
	if !whatsappPattern.MatchString(cleaned) {
		return "", errors.New("Nomor WhatsApp Indonesia tidak valid.")
	}
	return cleaned, nil
}

func validateLead(in *leadInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 100 {
		return errors.New("Nama harus 2–100 karakter.")
	}
	phone, err := normalizeWhatsApp(in.WhatsApp)
	if err != nil {
		return err
	}
	in.WhatsApp = phone
	for _, p := range []*string{&in.Source, &in.Medium, &in.Campaign, &in.Content, &in.Term} {
		*p = strings.TrimSpace(*p)
		if utf8.RuneCountInString(*p) > 120 {
			return errors.New("Parameter campaign terlalu panjang.")
		}
	}
	return nil
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decode(r *http.Request, target any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return errors.New("Content-Type harus application/json.")
	}
	d := json.NewDecoder(io.LimitReader(r.Body, 4096))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return errors.New("JSON tidak valid.")
	}
	return nil
}

func (a *app) submitLead(w http.ResponseWriter, r *http.Request) {
	var in leadInput
	if err := decode(r, &in); err != nil {
		jsonResponse(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := validateLead(&in); err != nil {
		jsonResponse(w, 400, map[string]string{"error": err.Error()})
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		a.serverError(w, err)
		return
	}
	defer tx.Rollback()
	var id string
	// The unique constraint arbitrates concurrent inserts. Only the winner creates a job.
	err = tx.QueryRowContext(r.Context(), `INSERT INTO leads (brand,name,whatsapp,utm_source,utm_medium,utm_campaign,utm_content,utm_term)
  VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (brand,whatsapp) DO NOTHING RETURNING id`,
		brand, in.Name, in.WhatsApp, in.Source, in.Medium, in.Campaign, in.Content, in.Term).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		a.serverError(w, err)
		return
	}
	if err == nil {
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO sync_jobs (lead_id) VALUES ($1)`, id); err != nil {
			a.serverError(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		a.serverError(w, err)
		return
	}
	jsonResponse(w, 200, map[string]string{"message": confirmation})
}

func (a *app) serverError(w http.ResponseWriter, err error) {
	log.Printf("server error: %v", err)
	jsonResponse(w, 500, map[string]string{"error": "Terjadi gangguan. Silakan coba lagi."})
}

func sessionSignature(secret, payload string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}
func (a *app) issueSession(w http.ResponseWriter) {
	payload := strconv.FormatInt(time.Now().Add(12*time.Hour).Unix(), 10)
	token := base64.RawURLEncoding.EncodeToString([]byte(payload + "." + sessionSignature(a.cfg.sessionSecret, payload)))
	http.SetCookie(w, &http.Cookie{Name: "tracker_admin", Value: token, Path: "/api/admin", MaxAge: 43200, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(a.cfg.webOrigin, "https://")})
}
func (a *app) authenticated(r *http.Request) bool {
	c, err := r.Cookie("tracker_admin")
	if err != nil {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return false
	}
	parts := strings.Split(string(raw), ".")
	if len(parts) != 2 {
		return false
	}
	expiry, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().Unix() > expiry {
		return false
	}
	expected := sessionSignature(a.cfg.sessionSecret, parts[0])
	return hmac.Equal([]byte(parts[1]), []byte(expected))
}
func (a *app) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.authenticated(r) {
			jsonResponse(w, 401, map[string]string{"error": "Silakan masuk sebagai admin."})
			return
		}
		if r.Method != http.MethodGet && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != a.cfg.webOrigin {
			jsonResponse(w, 403, map[string]string{"error": "Origin tidak diizinkan."})
			return
		}
		next(w, r)
	}
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		jsonResponse(w, 400, map[string]string{"error": "Permintaan tidak valid."})
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !hmac.Equal([]byte(email), []byte(strings.ToLower(a.cfg.adminEmail))) || !hmac.Equal([]byte(in.Password), []byte(a.cfg.adminPassword)) {
		jsonResponse(w, 401, map[string]string{"error": "Email atau kata sandi salah."})
		return
	}
	a.issueSession(w)
	jsonResponse(w, 200, map[string]string{"message": "Berhasil masuk."})
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "tracker_admin", Value: "", Path: "/api/admin", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	jsonResponse(w, 200, map[string]string{"message": "Berhasil keluar."})
}

type leadRow struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	WhatsApp   string    `json:"whatsapp"`
	Source     string    `json:"utm_source"`
	Medium     string    `json:"utm_medium"`
	Campaign   string    `json:"utm_campaign"`
	Content    string    `json:"utm_content"`
	Term       string    `json:"utm_term"`
	SyncStatus string    `json:"sync_status"`
	CRMStatus  string    `json:"crm_status"`
	AE         string    `json:"ae_name"`
	Attempts   int       `json:"attempts"`
	CreatedAt  time.Time `json:"created_at"`
}

func (a *app) report(w http.ResponseWriter, r *http.Request) {
	source, campaign := r.URL.Query().Get("source"), r.URL.Query().Get("campaign")
	rows, err := a.db.QueryContext(r.Context(), `SELECT l.id,l.name,l.whatsapp,l.utm_source,l.utm_medium,l.utm_campaign,l.utm_content,l.utm_term,
  j.status,COALESCE(c.status,''),COALESCE(c.ae_name,''),j.attempts,l.created_at
  FROM leads l JOIN sync_jobs j ON j.lead_id=l.id LEFT JOIN crm_records c ON c.lead_id=l.id
  WHERE ($1='' OR l.utm_source=$1) AND ($2='' OR l.utm_campaign=$2) ORDER BY l.created_at DESC`, source, campaign)
	if err != nil {
		a.serverError(w, err)
		return
	}
	defer rows.Close()
	items := make([]leadRow, 0)
	summary := map[string]int{"unique_leads": 0, "sent": 0, "deals": 0, "pending": 0, "failed": 0}
	for rows.Next() {
		var x leadRow
		if err := rows.Scan(&x.ID, &x.Name, &x.WhatsApp, &x.Source, &x.Medium, &x.Campaign, &x.Content, &x.Term, &x.SyncStatus, &x.CRMStatus, &x.AE, &x.Attempts, &x.CreatedAt); err != nil {
			a.serverError(w, err)
			return
		}
		items = append(items, x)
		summary["unique_leads"]++
		if x.SyncStatus == "Sent" {
			summary["sent"]++
		}
		if x.CRMStatus == "Deal" {
			summary["deals"]++
		}
		if x.SyncStatus == "Pending" {
			summary["pending"]++
		}
		if x.SyncStatus == "Failed" {
			summary["failed"]++
		}
	}
	if err := rows.Err(); err != nil {
		a.serverError(w, err)
		return
	}
	jsonResponse(w, 200, map[string]any{"summary": summary, "leads": items, "mode": a.cfg.crmMode})
}
func (a *app) updateStatus(w http.ResponseWriter, r *http.Request) {
	if a.cfg.crmMode != "demo" {
		jsonResponse(w, 403, map[string]string{"error": "Inbox hanya tersedia dalam mode demo."})
		return
	}
	var in struct {
		LeadID string `json:"lead_id"`
		Status string `json:"status"`
	}
	if err := decode(r, &in); err != nil || (in.Status != "Dihubungi" && in.Status != "Deal") {
		jsonResponse(w, 400, map[string]string{"error": "Status tidak valid."})
		return
	}
	result, err := a.db.ExecContext(r.Context(), `UPDATE crm_records SET status=$1,updated_at=now() WHERE lead_id=$2 AND ((status='Baru' AND $1='Dihubungi') OR (status='Dihubungi' AND $1='Deal'))`, in.Status, in.LeadID)
	if err != nil {
		a.serverError(w, err)
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		jsonResponse(w, 409, map[string]string{"error": "Transisi status tidak tersedia."})
		return
	}
	jsonResponse(w, 200, map[string]string{"message": "Status CRM diperbarui."})
}
func (a *app) callbackStatus(w http.ResponseWriter, r *http.Request) {
	if a.cfg.crmMode != "http" || a.cfg.callbackToken == "" || !hmac.Equal([]byte(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")), []byte(a.cfg.callbackToken)) {
		jsonResponse(w, 401, map[string]string{"error": "Tidak diizinkan."})
		return
	}
	var in struct {
		LeadID string `json:"lead_id"`
		Status string `json:"status"`
		AE     string `json:"ae_name"`
	}
	if err := decode(r, &in); err != nil || (in.Status != "Baru" && in.Status != "Dihubungi" && in.Status != "Deal") || len(in.AE) > 100 {
		jsonResponse(w, 400, map[string]string{"error": "Payload tidak valid."})
		return
	}
	result, err := a.db.ExecContext(r.Context(), `INSERT INTO crm_records (lead_id,ae_name,status) VALUES ($3,COALESCE(NULLIF($2,''),'Menunggu AE CRM'),$1)
  ON CONFLICT (lead_id) DO UPDATE SET status=EXCLUDED.status,ae_name=COALESCE(NULLIF($2,''),crm_records.ae_name),updated_at=now()
  WHERE crm_records.status<>'Deal' OR EXCLUDED.status='Deal'`, in.Status, in.AE, in.LeadID)
	if err != nil {
		a.serverError(w, err)
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		jsonResponse(w, 200, map[string]string{"message": "Status diterima."})
		return
	}
	jsonResponse(w, 200, map[string]string{"message": "Status diterima."})
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { jsonResponse(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /api/leads", a.submitLead)
	mux.HandleFunc("POST /api/admin/login", a.login)
	mux.HandleFunc("POST /api/admin/logout", a.admin(a.logout))
	mux.HandleFunc("GET /api/admin/session", a.admin(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]bool{"authenticated": true})
	}))
	mux.HandleFunc("GET /api/admin/report", a.admin(a.report))
	mux.HandleFunc("POST /api/admin/status", a.admin(a.updateStatus))
	mux.HandleFunc("POST /api/crm/status", a.callbackStatus)
	return mux
}

func migrate(ctx context.Context, db *sql.DB, seed bool) error {
	files := []string{"migrations/001_init.sql"}
	if seed {
		files = append(files, "migrations/002_seed.sql")
	}
	for _, file := range files {
		raw, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		for _, statement := range strings.Split(string(raw), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err = tx.ExecContext(ctx, statement); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("%s: %w", file, err)
			}
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func main() {
	cfg := config{adminEmail: env("ADMIN_EMAIL", "admin@demo.id"), adminPassword: env("ADMIN_PASSWORD", "Demo123!"), sessionSecret: env("SESSION_SECRET", "local-demo-secret-change-for-deployment"), webOrigin: env("WEB_ORIGIN", "http://localhost:3000"), crmMode: env("CRM_MODE", "demo"), crmURL: os.Getenv("CRM_INTAKE_URL"), crmToken: os.Getenv("CRM_TOKEN"), callbackToken: os.Getenv("CRM_CALLBACK_TOKEN"), demoFailFirst: os.Getenv("DEMO_FAIL_FIRST_ATTEMPT") == "true"}
	if cfg.crmMode != "demo" && cfg.crmMode != "http" {
		log.Fatal("CRM_MODE must be demo or http")
	}
	if cfg.crmMode == "http" && (cfg.crmURL == "" || cfg.crmToken == "" || cfg.callbackToken == "") {
		log.Fatal("HTTP mode requires CRM_INTAKE_URL, CRM_TOKEN, CRM_CALLBACK_TOKEN")
	}
	db, err := sql.Open("pgx", env("DATABASE_URL", "postgres://tracker:tracker_local_only@localhost:5432/campaign_tracker?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}
	if err := migrate(ctx, db, env("SEED_DEMO", "true") != "false"); err != nil {
		log.Fatal(err)
	}
	a := &app{db: db, cfg: cfg, client: &http.Client{Timeout: 8 * time.Second}}
	go a.worker(context.Background())
	log.Println("API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", a.routes()))
}
