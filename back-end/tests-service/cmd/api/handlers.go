package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type jsonResponse struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func CreateStudent(w http.ResponseWriter, r *http.Request) {
	var s Student

	err := json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("dato: ", s.IdStudent)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = studentCollection.InsertOne(ctx, s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// json.NewEncoder(w).Encode(geo)

	respuesta := jsonResponse{
		Error:   false,
		Message: "tests-service: Dato estudiante almacenado",
	}
	json.NewEncoder(w).Encode(respuesta)
}

func ListStudent(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := studentCollection.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var ss []Student
	if err = cursor.All(ctx, &ss); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(ss)
}

func InfoStudent(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var s Student
	err := studentCollection.FindOne(ctx, bson.M{"idstudent": idParam}).Decode(&s)
	if err != nil {
		http.Error(w, "tests-service: Estudiante no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bson.M{
		"idstudent": s.IdStudent,
		"fname":     s.FirstName,
		"sname":     s.SecondName,
		"createdat": time.Now(),
	})
}

func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	var s Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{"$set": bson.M{
		"idstudent": s.IdStudent,
		"fname":     s.FirstName,
		"sname":     s.SecondName,
		"UpdatedAt": time.Now(),
	}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated Student
	err := studentCollection.FindOneAndUpdate(ctx, bson.M{"idstudent": idParam}, update, opts).Decode(&updated)
	if err != nil {
		http.Error(w, "tests-service: No se pudo actualizar", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(updated)
}
