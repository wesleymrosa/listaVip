package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTest(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("abrir sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(1) // ":memory:" e por conexao
	t.Cleanup(func() { sqlDB.Close() })

	if err := db.AutoMigrate(&Evento{}, &Convidado{}); err != nil {
		t.Fatalf("migracao: %v", err)
	}
	DB = db
	adminUser = "admin"
	adminPassword = "senha-teste"
	jwtSecret = []byte("segredo-de-teste")

	return setupRouter()
}

func doRequest(t *testing.T, r *gin.Engine, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return v
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, quer %d; corpo: %s", w.Code, want, w.Body.String())
	}
}

func login(t *testing.T, r *gin.Engine) string {
	t.Helper()
	w := doRequest(t, r, http.MethodPost, "/api/login", gin.H{"usuario": "admin", "senha": "senha-teste"}, "")
	expectStatus(t, w, http.StatusOK)
	token := decode[map[string]string](t, w)["token"]
	if token == "" {
		t.Fatal("token vazio")
	}
	return token
}

func criarEvento(t *testing.T, r *gin.Engine, token string) Evento {
	t.Helper()
	w := doRequest(t, r, http.MethodPost, "/api/eventos", gin.H{
		"nome": "Festa", "local": "Clube", "data": "2026-12-31", "horario": "22:00",
	}, token)
	expectStatus(t, w, http.StatusCreated)
	return decode[Evento](t, w)
}

func TestSemLoginRetorna401(t *testing.T) {
	r := setupTest(t)

	w := doRequest(t, r, http.MethodGet, "/api/eventos", nil, "")
	expectStatus(t, w, http.StatusUnauthorized)

	w = doRequest(t, r, http.MethodGet, "/api/eventos", nil, "token-invalido")
	expectStatus(t, w, http.StatusUnauthorized)

	w = doRequest(t, r, http.MethodPost, "/api/login", gin.H{"usuario": "admin", "senha": "errada"}, "")
	expectStatus(t, w, http.StatusUnauthorized)
}

func TestEventoCriarEditarApagar(t *testing.T) {
	r := setupTest(t)
	token := login(t, r)

	ev := criarEvento(t, r, token)
	if ev.ID == 0 || ev.Nome != "Festa" {
		t.Fatalf("evento criado inesperado: %+v", ev)
	}

	path := fmt.Sprintf("/api/eventos/%d", ev.ID)
	w := doRequest(t, r, http.MethodPut, path, gin.H{
		"nome": "Festa Nova", "local": "Praia", "data": "2027-01-01", "horario": "20:30",
	}, token)
	expectStatus(t, w, http.StatusOK)
	if got := decode[Evento](t, w); got.Nome != "Festa Nova" || got.Local != "Praia" || got.Horario != "20:30" {
		t.Fatalf("evento editado inesperado: %+v", got)
	}

	w = doRequest(t, r, http.MethodPut, path, gin.H{
		"nome": "X", "local": "Y", "data": "31/12/2026", "horario": "20:30",
	}, token)
	expectStatus(t, w, http.StatusBadRequest)

	w = doRequest(t, r, http.MethodDelete, path, nil, token)
	expectStatus(t, w, http.StatusNoContent)

	w = doRequest(t, r, http.MethodGet, path, nil, token)
	expectStatus(t, w, http.StatusNotFound)
}

func TestConvidadoCriarEditarApagar(t *testing.T) {
	r := setupTest(t)
	token := login(t, r)
	ev := criarEvento(t, r, token)

	w := doRequest(t, r, http.MethodPost, fmt.Sprintf("/api/eventos/%d/convidados", ev.ID),
		gin.H{"nome": "Maria", "rg": "123"}, token)
	expectStatus(t, w, http.StatusCreated)
	cv := decode[Convidado](t, w)
	if cv.ID == 0 || cv.EventoID != ev.ID {
		t.Fatalf("convidado criado inesperado: %+v", cv)
	}

	path := fmt.Sprintf("/api/convidados/%d", cv.ID)
	w = doRequest(t, r, http.MethodPut, path, gin.H{"nome": "Maria Silva", "rg": "456", "evento_id": 999}, token)
	expectStatus(t, w, http.StatusOK)
	if got := decode[Convidado](t, w); got.Nome != "Maria Silva" || got.RG != "456" || got.EventoID != ev.ID {
		t.Fatalf("convidado editado inesperado: %+v", got)
	}

	w = doRequest(t, r, http.MethodDelete, path, nil, token)
	expectStatus(t, w, http.StatusNoContent)

	w = doRequest(t, r, http.MethodDelete, path, nil, token)
	expectStatus(t, w, http.StatusNotFound)
}
