package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://app.ticketmaster.com/discovery/v2"
	stateFile      = "state.json"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime)
	loadEnv(".env")
	apiKey := os.Getenv("TM_API_KEY")
	webhookURL := os.Getenv("DISCORD_WEBHOOK_URL")
	country := os.Getenv("COUNTRY_CODE")
	if country == "" {
		country = "SG"
	}
	if apiKey == "" {
		log.Fatal("TM_API_KEY is required (set in .env)")
	}
	if webhookURL == "" {
		log.Print("WARNING: DISCORD_WEBHOOK_URL not set – webhooks disabled")
	} else {
		log.Printf("webhook configured, country=%s", country)
	}
	log.Print("monitor started (scan now, then every 1h)")

	client := newClient(apiKey)
	ticker := time.NewTicker(1 * time.Hour)
	run := func() {
		log.Print("scan started")
		if err := scanAndNotify(client, country, webhookURL); err != nil {
			log.Printf("scan error: %v", err)
		}
	}
	run()
	for range ticker.C {
		run()
	}
}

func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Fatalf("load .env: %v", err)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		val = strings.Trim(val, `"'"`)
		if key != "" && os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
	if err := s.Err(); err != nil {
		log.Fatalf("load .env: %v", err)
	}
}

type client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func newClient(apiKey string) *client {
	return &client{defaultBaseURL, apiKey, http.DefaultClient}
}

func (c *client) fetchEvents(query url.Values) (*EventsResponse, error) {
	if query == nil {
		query = make(url.Values)
	}
	query.Set("apikey", c.apiKey)
	u := c.baseURL + "/events.json?" + query.Encode()
	resp, err := c.http.Get(u)
	if err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("events API %d: %s", resp.StatusCode, string(body))
	}
	var out EventsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *client) fetchAllEvents(query url.Values) ([]Event, *PageInfo, error) {
	if query == nil {
		query = make(url.Values)
	}
	q := make(url.Values)
	for k, v := range query {
		q[k] = v
	}
	q.Set("page", "0")
	q.Set("size", "200")
	var all []Event
	var pageInfo *PageInfo
	for {
		resp, err := c.fetchEvents(q)
		if err != nil {
			return nil, nil, err
		}
		events := resp.Events()
		if len(events) == 0 {
			break
		}
		all = append(all, events...)
		if resp.Page != nil {
			pageInfo = resp.Page
			if resp.Page.Number+1 >= resp.Page.TotalPages {
				break
			}
			q.Set("page", fmt.Sprint(resp.Page.Number+1))
		} else {
			break
		}
	}
	return all, pageInfo, nil
}

type eventSummary struct {
	ID         string
	Name       string
	URL        string
	AreaMapURL string
	LocalDate  string
	LocalTime  string
	VenueName  string
	VenueCity  string
	ImageURL   string
}

func summarizeEvent(e *Event) eventSummary {
	s := eventSummary{ID: e.ID, Name: e.Name, URL: e.URL}
	s.AreaMapURL = strings.Replace(e.URL, "/ticket/area/", "/ticket/get-area-map/", 1)
	if e.Dates != nil && e.Dates.Start != nil {
		s.LocalDate = e.Dates.Start.LocalDate
		s.LocalTime = e.Dates.Start.LocalTime
	}
	if len(e.Images) > 0 {
		s.ImageURL = e.Images[0].URL
	}
	if e.EventEmbedded != nil && len(e.EventEmbedded.Venues) > 0 {
		v := &e.EventEmbedded.Venues[0]
		s.VenueName = v.Name
		if v.City != nil {
			s.VenueCity = v.City.Name
		}
	}
	return s
}

type snapshotEvent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Date        string `json:"date"`
	Venue       string `json:"venue"`
	ImageURL    string `json:"image_url"`
	PurchaseURL string `json:"purchase_url"`
	APIURL      string `json:"api_url"`
}

func snapshotFromSummary(s eventSummary) snapshotEvent {
	date := s.LocalDate
	if s.LocalTime != "" && s.LocalTime != "00:00:00" {
		date += " " + s.LocalTime
	}
	venue := s.VenueName
	if s.VenueCity != "" {
		venue += ", " + s.VenueCity
	}
	return snapshotEvent{
		ID: s.ID, Name: s.Name, Date: date, Venue: venue,
		ImageURL: s.ImageURL, PurchaseURL: s.URL, APIURL: s.AreaMapURL,
	}
}

