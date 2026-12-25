package main

import (
	"encoding/csv"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	inputPath       = "../.resources/input.csv"
	outHTMLTemplate = ".resources/result.html"
	bom             = "\ufeff"
	layout          = "2006-01-02 15:04:05.000"
)

func main() {
	start := time.Now()

	// OPEN THE FILE
	f, err := os.Open(inputPath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// CREATE CSV READER
	r := csv.NewReader(f)
	r.Comma = ';'
	r.LazyQuotes = true // Protects against complex nested JSON quotes in log payloads.

	// READ THE FILE
	rows, err := r.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	// VALIDATE THE FILE
	if len(rows) < 2 {
		log.Fatal("no data rows was found")
	}

	// READ
	// Build header index map (handles the Unicode byte order mark (BOM) \ufeff and column order changes).
	// It helps to get concrete value by its index and map to LogEntry header's struct later.
	col := make(map[string]int, len(rows))
	for i, h := range rows[0] {
		header := strings.TrimSpace(strings.TrimPrefix(h, bom))
		col[header] = i
	}

	entries := make([]LogEntry, len(rows)-1)
	// Skipping the 1st line, because it contains headers.
	for i, row := range rows[1:] {
		// Helper to safely read a column by header name.
		get := func(name string) string {
			if idx, ok := col[name]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}

		// Parse timestamp: "2026-11-13 10:41:14.907".
		var ts time.Time
		if rawDateTime := get("serverEventDateTime"); rawDateTime != "" {
			ts, err = time.Parse(layout, get("serverEventDateTime"))
			if err != nil {
				log.Printf("row %d: invalid timestamp %q: %v", i+2, get("serverEventDateTime"), err)
			}
		}

		// Parse executionTimeLong: "34".
		var execTime int64
		if rawExec := get("executionTimeLong"); rawExec != "" {
			execTime, err = strconv.ParseInt(rawExec, 10, 64)
			if err != nil {
				log.Printf("row %d: invalid executionTimeLong %q: %v", i+2, get("executionTimeLong"), err)
			}
		}

		// Replace literal "\r" text in log payloads with actual newlines for cleaner <pre> rendering.
		getClean := func(name string) string {
			return strings.ReplaceAll(get(name), `\r`, "\n")
		}

		entries = append(entries, LogEntry{
			ServerEventDateTime: ts,
			LogLevel:            get("logLevel"),
			ServiceName:         get("serviceName"),
			DestinationService:  get("destinationService"),
			ErrorCode:           get("errorCode"),
			UserLogin:           get("userLogin"),
			EpkID:               get("epkId"),
			DigitalID:           get("digitalId"),
			DigitalUserID:       get("digitalUserId"),
			TraceParentID:       get("traceParentId"),
			RqUID:               get("rqUid"),
			Type:                get("type"),
			ExecutionTimeLong:   execTime,
			SessionID:           get("sessionId"),
			Message:             get("message"),
			RqMessage:           getClean("rqMessage"),
			RsMessage:           getClean("rsMessage"),
			StackTrace:          get("stackTrace"),
		})
	}

	log.Printf("Parsed %d rows in %s\n", len(entries), time.Since(start))

	// WRITE
	//
}

type LogEntry struct {
	ServerEventDateTime time.Time
	LogLevel            string
	ServiceName         string
	DestinationService  string
	ErrorCode           string
	UserLogin           string
	EpkID               string
	DigitalID           string
	DigitalUserID       string
	TraceParentID       string
	RqUID               string
	Type                string
	ExecutionTimeLong   int64
	SessionID           string
	Message             string
	RqMessage           string
	RsMessage           string
	StackTrace          string
}
