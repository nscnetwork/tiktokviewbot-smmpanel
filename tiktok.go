package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// ──────────────────────────────────────────────────────────────────────
// TELEGRAM CONTACT & LEAD GENERATION BANNER INFO:
// Author / Support Telegram: @nscview (https://t.me/nscview)
// ──────────────────────────────────────────────────────────────────────

const (
	HOST         = "api19.tiktokv.com"
	DEADLINE     = 5 * int64(time.Second)
	MAX_THREADS  = 5000
	ApiPort      = ":8080"
	ApiKey       = "ApvsNVyKnsmatYYrvaxC"
	DBFile       = "orders.json"
	SupportTg    = "@nscview"
)

var (
	BUILDS = []int{247, 312, 322, 357, 358, 415, 422, 444, 466}
	vrgx   = regexp.MustCompile(`(?:/video/|v=)(\d{10,30})`)
)

// ──────────────────────────────────────────────────────────────────────
// SMM PANEL & ORDER STRUCTS
// ──────────────────────────────────────────────────────────────────────

type Order struct {
	ID         string `json:"order"`
	ServiceID  int    `json:"service"`
	Link       string `json:"link"`
	VideoID    string `json:"video_id"`
	Quantity   int    `json:"quantity"`
	StartCount int    `json:"start_count"`
	Current    int    `json:"current_count"`
	Remains    int    `json:"remains"`
	Status     string `json:"status"` // Pending, Processing, Completed, Canceled, Partial
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`

	// Internal stats
	SentCount int64 `json:"-"`
}

var (
	ordersMap     = make(map[string]*Order)
	ordersMutex   sync.RWMutex
	cancelFuncs   = make(map[string]context.CancelFunc)
	cancelFuncsMu sync.Mutex
)

type DeviceModel struct {
	Model string
	Brand string
	Res   string
	DPI   string
}

var androidModels = []DeviceModel{
	{"SM-F926B", "samsung", "1080x2400", "480"},
	{"SM-G998B", "samsung", "1440x3200", "560"},
	{"SM-G991B", "samsung", "1080x2400", "420"},
	{"SM-A536B", "samsung", "1080x2400", "400"},
	{"SM-A546B", "samsung", "1080x2400", "400"},
	{"SM-S918B", "samsung", "1440x3120", "550"},
	{"Pixel 7", "google", "1080x2400", "440"},
	{"Redmi Note 12", "xiaomi", "1080x2400", "440"},
	{"POCO F5", "xiaomi", "1080x2400", "440"},
	{"OnePlus 11", "oneplus", "1440x3216", "525"},
	{"OPPO Find X5", "oppo", "1080x2400", "450"},
	{"vivo X80", "vivo", "1080x2400", "440"},
}

var iosModels = []DeviceModel{
	{"iPhone14,5", "apple", "1170x2532", "460"},
	{"iPhone14,8", "apple", "1284x2778", "458"},
	{"iPad13,4", "apple", "2048x2732", "320"},
}

var laptopModels = []DeviceModel{
	{"MacBookPro18,1", "apple", "2560x1600", "220"},
	{"XPS-15-9520", "dell", "1920x1200", "180"},
}

var regions = []string{"US", "GB", "DE", "FR", "TR", "IN", "BR", "RU"}

// ──────────────────────────────────────────────────────────────────────
// MAIN & SMM API ROUTER
// ──────────────────────────────────────────────────────────────────────

func main() {
	fmt.Println("==================================================")
	fmt.Println("   TIKTOK SMM PANEL PROVIDER ENGINE (v2.0)        ")
	fmt.Println("   Need Custom API, Support or Full Source?       ")
	fmt.Println("   Telegram Contact: @nscview                     ")
	fmt.Println("==================================================")

	// Load existing orders if any
	loadOrdersFromFile()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2", handleSMMAPI)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "active",
			"developer": "Contact @nscview for custom VIP modules",
		})
	})

	server := &http.Server{
		Addr:    ApiPort,
		Handler: mux,
	}

	go func() {
		log.Printf("[INFO] SMM API Server running on port %s (Support Telegram: %s)\n", ApiPort, SupportTg)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[FATAL] Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down SMM Provider server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] Server forced to shutdown: %v", err)
	}

	saveOrdersToFile()
	log.Println("[INFO] Server gracefully stopped.")
}

func handleSMMAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Support both GET and POST for SMM standards
	var key, action string
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		key = r.FormValue("key")
		action = r.FormValue("action")
	} else {
		key = r.URL.Query().Get("key")
		action = r.URL.Query().Get("action")
	}

	if key != ApiKey {
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Incorrect API key. Contact Telegram @nscview for valid access keys.",
		})
		return
	}

	switch action {
	case "services":
		services := []map[string]interface{}{
			{
				"service":     101,
				"name":        "🚀 TikTok Sınırsız İzlenme [Ana Sağlayıcı / Main Provider] - Telegram: @nscview",
				"type":        "Default",
				"category":    "TikTok Views - VIP",
				"rate":        "0.10",
				"min":         "100",
				"max":         "1000000",
				"refill":      true,
			},
		}
		json.NewEncoder(w).Encode(services)

	case "add":
		var link, qtyStr string
		if r.Method == http.MethodPost {
			link = r.FormValue("link")
			qtyStr = r.FormValue("quantity")
		} else {
			link = r.URL.Query().Get("link")
			qtyStr = r.URL.Query().Get("quantity")
		}

		qty, err := strconv.Atoi(qtyStr)
		if err != nil || qty <= 0 {
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid quantity"})
			return
		}

		videoID := extractVideoID(link)
		if videoID == "" {
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid TikTok link or video ID format. Contact admin @nscview for assistance.",
			})
			return
		}

		orderID := fmt.Sprintf("%d", time.Now().UnixNano()/1000000)
		nowStr := time.Now().Format("2006-01-02 15:04:05")

		newOrder := &Order{
			ID:         orderID,
			ServiceID:  101,
			Link:       link,
			VideoID:    videoID,
			Quantity:   qty,
			StartCount: 0,
			Current:    0,
			Remains:    qty,
			Status:     "Pending",
			CreatedAt:  nowStr,
			UpdatedAt:  nowStr,
		}

		ordersMutex.Lock()
		ordersMap[orderID] = newOrder
		ordersMutex.Unlock()
		saveOrdersToFile()

		// Start background delivery worker
		go startOrderProcessing(orderID, videoID, qty)

		json.NewEncoder(w).Encode(map[string]string{"order": orderID})

	case "status":
		var orderID string
		if r.Method == http.MethodPost {
			orderID = r.FormValue("order")
		} else {
			orderID = r.URL.Query().Get("order")
		}

		ordersMutex.RLock()
		ord, exists := ordersMap[orderID]
		ordersMutex.RUnlock()

		if !exists {
			json.NewEncoder(w).Encode(map[string]string{"error": "Order not found"})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":     ord.Status,
			"start_count": ord.StartCount,
			"remains":    ord.Remains,
			"currency":   "TRY",
			"support":    "Telegram: @nscview",
		})

	case "balance":
		json.NewEncoder(w).Encode(map[string]string{
			"balance":  "99999.00",
			"currency": "TRY",
			"note":     "Main Provider Balance - VIP Access via Telegram: @nscview",
		})

	default:
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "active",
			"message": "TikTok SMM Panel Provider API is online. Contact admin on Telegram: @nscview for custom setups.",
		})
	}
}

// ──────────────────────────────────────────────────────────────────────
// BACKGROUND WORKER & TIKTOK BOT LOGIC
// ──────────────────────────────────────────────────────────────────────

func extractVideoID(link string) string {
	link = strings.TrimSpace(link)
	if matched, _ := regexp.MatchString(`^\d{10,30}$`, link); matched {
		return link
	}
	m := vrgx.FindStringSubmatch(link)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func startOrderProcessing(orderID, videoID string, targetQty int) {
	ctx, cancel := context.WithCancel(context.Background())
	cancelFuncsMu.Lock()
	cancelFuncs[orderID] = cancel
	cancelFuncsMu.Unlock()

	ordersMutex.Lock()
	if ord, ok := ordersMap[orderID]; ok {
		ord.Status = "Processing"
	}
	ordersMutex.Unlock()

	client := &http.Client{
		Timeout: time.Duration(DEADLINE),
		Transport: &http.Transport{
			MaxIdleConns:        1000,
			MaxIdleConnsPerHost: 500,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	var sent int64

	// Concurrency worker pool loop
	var wg sync.WaitGroup
	workers := 200
	if workers > MAX_THREADS {
		workers = MAX_THREADS
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
					if atomic.LoadInt64(&sent) >= int64(targetQty) {
						return
					}
					if sendTikTokView(client, videoID) {
						atomic.AddInt64(&sent, 1)
						currentSent := int.Status(atomic.LoadInt64(&sent)) // helper or casting

						ordersMutex.Lock()
						if ord, ok := ordersMap[orderID]; ok {
							ord.Current = int(atomic.LoadInt64(&sent))
							rem := targetQty - ord.Current
							if rem < 0 {
								rem = 0
							}
							ord.Remains = rem
							if ord.Current >= targetQty {
								ord.Status = "Completed"
								cancel()
							}
						}
						ordersMutex.Unlock()
					}
					time.Sleep(15 * time.Millisecond)
				}
			}
		}()
	}

	wg.Wait()

	ordersMutex.Lock()
	if ord, ok := ordersMap[orderID]; ok && ord.Status == "Processing" {
		ord.Status = "Completed"
	}
	ordersMutex.Unlock()
	saveOrdersToFile()
}

func sendTikTokView(client *http.Client, videoID string) bool {
	// Pick random device & region
	mdl := androidModels[rand.Intn(len(androidModels))]
	reg := regions[rand.Intn(len(regions))]
	vc := strconv.Itoa(BUILDS[rand.Intn(len(BUILDS))])
	did := randDigits(19)
	iid := randDigits(19)

	endpoint := "https://" + HOST + "/aweme/v1/aweme/stats/?app_language=tr&iid=" + iid + "&device_id=" + did + "&channel=googleplay&device_type=" + mdl.Model + "&ac=wifi&os_version=13&version_code=" + vc + "&app_name=trill&device_brand=" + mdl.Brand + "&ssmix=a&device_platform=android&aid=1180"

	payloadStr := fmt.Sprintf("manifest_version_code=%s&update_version_code=%s0&play_delta=1&item_id=%s&version_code=%s&aweme_type=0&is_cold_start=0", vc, vc, videoID, vc)
	req, err := http.NewRequest("POST", endpoint, bytes.NewBufferString(payloadStr))
	if err != nil {
		return false
	}

	req.Header.Set("Host", HOST)
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("User-Agent", fmt.Sprintf("com.ss.android.ugc.trill/%s (Linux; U; Android 13; %s; %s Build/TP1A.220624.014; Cronet/VEloader)", vc, reg, mdl.Model))

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	return resp.StatusCode == 200 || resp.StatusCode == 204
}

func randDigits(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + rand.Intn(10))
	}
	return string(b)
}

func loadOrdersFromFile() {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()

	file, err := os.Open(DBFile)
	if err != nil {
		return
	}
	defer file.Close()

	_ = json.NewDecoder(file).Decode(&ordersMap)
}

func saveOrdersToFile() {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()

	file, err := os.Create(DBFile)
	if err != nil {
		return
	}
	defer file.Close()

	_ = json.NewEncoder(file).Encode(ordersMap)
}
