package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type job struct {
	id       string
	attempts int
}
type deliveryError struct {
	error
	temporary bool
}

func (a *app) claim(ctx context.Context) (job, error) {
	var j job
	err := a.db.QueryRowContext(ctx, `WITH due AS (
  SELECT lead_id FROM sync_jobs WHERE status IN ('Pending','Failed') AND next_attempt_at<=now()
  ORDER BY next_attempt_at,lead_id LIMIT 1 FOR UPDATE SKIP LOCKED
 ) UPDATE sync_jobs s SET attempts=s.attempts+1,next_attempt_at=now()+interval '30 seconds'
 FROM due WHERE s.lead_id=due.lead_id RETURNING s.lead_id,s.attempts`).Scan(&j.id, &j.attempts)
	return j, err
}
func (a *app) deliver(ctx context.Context, j job) error {
	if a.cfg.demoFailFirst && j.attempts == 1 {
		return deliveryError{errors.New("simulasi gangguan CRM sementara"), true}
	}
	var in leadInput
	err := a.db.QueryRowContext(ctx, `SELECT name,whatsapp,utm_source,utm_medium,utm_campaign,utm_content,utm_term FROM leads WHERE id=$1`, j.id).Scan(&in.Name, &in.WhatsApp, &in.Source, &in.Medium, &in.Campaign, &in.Content, &in.Term)
	if err != nil {
		return err
	}
	if a.cfg.crmMode == "demo" {
		_, err = a.db.ExecContext(ctx, `INSERT INTO crm_records (lead_id,ae_name,status) VALUES ($1,$2,'Baru') ON CONFLICT (lead_id) DO NOTHING`, j.id, "Alya Putri")
		return err
	}
	payload := map[string]any{"lead_id": j.id, "brand": brand, "name": in.Name, "whatsapp": in.WhatsApp,
		"utm_source": in.Source, "utm_medium": in.Medium, "utm_campaign": in.Campaign, "utm_content": in.Content, "utm_term": in.Term}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.crmURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.cfg.crmToken)
	req.Header.Set("Idempotency-Key", j.id)
	resp, err := a.client.Do(req)
	if err != nil {
		return deliveryError{err, true}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if (resp.StatusCode < 200 || resp.StatusCode >= 300) && resp.StatusCode != http.StatusConflict {
		return deliveryError{fmt.Errorf("CRM HTTP %d", resp.StatusCode), resp.StatusCode == 429 || resp.StatusCode >= 500}
	}
	// In HTTP mode, the CRM callback is the sole source of pipeline status.
	return nil
}
func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Second * time.Duration(1<<(attempt-1))
}
func (a *app) processOne(ctx context.Context) (bool, error) {
	j, err := a.claim(ctx)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	err = a.deliver(ctx, j)
	if err == nil {
		_, err = a.db.ExecContext(ctx, `UPDATE sync_jobs SET status='Sent',sent_at=now(),last_error='' WHERE lead_id=$1`, j.id)
		return true, err
	}
	var de deliveryError
	temporary := true
	if errors.As(err, &de) {
		temporary = de.temporary
	}
	delay := retryDelay(j.attempts)
	if !temporary {
		delay = 100 * 365 * 24 * time.Hour
	}
	_, updateErr := a.db.ExecContext(ctx, `UPDATE sync_jobs SET status='Failed',last_error=$2,next_attempt_at=now()+$3::interval WHERE lead_id=$1`, j.id, err.Error(), fmt.Sprintf("%f seconds", delay.Seconds()))
	if updateErr != nil {
		return true, updateErr
	}
	log.Printf("CRM delivery failed for lead %s (attempt %d, retryable %t): %v", j.id, j.attempts, temporary, err)
	return true, nil
}
func (a *app) worker(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			_, err := a.processOne(runCtx)
			cancel()
			if err != nil {
				log.Printf("worker error: %v", err)
			}
		}
	}
}