func loadState() (map[string]snapshotEvent, error) {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var st struct {
		Events map[string]snapshotEvent `json:"events"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	if st.Events == nil {
		st.Events = make(map[string]snapshotEvent)
	}
	return st.Events, nil
}

func saveState(events map[string]snapshotEvent) error {
	data, err := json.MarshalIndent(struct {
		Events    map[string]snapshotEvent `json:"events"`
		UpdatedAt string                   `json:"updated_at"`
	}{events, time.Now().UTC().Format(time.RFC3339)}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile, data, 0644)
}

// sendOneDiscordWebhook sends one webhook for a single event (kind: "new", "removed", "updated").
func sendOneDiscordWebhook(webhookURL, kind string, e snapshotEvent) error {
	if webhookURL == "" {
		return nil
	}
	var color int
	var kindLabel string
	switch kind {
	case "new":
		color = 0x57F287 // green
		kindLabel = "New event"
	case "removed":
		color = 0xED4245 // red
		kindLabel = "Event removed"
	case "updated":
		color = 0xFEE75C // yellow
		kindLabel = "Event updated"
	default:
		color = 0x5865F2
		kindLabel = kind
	}
	desc := fmt.Sprintf("📅 **%s**\n📍 %s\n\n[Purchase tickets](%s) · [Seat map](%s)", e.Date, e.Venue, e.PurchaseURL, e.APIURL)
	if len(desc) > 3900 {
		desc = desc[:3900] + "\n…"
	}
	emb := map[string]interface{}{
		"title":       e.Name,
		"description": desc,
		"color":       color,
		"footer":      map[string]string{"text": kindLabel},
	}
	if e.ImageURL != "" {
		emb["thumbnail"] = map[string]string{"url": e.ImageURL}
	}
	body, _ := json.Marshal(struct {
		Embeds []map[string]interface{} `json:"embeds"`
	}{Embeds: []map[string]interface{}{emb}})
	resp, err := http.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Printf("webhook POST failed: %v", err)
		return err
	}
	bodyRead, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("webhook returned %d: %s", resp.StatusCode, string(bodyRead))
		return fmt.Errorf("webhook %d: %s", resp.StatusCode, string(bodyRead))
	}
	return nil
}

func snapshotEqual(a, b snapshotEvent) bool {
	return a.ID == b.ID && a.Name == b.Name && a.Date == b.Date && a.Venue == b.Venue &&
		a.ImageURL == b.ImageURL && a.PurchaseURL == b.PurchaseURL && a.APIURL == b.APIURL
}

func scanAndNotify(c *client, country, webhookURL string) error {
	events, _, err := c.fetchAllEvents(map[string][]string{"countryCode": {country}})
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	var filtered []Event
	for _, e := range events {
		if strings.Contains(strings.ToLower(e.Name), "harry potter") {
			continue
		}
		filtered = append(filtered, e)
	}
	events = filtered
	log.Printf("fetched %d events (after filter)", len(events))

	current := make(map[string]snapshotEvent)
	for i := range events {
		s := snapshotFromSummary(summarizeEvent(&events[i]))
		current[s.ID] = s
	}

	previous, err := loadState()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}
	if previous == nil {
		previous = make(map[string]snapshotEvent)
	}
	if len(previous) == 0 {
		log.Print("no previous state (first run)")
	} else {
		log.Printf("previous state: %d events", len(previous))
	}

	var newEv, removed, updated []snapshotEvent
	for id, cur := range current {
		prev, ok := previous[id]
		if !ok {
			newEv = append(newEv, cur)
			continue
		}
		if !snapshotEqual(prev, cur) {
			updated = append(updated, cur)
		}
	}
	for id, prev := range previous {
		if _, ok := current[id]; !ok {
			removed = append(removed, prev)
		}
	}

	hasChanges := len(newEv) > 0 || len(removed) > 0 || len(updated) > 0

	if hasChanges {
		log.Printf("changes: %d new, %d removed, %d updated", len(newEv), len(removed), len(updated))
	}
	if !hasChanges {
		log.Print("no changes – skipping webhook")
		return nil
	}
	if webhookURL == "" {
		log.Print("no webhook URL – skipping send")
		if err := saveState(current); err != nil {
			return fmt.Errorf("save state: %w", err)
		}
		return nil
	}

	sent := 0
	for _, e := range newEv {
		if err := sendOneDiscordWebhook(webhookURL, "new", e); err != nil {
			return fmt.Errorf("webhook new: %w", err)
		}
		sent++
		time.Sleep(500 * time.Millisecond) // avoid rate limit
	}
	for _, e := range removed {
		if err := sendOneDiscordWebhook(webhookURL, "removed", e); err != nil {
			return fmt.Errorf("webhook removed: %w", err)
		}
		sent++
		time.Sleep(500 * time.Millisecond)
	}
	for _, e := range updated {
		if err := sendOneDiscordWebhook(webhookURL, "updated", e); err != nil {
			return fmt.Errorf("webhook updated: %w", err)
		}
		sent++
		time.Sleep(500 * time.Millisecond)
	}
	log.Printf("sent %d webhooks (%d new, %d removed, %d updated)", sent, len(newEv), len(removed), len(updated))
	if err := saveState(current); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	log.Print("state saved")
	return nil
}
