package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestNormalizeWhatsApp(t *testing.T) {
	for _, raw := range []string{"081234567890", "6281234567890", "+62 812-3456-7890"} {
		got, err := normalizeWhatsApp(raw)
		if err != nil || got != "6281234567890" {
			t.Fatalf("%q: %q, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"0212345678", "628123", "abc", "+6281234567890x"} {
		if _, err := normalizeWhatsApp(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}
func TestRetryDelay(t *testing.T) {
	if retryDelay(1) != time.Second || retryDelay(3) != 4*time.Second || retryDelay(99) != 32*time.Second {
		t.Fatal("unexpected retry backoff")
	}
}

// Run with a disposable PostgreSQL database: TEST_DATABASE_URL=... go test ./...
func TestIntegrationConcurrentLeadRetryAndDeal(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := migrate(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`TRUNCATE crm_records,sync_jobs,leads CASCADE`); err != nil {
		t.Fatal(err)
	}
	a := &app{db: db, cfg: config{adminEmail: "admin@demo.id", adminPassword: "Demo123!", sessionSecret: "test-secret", webOrigin: "http://localhost:3000", crmMode: "demo", demoFailFirst: true}, client: &http.Client{Timeout: time.Second}}
	server := httptest.NewServer(a.routes())
	defer server.Close()
	payloads := []leadInput{
		{Name: "Calon Mitra", WhatsApp: "081234567890", Source: "meta", Medium: "paid_social", Campaign: "demo_kemitraan"},
		{Name: "Nama Lain", WhatsApp: "+62 812-3456-7890", Source: "google", Medium: "search", Campaign: "campaign_lain"},
	}
	var wg sync.WaitGroup
	responses := make([]string, 2)
	errs := make([]error, 2)
	for i := range payloads {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body, _ := json.Marshal(payloads[i])
			resp, err := http.Post(server.URL+"/api/leads", "application/json", bytes.NewReader(body))
			if err != nil {
				errs[i] = err
				return
			}
			defer resp.Body.Close()
			var result map[string]string
			err = json.NewDecoder(resp.Body).Decode(&result)
			errs[i] = err
			responses[i] = result["message"]
			if resp.StatusCode != 200 {
				errs[i] = sql.ErrNoRows
			}
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if responses[0] != confirmation || responses[1] != confirmation {
		t.Fatalf("different responses: %q", responses)
	}
	var count, jobs int
	if err := db.QueryRow(`SELECT count(*) FROM leads`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM sync_jobs`).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if count != 1 || jobs != 1 {
		t.Fatalf("lead=%d jobs=%d", count, jobs)
	}
	var id, source, campaign string
	if err := db.QueryRow(`SELECT id,utm_source,utm_campaign FROM leads`).Scan(&id, &source, &campaign); err != nil {
		t.Fatal(err)
	}
	if (source != "meta" || campaign != "demo_kemitraan") && (source != "google" || campaign != "campaign_lain") {
		t.Fatalf("mixed attribution: %s/%s", source, campaign)
	}
	processed, err := a.processOne(ctx)
	if err != nil || !processed {
		t.Fatalf("first delivery: %v %v", processed, err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM sync_jobs WHERE lead_id=$1`, id).Scan(&status); err != nil || status != "Failed" {
		t.Fatalf("expected Failed, got %s: %v", status, err)
	}
	if _, err := db.Exec(`UPDATE sync_jobs SET next_attempt_at=now()-interval '1 second' WHERE lead_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	processed, err = a.processOne(ctx)
	if err != nil || !processed {
		t.Fatalf("retry: %v %v", processed, err)
	}
	var attempts int
	if err := db.QueryRow(`SELECT status,attempts FROM sync_jobs WHERE lead_id=$1`, id).Scan(&status, &attempts); err != nil || status != "Sent" || attempts != 2 {
		t.Fatalf("retry result: %s/%d %v", status, attempts, err)
	}
	var crmCount int
	if err := db.QueryRow(`SELECT count(*) FROM crm_records WHERE lead_id=$1`, id).Scan(&crmCount); err != nil || crmCount != 1 {
		t.Fatalf("CRM records: %d %v", crmCount, err)
	}
	loginBody := bytes.NewBufferString(`{"email":"admin@demo.id","password":"Demo123!"}`)
	resp, err := http.Post(server.URL+"/api/admin/login", "application/json", loginBody)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("login %d", resp.StatusCode)
	}
	client := &http.Client{Timeout: time.Second}
	cookie := resp.Cookies()[0]
	for _, next := range []string{"Dihubungi", "Deal"} {
		body, _ := json.Marshal(map[string]string{"lead_id": id, "status": next})
		req, _ := http.NewRequest("POST", server.URL+"/api/admin/status", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		r, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatalf("status %s: %d", next, r.StatusCode)
		}
	}
	req, _ := http.NewRequest("GET", server.URL+"/api/admin/report?source="+source+"&campaign="+campaign, nil)
	req.AddCookie(cookie)
	r, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var report struct {
		Summary map[string]int `json:"summary"`
		Leads   []leadRow      `json:"leads"`
	}
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		t.Fatal(err)
	}
	if report.Summary["deals"] != 1 || report.Summary["sent"] != 1 || len(report.Leads) != 1 || report.Leads[0].CRMStatus != "Deal" {
		t.Fatalf("report: %+v", report)
	}
}

func TestIntegrationHTTPAdapterRetryAndCallback(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := migrate(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`TRUNCATE crm_records,sync_jobs,leads CASCADE`); err != nil {
		t.Fatal(err)
	}
	var keys []string
	crm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			t.Error("missing CRM token")
		}
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if len(keys) == 1 {
			http.Error(w, "temporary", 503)
			return
		}
		w.WriteHeader(201)
	}))
	defer crm.Close()
	a := &app{db: db, cfg: config{crmMode: "http", crmURL: crm.URL, crmToken: "secret-token", callbackToken: "callback-secret"}, client: &http.Client{Timeout: time.Second}}
	server := httptest.NewServer(a.routes())
	defer server.Close()
	resp, err := http.Post(server.URL+"/api/leads", "application/json", bytes.NewBufferString(`{"name":"Dara Fiktif","whatsapp":"081234567899","utm_source":"meta","utm_campaign":"demo_kemitraan"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("submit: %d", resp.StatusCode)
	}
	for i := 0; i < 2; i++ {
		processed, err := a.processOne(ctx)
		if err != nil || !processed {
			t.Fatalf("attempt %d: %v %v", i+1, processed, err)
		}
		if i == 0 {
			if _, err := db.Exec(`UPDATE sync_jobs SET next_attempt_at=now()-interval '1 second'`); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
		t.Fatalf("idempotency keys: %v", keys)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM sync_jobs`).Scan(&status); err != nil || status != "Sent" {
		t.Fatalf("sync status: %s %v", status, err)
	}
	var crmCount int
	if err := db.QueryRow(`SELECT count(*) FROM crm_records`).Scan(&crmCount); err != nil || crmCount != 0 {
		t.Fatalf("HTTP status should await callback: %d %v", crmCount, err)
	}
	body, _ := json.Marshal(map[string]string{"lead_id": keys[0], "status": "Deal", "ae_name": "AE CRM"})
	req, _ := http.NewRequest("POST", server.URL+"/api/crm/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer callback-secret")
	callback, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	callback.Body.Close()
	if callback.StatusCode != 200 {
		t.Fatalf("callback: %d", callback.StatusCode)
	}
	if err := db.QueryRow(`SELECT status FROM crm_records WHERE lead_id=$1`, keys[0]).Scan(&status); err != nil || status != "Deal" {
		t.Fatalf("CRM status: %s %v", status, err)
	}
}
