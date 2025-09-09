package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	webPort       = "80"
	MongoUser     = "admin"
	MongoPassword = "onemaytest"
	mongoURL      = "mongodb://mongodb:27017/"
)

var (
	studentCollection *mongo.Collection
	courseCollection  *mongo.Collection
)

func main() {
	// log.Println("Iniciando servicio geo-service")
	clientOptions := options.Client().ApplyURI(mongoURL)
	clientOptions.SetAuth(options.Credential{
		Username: MongoUser,
		Password: MongoPassword,
	})

	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal("Error conectando a MongoDB:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Cerrar conexion
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	db := client.Database("repotests") // cámbialo según tu config
	studentCollection = db.Collection("students")
	courseCollection = db.Collection("courses")

	r := setupServer()
	err = http.ListenAndServe(":80", r)
	if err != nil {
		log.Panic("Error al iniciar tests-service!")
	}
	log.Printf("Servicio test-service iniciado, conexion con BD ok!")
}

func setupServer() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	// r.Use(render.SetContentType(render.ContentTypeJSON))
	// r.Use(middleware.AllowContentType("application/json"))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test-service-OK"))
	})
	r.Mount("/student", StudentRoutes())
	return r
}

func StudentRoutes() chi.Router {
	r := chi.NewRouter()
	r.Post("/create", CreateStudent)
	r.Get("/list", ListStudent)
	r.Get("/user/{id}/find", InfoStudent)
	r.Put("/user/{id}/update", UpdateStudent)
	return r
}
