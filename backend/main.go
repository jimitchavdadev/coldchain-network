package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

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
	_, _ = s.pool.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;`)
	_, _ = s.pool.Exec(ctx, `SELECT create_hypertable('custody_events', 'recorded_at', if_not_exists => TRUE, migrate_data => TRUE);`)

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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	var count int
	_ = s.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM custody_events`).Scan(&count)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "coldchain-network-api", "events": count})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}
	rows, err := s.pool.Query(r.Context(), `
		SELECT id, recorded_at, shipment_code, party_name, hub_location, temp_c, excursion_flag, signature_hash
		FROM custody_events ORDER BY recorded_at DESC LIMIT 40
	`)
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
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "excursion_flag": excursion})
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

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", srv.handleHealth)
	mux.HandleFunc("/api/custody/overview", srv.handleOverview)
	mux.HandleFunc("/api/custody/handover", srv.handleHandover)

	log.Printf("ColdChain Network API listening on 127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, mux))
}
