package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"

	"ticketOrderer/config"
	"ticketOrderer/internal/models"
	"ticketOrderer/internal/storage/pgstorage"
)

func TestIntegration(t *testing.T) {
	if os.Getenv("TICKETORDERER_INTEGRATION") != "1" {
		t.Skip("set TICKETORDERER_INTEGRATION=1 with the isolated Compose infrastructure running")
	}
	cacheAddr := testAddress("REDIS_PORT", "56379")
	broker := testAddress("KAFKA_PORT", "59092")
	dbPort, err := strconv.Atoi(testPort("POSTGRES_PORT", "55432"))
	if err != nil {
		t.Fatal(err)
	}
	database := config.DatabaseConfig{
		Host: "127.0.0.1", Port: dbPort, Username: "catalog", Password: "catalog", DBName: "catalog", SSLMode: "disable",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 4 * time.Second}
	catalog := &config.Config{HTTPAddr: freeAddress(t), GRPCAddr: freeAddress(t), RedisAddr: cacheAddr, Database: database}
	booking := &config.Config{HTTPAddr: freeAddress(t), CatalogGRPCAddr: catalog.GRPCAddr,
		KafkaBroker: freeAddress(t), BookingTTLSeconds: 900, Database: database}
	booking.Database.DBName = "booking"
	ticket := &config.Config{HTTPAddr: freeAddress(t), KafkaBroker: broker, Database: database}
	ticket.Database.DBName = "ticket"
	stopCatalog := startService(t, ctx, catalog, RunCatalog)
	stopBooking := startService(t, ctx, booking, RunBooking)
	// Билет должен выпуститься даже при запуске Ticket после оплаты.
	catalogURL := "http://" + catalog.HTTPAddr
	bookingURL := "http://" + booking.HTTPAddr
	ticketURL := "http://" + ticket.HTTPAddr
	waitFor(t, 3*time.Second, func() bool {
		response, err := client.Get(catalogURL + "/events")
		if err != nil {
			return false
		}
		response.Body.Close()
		return response.StatusCode == http.StatusOK
	})
	user := time.Now().UnixNano()
	seat := func(number int) map[string]any {
		return map[string]any{"sector": "A", "row_num": 1, "seat_num": number, "price_kopecks": 150000}
	}
	create := map[string]any{"name": "Integration concert", "event_date": "2035-02-01T10:00:00Z",
		"seats": []map[string]any{seat(1), seat(2), seat(3)}}
	request(t, client, "POST", catalogURL+"/events", 0, "", []byte(`{"unexpected":1}`), 400)
	request(t, client, "POST", catalogURL+"/events", 0, "", []byte(`{}`), 400)
	request(t, client, "GET", catalogURL+"/events/not-an-id", 0, "", nil, 400)
	event := decode[struct {
		ID    int64
		Seats []struct{ ID int64 }
	}](t, request(t, client, "POST", catalogURL+"/events", 0, "", asJSON(t, create), 201))
	if len(event.Seats) != 3 {
		t.Fatalf("got seats: %+v", event.Seats)
	}
	eventPath := fmt.Sprintf("/events/%d", event.ID)
	request(t, client, "GET", catalogURL+eventPath, 0, "", nil, 200)
	request(t, client, "GET", catalogURL+eventPath+"/seats", 0, "", nil, 200)
	request(t, client, "GET", fmt.Sprintf("%s%s/seats/%d", catalogURL, eventPath, event.Seats[0].ID), 0, "", nil, 200)
	request(t, client, "GET", catalogURL+"/events/9223372036854775807", 0, "", nil, 404)
	cache := redis.NewClient(&redis.Options{Addr: cacheAddr})
	defer cache.Close()
	key := fmt.Sprintf("catalog:event:v1:%d", event.ID)
	if ttl, err := cache.TTL(ctx, key).Result(); err != nil || ttl <= 0 {
		t.Fatalf("Redis TTL = %s, error %v", ttl, err)
	}
	request(t, client, "GET", catalogURL+eventPath, 0, "", nil, 200)
	// Возвращаемся к PostgreSQL, когда Redis недоступен.
	stopCatalog()
	catalog.RedisAddr = freeAddress(t)
	startService(t, ctx, catalog, RunCatalog)
	waitFor(t, 4*time.Second, func() bool {
		response, err := client.Get(catalogURL + eventPath)
		if err != nil {
			return false
		}
		response.Body.Close()
		return response.StatusCode == http.StatusOK
	})

	availabilityPath := bookingURL + eventPath + "/availability"
	waitFor(t, 4*time.Second, func() bool {
		response, err := client.Get(availabilityPath)
		if err != nil {
			return false
		}
		response.Body.Close()
		return response.StatusCode == http.StatusOK
	})
	seats := decode[[]models.Availability](t, request(t, client, "GET", availabilityPath, 0, "", nil, 200))
	if len(seats) != 3 || !seats[0].Available {
		t.Fatalf("availability: %+v", seats)
	}
	request(t, client, "GET", bookingURL+"/events/9223372036854775807/availability", 0, "", nil, 404)
	request(t, client, "GET", bookingURL+"/events/bad/availability", 0, "", nil, 400)
	request(t, client, "POST", bookingURL+"/orders", 0, "", nil, 401)
	request(t, client, "POST", bookingURL+"/orders", user, "", []byte(`{}`), 400)
	request(t, client, "POST", bookingURL+"/orders", user, "", asJSON(t, map[string]int64{"event_id": event.ID, "seat_id": 9223372036854775807}), 404)
	reserve := asJSON(t, map[string]int64{"event_id": event.ID, "seat_id": event.Seats[0].ID})

	type result struct {
		code int
		body []byte
		err  error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			code, body, err := doRequest(client, "POST", bookingURL+"/orders", user, "", reserve)
			results <- result{code, body, err}
		}()
	}
	var order models.Order
	statuses := map[int]int{}
	for range 2 {
		res := <-results
		if res.err != nil {
			t.Fatal(res.err)
		}
		statuses[res.code]++
		if res.code == 201 {
			order = decode[models.Order](t, res.body)
		}
	}
	if statuses[201] != 1 || statuses[409] != 1 || order.Status != "reserved" ||
		order.PriceKopecks != 150000 {
		t.Fatalf("reservations: %v, order: %+v", statuses, order)
	}
	orderPath := fmt.Sprintf("%s/orders/%d", bookingURL, order.ID)
	request(t, client, "GET", orderPath, user+1, "", nil, 404)
	request(t, client, "GET", orderPath, user, "", nil, 200)
	seats = decode[[]models.Availability](t, request(t, client, "GET", availabilityPath, 0, "", nil, 200))
	if seats[0].Available {
		t.Fatal("reserved seat is available")
	}

	expirePayload := asJSON(t, map[string]int64{"event_id": event.ID, "seat_id": event.Seats[1].ID})
	expiring := decode[models.Order](t, request(t, client, "POST", bookingURL+"/orders", user, "", expirePayload, 201))
	pool, err := pgstorage.OpenPool(ctx, databaseURL(booking))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "UPDATE orders SET expires_at = clock_timestamp() WHERE id = $1", expiring.ID); err != nil {
		t.Fatal(err)
	}
	expiredPath := fmt.Sprintf("%s/orders/%d", bookingURL, expiring.ID)
	request(t, client, "POST", expiredPath+"/pay", user, "", nil, 409)
	request(t, client, "POST", bookingURL+"/orders", user+1, "", expirePayload, 201)

	paid := decode[models.Order](t, request(t, client, "POST", orderPath+"/pay", user, "", nil, 200))
	if paid.Status != "paid" {
		t.Fatalf("paid order: %+v", paid)
	}
	request(t, client, "POST", orderPath+"/pay", user, "", nil, 200)
	request(t, client, "POST", bookingURL+"/orders", user+1, "", reserve, 409)
	var pending bool
	if err := pool.QueryRow(ctx, "SELECT NOT published FROM outbox WHERE order_id = $1", order.ID).Scan(&pending); err != nil || !pending {
		t.Fatalf("outbox entry after payment: pending=%v, error=%v", pending, err)
	}
	stopBooking()
	booking.KafkaBroker = broker
	startService(t, ctx, booking, RunBooking)
	waitFor(t, 12*time.Second, func() bool {
		var published bool
		err := pool.QueryRow(ctx, "SELECT published FROM outbox WHERE order_id = $1", order.ID).Scan(&published)
		return err == nil && published
	})
	startService(t, ctx, ticket, RunTicket)
	var tickets []models.Ticket
	waitFor(t, 15*time.Second, func() bool {
		code, body, err := doRequest(client, "GET", ticketURL+"/tickets/my", user, "", nil)
		if err != nil || code != 200 {
			return false
		}
		return json.Unmarshal(body, &tickets) == nil && len(tickets) == 1
	})
	ticketData := tickets[0]
	if ticketData.OrderID != order.ID || ticketData.EventID != event.ID {
		t.Fatalf("ticket: %+v", ticketData)
	}

	writer := kafka.Writer{Addr: kafka.TCP(broker), Topic: orderEventsTopic, RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond, Balancer: &kafka.Hash{}}
	defer writer.Close()
	duplicate := models.OrderPaid{Type: models.OrderPaidType, OrderID: order.ID, UserID: user,
		EventID: event.ID, SeatID: order.SeatID}
	marker := duplicate
	marker.OrderID = user
	marker.UserID = user + 1
	keyBytes := []byte(strconv.FormatInt(order.ID, 10))
	if err := writer.WriteMessages(ctx,
		kafka.Message{Key: keyBytes, Value: asJSON(t, duplicate)},
		kafka.Message{Key: keyBytes, Value: []byte("malformed")},
		kafka.Message{Key: keyBytes, Value: asJSON(t, marker)},
	); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 10*time.Second, func() bool {
		code, body, err := doRequest(client, "GET", ticketURL+"/tickets/my", marker.UserID, "", nil)
		if err != nil || code != 200 {
			return false
		}
		var received []models.Ticket
		return json.Unmarshal(body, &received) == nil && len(received) == 1 && received[0].OrderID == marker.OrderID
	})
	if got := decode[[]models.Ticket](t, request(t, client, "GET", ticketURL+"/tickets/my", user, "", nil, 200)); len(got) != 1 {
		t.Fatalf("duplicate tickets: %+v", got)
	}
	qrURL := fmt.Sprintf("%s/tickets/%s/qr", ticketURL, ticketData.ID)
	png := request(t, client, "GET", qrURL, user, "", nil, 200)
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("response is not PNG")
	}
	request(t, client, "GET", qrURL, user+1, "", nil, 404)
	request(t, client, "GET", ticketURL+"/tickets/bad/qr", user, "", nil, 400)
	verifyURL := ticketURL + "/tickets/verify"
	verify := asJSON(t, map[string]any{"event_id": event.ID, "qr_uuid": ticketData.QRUUID})
	request(t, client, "POST", verifyURL, user, "", verify, 403)
	request(t, client, "POST", verifyURL, user, "verifier", []byte(`{}`), 400)
	request(t, client, "POST", verifyURL, user, "verifier",
		asJSON(t, map[string]any{"event_id": event.ID + 1, "qr_uuid": ticketData.QRUUID}), 404)
	for range 2 {
		go func() {
			code, body, err := doRequest(client, "POST", verifyURL, user, "verifier", verify)
			results <- result{code, body, err}
		}()
	}
	statuses = map[int]int{}
	for range 2 {
		res := <-results
		if res.err != nil {
			t.Fatal(res.err)
		}
		statuses[res.code]++
	}
	if statuses[200] != 1 || statuses[409] != 1 {
		t.Fatalf("scan results: %v", statuses)
	}
}

