package main

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Evento struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	Nome       string      `json:"nome" binding:"required"`
	Local      string      `json:"local" binding:"required"`
	Data       string      `json:"data" binding:"required,datetime=2006-01-02"`
	Horario    string      `json:"horario" binding:"required,datetime=15:04"`
	Convidados []Convidado `json:"convidados" gorm:"foreignKey:EventoID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type Convidado struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Nome     string `json:"nome" binding:"required"`
	RG       string `json:"rg" binding:"required" gorm:"uniqueIndex:idx_evento_rg"`
	EventoID uint   `json:"evento_id" gorm:"uniqueIndex:idx_evento_rg"`
}

var DB *gorm.DB

func initDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL nao definida (veja .env.example)")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal("Falha ao conectar no banco de dados:", err)
	}

	if err := DB.AutoMigrate(&Evento{}, &Convidado{}); err != nil {
		log.Fatal("Falha na migracao do banco de dados:", err)
	}
}

var (
	adminUser     string
	adminPassword string
	jwtSecret     []byte
)

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s nao definida (veja .env.example)", key)
	}
	return v
}

type LoginInput struct {
	Usuario string `json:"usuario" binding:"required"`
	Senha   string `json:"senha" binding:"required"`
}

func loginHandler(c *gin.Context) {
	var in LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Usuário e senha são obrigatórios"})
		return
	}
	userOK := subtle.ConstantTimeCompare([]byte(in.Usuario), []byte(adminUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(in.Senha), []byte(adminPassword)) == 1
	if !userOK || !passOK {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "Usuário ou senha inválidos"})
		return
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   adminUser,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(8 * time.Hour)),
	})
	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		log.Printf("erro ao assinar token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": signed})
}

// AuthMiddleware exige Bearer token valido em /api, exceto /api/login
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if !strings.HasPrefix(path, "/api/") || path == "/api/login" {
			c.Next()
			return
		}
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || raw == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "Não autenticado"})
			return
		}
		_, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
			return jwtSecret, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"erro": "Token inválido ou expirado"})
			return
		}
		c.Next()
	}
}

// CORSMiddleware libera apenas a origem definida em CORS_ORIGIN
func CORSMiddleware() gin.HandlerFunc {
	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Vary", "Origin")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func main() {
	adminUser = mustEnv("ADMIN_USER")
	adminPassword = mustEnv("ADMIN_PASSWORD")
	jwtSecret = []byte(mustEnv("JWT_SECRET"))

	initDB()

	r := setupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func setupRouter() *gin.Engine {
	r := gin.Default()

	// Implementação Nativa e Absoluta de Headers
	r.Use(CORSMiddleware())
	r.Use(AuthMiddleware())

	r.POST("/api/login", loginHandler)

	r.GET("/api/eventos", func(c *gin.Context) {
		var eventos []Evento
		if err := DB.Find(&eventos).Error; err != nil {
			log.Printf("erro ao listar eventos: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		c.JSON(http.StatusOK, eventos)
	})

	r.GET("/api/eventos/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var evento Evento
		if err := DB.Preload("Convidados").First(&evento, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Evento não encontrado"})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{
			"evento":     evento,
			"convidados": evento.Convidados,
		})
	})

	r.POST("/api/eventos", func(c *gin.Context) {
		var novoEvento Evento
		if err := c.ShouldBindJSON(&novoEvento); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Campos obrigatórios ausentes ou inválidos"})
			return
		}
		if err := DB.Create(&novoEvento).Error; err != nil {
			log.Printf("erro ao criar evento: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		c.JSON(http.StatusCreated, novoEvento)
	})

	r.POST("/api/eventos/:id/convidados", func(c *gin.Context) {
		idStr := c.Param("id")
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var evento Evento
		if err := DB.First(&evento, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Evento não encontrado"})
			return
		}

		var novoConvidado Convidado
		if err := c.ShouldBindJSON(&novoConvidado); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Campos obrigatórios ausentes ou inválidos"})
			return
		}
		
		novoConvidado.EventoID = evento.ID
		if err := DB.Create(&novoConvidado).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{"erro": "RG já cadastrado neste evento"})
				return
			}
			log.Printf("erro ao criar convidado: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		
		c.JSON(http.StatusCreated, novoConvidado)
	})

	r.DELETE("/api/eventos/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		log.Printf("ID recebido para ação: [%s]", idStr)
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var evento Evento
		if err := DB.First(&evento, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Evento não encontrado"})
			return
		}
		
		if err := DB.Delete(&evento, idUint).Error; err != nil {
			log.Printf("erro ao excluir: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		c.Status(http.StatusNoContent)
	})

	r.DELETE("/api/convidados/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		log.Printf("ID recebido para ação: [%s]", idStr)
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var convidado Convidado
		if err := DB.First(&convidado, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Convidado não encontrado"})
			return
		}
		
		if err := DB.Delete(&convidado, idUint).Error; err != nil {
			log.Printf("erro ao excluir: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		c.Status(http.StatusNoContent)
	})

	r.PUT("/api/eventos/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		log.Printf("ID recebido para ação: [%s]", idStr)
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var evento Evento
		if err := DB.First(&evento, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Evento não encontrado"})
			return
		}

		var dadosNovos Evento
		if err := c.ShouldBindJSON(&dadosNovos); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Campos obrigatórios ausentes ou inválidos"})
			return
		}
		
		if err := DB.Model(&evento).Select("Nome", "Local", "Data", "Horario").Updates(dadosNovos).Error; err != nil {
			log.Printf("erro ao atualizar evento: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		
		c.JSON(http.StatusOK, evento)
	})

	r.PUT("/api/convidados/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		log.Printf("ID recebido para ação: [%s]", idStr)
		idUint, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
			return
		}
		
		var convidado Convidado
		if err := DB.First(&convidado, idUint).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"erro": "Convidado não encontrado"})
			return
		}

		var dadosNovos Convidado
		if err := c.ShouldBindJSON(&dadosNovos); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "Campos obrigatórios ausentes ou inválidos"})
			return
		}
		
		if err := DB.Model(&convidado).Select("Nome", "RG").Updates(dadosNovos).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{"erro": "RG já cadastrado neste evento"})
				return
			}
			log.Printf("erro ao atualizar convidado: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"erro": "Erro interno"})
			return
		}
		
		c.JSON(http.StatusOK, convidado)
	})

	return r
}
