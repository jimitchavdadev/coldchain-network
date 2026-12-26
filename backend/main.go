package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool *pgxpool.Pool
}

func (s *Server) initSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS custody_events (
			id BIGSERIAL,
			recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			shipment_code TEXT NOT NULL,
			party_name TEXT NOT NULL,
			hub_location TEXT NOT NULL,
			temp_c DOUBLE PRECISION NOT NULL,
			excursion_flag BOOLEAN NOT NULL DEFAULT FALSE,
			signature_hash TEXT NOT NULL,
			PRIMARY KEY (id, recorded_at)
		);
	`)
	if err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;`); err != nil {
		log.Printf("timescaledb extension notice: %v", err)
	}
	if _, err := s.pool.Exec(ctx, `SELECT create_hypertable('custody_events', 'recorded_at', if_not_exists => TRUE, migrate_data => TRUE);`); err != nil {
		log.Printf("hypertable notice: %v", err)
	}

	var count int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM custody_events`).Scan(&count); err == nil && count == 0 {
		_, _ = s.pool.Exec(ctx, `
			INSERT INTO custody_events (shipment_code, party_name, hub_location, temp_c, excursion_flag, signature_hash) VALUES
			('SHP-BIO-701', 'Origin Pharma Lab', 'Basel Cold Hub', 3.4, FALSE, 'sig-0x99a1'),
			('SHP-BIO-701', 'AeroFreight Carrier', 'Frankfurt Air Cargo', 4.1, FALSE, 'sig-0x71b4'),
			('SHP-BIO-702', 'Port Logistics', 'Rotterdam Reefer Terminal', 9.6, TRUE, 'sig-0xe209')
		`)
	}
	return nil
}

func parseAllowedOrigins(raw string) map[string]bool {
	origins := map[string]bool{}
	if strings.TrimSpace(raw) == "" {
		raw = "http://localhost:13606,http://127.0.0.1:13606"
	}
	for _, item := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" && trimmed != "*" {
			origins[trimmed] = true
		}
	}
	return origins
}

func corsMiddleware(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !allowed[origin] {
				if r.Method == http.MethodOptions {
					http.Error(w, "origin not allowed", http.StatusForbidden)
					return
				}
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	var count int
	if err := s.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM custody_events`).Scan(&count); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "coldchain-network-api", "events": count})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	shipmentFilter := strings.TrimSpace(r.URL.Query().Get("shipment_code"))
	query := `
		SELECT id, recorded_at, shipment_code, party_name, hub_location, temp_c, excursion_flag, signature_hash
		FROM custody_events
	`
	var args []any
	if shipmentFilter != "" {
		query += ` WHERE shipment_code = $1`
		args = append(args, shipmentFilter)
	}
	query += ` ORDER BY recorded_at DESC LIMIT 40`

	rows, err := s.pool.Query(r.Context(), query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	events := make([]CustodyEvent, 0)
	excursions := 0
	for rows.Next() {
		var ev CustodyEvent
		if err := rows.Scan(&ev.ID, &ev.RecordedAt, &ev.ShipmentCode, &ev.PartyName, &ev.HubLocation, &ev.TempC, &ev.ExcursionFlag, &ev.SignatureHash); err == nil {
			events = append(events, ev)
			if ev.ExcursionFlag {
				excursions++
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"metrics": map[string]any{
			"total_events": len(events),
			"excursions":   excursions,
		},
		"events": events,
	})
}

func (s *Server) handleHandover(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		ShipmentCode  string  `json:"shipment_code"`
		PartyName     string  `json:"party_name"`
		HubLocation   string  `json:"hub_location"`
		TempC         float64 `json:"temp_c"`
		SignatureHash string  `json:"signature_hash"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	body.ShipmentCode = strings.TrimSpace(body.ShipmentCode)
	body.PartyName = strings.TrimSpace(body.PartyName)
	body.HubLocation = strings.TrimSpace(body.HubLocation)
	body.SignatureHash = strings.TrimSpace(body.SignatureHash)
	if body.ShipmentCode == "" || body.PartyName == "" || body.HubLocation == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "shipment_code, party_name, and hub_location are required"})
		return
	}
	if body.TempC < -80 || body.TempC > 60 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "temp_c must be between -80 and 60"})
		return
	}
	if body.SignatureHash == "" {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%.2f", body.ShipmentCode, body.PartyName, body.HubLocation, body.TempC)))
		body.SignatureHash = "sig-" + hex.EncodeToString(sum[:6])
	}

	excursion := IsTemperatureExcursion(body.TempC, 2.0, 8.0)
	var id int64
	err := s.pool.QueryRow(r.Context(), `
		INSERT INTO custody_events (shipment_code, party_name, hub_location, temp_c, excursion_flag, signature_hash)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		body.ShipmentCode, body.PartyName, body.HubLocation, body.TempC, excursion, body.SignatureHash,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "excursion_flag": excursion, "signature_hash": body.SignatureHash})
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/custody/overview", s.handleOverview)
	mux.HandleFunc("/api/custody/handover", s.handleHandover)
	return corsMiddleware(parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS")), mux)
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://coldchain_net:coldchain_net_dev_password@127.0.0.1:16006/coldchain_net?sslmode=disable"
	}
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "14606"
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer pool.Close()

	srv := &Server{pool: pool}
	if err := srv.initSchema(ctx); err != nil {
		log.Fatalf("schema error: %v", err)
	}

	log.Printf("ColdChain Network API listening on 127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, srv.routes()))
}
