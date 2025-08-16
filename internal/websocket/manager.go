package websocket

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/LelouchFR/pixart-backend/internal/manager"
	"github.com/LelouchFR/pixart-backend/internal/utils"
	"github.com/gorilla/websocket"
)

var (
	websocketUpgrader = websocket.Upgrader{
		CheckOrigin: checkOrigin,
		ReadBufferSize: 1024,
		WriteBufferSize: 1024,
	}
)

type Manager struct {
	clients ClientList
	sync.RWMutex

	otps RetentionMap

	handlers map[string]EventHandler
}

func NewManager(ctx context.Context) *Manager {
	m := &Manager{
		clients: make(ClientList),
		handlers: make(map[string]EventHandler),
		otps: *NewRetentionMap(ctx, 5*time.Second),
	}

	m.setupEventHandlers()
	return m
}

func (m *Manager) setupEventHandlers() {
	m.handlers[EventSendPixel] = SendPixel
	m.handlers[EventGetCanvas] = GetCanvas
}

func SendPixel(even Event, c *Client) error {
	env, err := utils.NewEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.Database))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var send_pixel SendPixelEvent
	err = json.Unmarshal(even.Payload, &send_pixel)
	if err != nil {
		return err
	}

	user, err := manager.GetUser(db, send_pixel.From)
	if err != nil {
		return err
	}

	pixel_edit_count, err := manager.GetPixel(db, send_pixel.Pixel.X, send_pixel.Pixel.Y)
	if err != nil {
		return err
	}

	pixel := manager.NewPixel(send_pixel.Pixel.X, send_pixel.Pixel.Y, send_pixel.Pixel.Color, user.Id, pixel_edit_count.EditCount+1, time.Now())
	err = pixel.UpdatePixel(db)
	if err != nil {
		return err
	}

	return nil
}

func GetCanvas(even Event, c *Client) error {
	env, err := utils.NewEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.Database))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	canvas, err := manager.GetCanvas(db, 100, 100)
	if err != nil {
		return err
	}

	canvasJSON, err := json.Marshal(canvas)
	if err != nil {
		return err
	}

	event := &Event{
		Type:    EventGetCanvas,
		Payload: json.RawMessage(canvasJSON),
	}

	c.egress <- *event
	return nil
}

func (m *Manager) routeEvent(event Event, c *Client) error {
	if handler, ok := m.handlers[event.Type]; ok {
		if err := handler(event, c); err != nil {
			return err
		}
		return nil
	} else {
		return errors.New("there is no such event type")
	}
}

func (m *Manager) ServeWS(w http.ResponseWriter, r *http.Request) {
	otp := r.URL.Query().Get("otp")
	if otp == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if !m.otps.VerifyOTP(otp) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	log.Println("new connection")

	conn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := NewClient(conn, m)
	m.addClient(client)

	go client.readMessages()
	go client.writeMessages()
}

func (m *Manager) LoginHandler(w http.ResponseWriter, r *http.Request) {
	type userLoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req userLoginRequest // given from the frontend side

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	env, err := utils.NewEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.Database))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	user, err := manager.GetUser(db, req.Username) // from the database side
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// check if user and password are in the database and are equal
	if req.Username == user.Username && req.Password == user.Password {
		type response struct {
			OTP string `json:"otp"`
		}

		otp := m.otps.NewOTP()

		resp := response{
			OTP: otp.Key,
		}

		data, err := json.Marshal(resp)
		if err != nil {
			log.Println(err)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return
	}

	w.WriteHeader(http.StatusUnauthorized)
}

func CreateAccountHandler(w http.ResponseWriter, r *http.Request) {
	type userAccountCreationRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Department int `json:"department"`
	}

	var req userAccountCreationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	env, err := utils.NewEnvFile(".env")
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.Database))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Printf("%+v\n", req)

	_, err = manager.GetUser(db, req.Username)
	if err == nil {
		http.Error(w, "user already exists", http.StatusConflict)
		return
	}

	var id *int
	err = db.QueryRow("SELECT COALESCE(MAX(id), 0) FROM user;").Scan(&id)
	if err != nil {
		*id = 0
		http.Error(w, "Error trying to execute database query", http.StatusBadRequest)
		return
	}
	*id++

	newUser := manager.NewUser(*id, req.Username, req.Password, req.Department)
	err = newUser.CreateUser(db)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error Creating user: %v", err), http.StatusInternalServerError)
		return
	}

	fmt.Printf("New user %s has been created (user number %d)\n", newUser.Username, newUser.Id)

	w.WriteHeader(http.StatusOK)
	return
}

func (m *Manager) addClient(client *Client) {
	m.Lock()
	defer m.Unlock()

	m.clients[client] = true
}

func (m *Manager) removeClient(client *Client) {
	m.Lock()
	defer m.Unlock()

	if _, ok := m.clients[client]; ok {
		client.connection.Close()
		close(client.egress)
		delete(m.clients, client)
	}
}

func checkOrigin(r *http.Request) bool {
	allowedOrigins := map[string]bool{
		"http://localhost:5173": true,
		"http://192.168.1.27:5173": true,
		"http://localhost:4173": true,
		"http://192.168.1.27:4173": true,
	}

	for port := 8080; port <= 8085; port++ {
		allowedOrigins[fmt.Sprintf("http://localhost:%v", port)] = true
		allowedOrigins[fmt.Sprintf("https://localhost:%v", port)] = true
	}

	origin := r.Header.Get("Origin")
	return allowedOrigins[origin]
}