func testPort(env, fallback string) string {
	if value := os.Getenv(env); value != "" {
		return value
	}
	return fallback
}

func testAddress(env, fallback string) string {
	return net.JoinHostPort("127.0.0.1", testPort(env, fallback))
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func startService(t *testing.T, parent context.Context, cfg *config.Config, run func(context.Context, *config.Config) error) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(parent)
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg) }()
	stop := sync.OnceFunc(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("service on %s: %v", cfg.HTTPAddr, err)
		}
	})
	t.Cleanup(stop)
	return stop
}

func waitFor(t *testing.T, timeout time.Duration, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("condition timed out")
}

func asJSON(t *testing.T, value any) []byte {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	return value
}

func request(t *testing.T, client *http.Client, method, url string, user int64, role string, body []byte, want int) []byte {
	t.Helper()
	code, data, err := doRequest(client, method, url, user, role, body)
	if err != nil || code != want {
		t.Fatalf("%s %s: got %d (%s), want %d, error %v", method, url, code, data, want, err)
	}
	return data
}

func doRequest(client *http.Client, method, url string, user int64, role string, body []byte) (int, []byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if user != 0 {
		req.Header.Set("X-User-ID", strconv.FormatInt(user, 10))
	}
	req.Header.Set("X-Role", role)
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	return response.StatusCode, payload, err
}
