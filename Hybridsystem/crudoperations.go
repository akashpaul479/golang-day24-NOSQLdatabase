package hybridsystem

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MySQLInstance struct {
	DB *sql.DB
}

type MongoInstance struct {
	Client    *mongo.Client
	DB        *mongo.Database
	Lecturers *mongo.Collection
}

// students in Mysql
type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// lecturer in mongoDB
type Lecturer struct {
	ID    primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name  string             `json:"name" bson:"name"`
	Email string             `json:"email" bson:"email"`
}

// Hybrid handler holds both DBs
type HybridHandler struct {
	MySQL *MySQLInstance
	Mongo *MongoInstance
}

// Mysql CRUD operations (students)
func (h *HybridHandler) Createstudents(w http.ResponseWriter, r *http.Request) {
	var students Student
	_ = json.NewDecoder(r.Body).Decode(&students)

	_, err := h.MySQL.DB.Exec("INSERT INTO students(name , age , email) VALUES (? , ? , ?)", students.Name, students.Age, students.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(students)
}
func (h *HybridHandler) GetStudents(w http.ResponseWriter, r *http.Request) {
	rows, err := h.MySQL.DB.Query("SELECT id , name , age , email FROM students")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var student Student
		rows.Scan(&student.ID, &student.Name, &student.Age, &student.Email)
		students = append(students, student)
	}
	json.NewEncoder(w).Encode(students)
}

// MongoDB CRUD operations (Lecturers)
func (h *HybridHandler) CreateLecturers(w http.ResponseWriter, r *http.Request) {
	var lecturer Lecturer
	_ = json.NewDecoder(r.Body).Decode(&lecturer)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := h.Mongo.Lecturers.InsertOne(ctx, lecturer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(lecturer)
}
func (h *HybridHandler) GetLecturers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := h.Mongo.Lecturers.Find(ctx, bson.M{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var lecturers []Lecturer
	for cursor.Next(ctx) {
		var lecturer Lecturer
		cursor.Decode(&lecturer)
		lecturers = append(lecturers, lecturer)

	}
	json.NewEncoder(w).Encode(lecturers)
}

// DB connections
func ConnectMySQL() (*MySQLInstance, error) {
	db, err := sql.Open("mysql", os.Getenv("MYSQL_DSN"))
	if err != nil {
		return nil, err
	}
	return &MySQLInstance{DB: db}, nil
}
func ConnectMOngo() (*MongoInstance, error) {
	clientOptions := options.Client().ApplyURI(os.Getenv("MONGO_URI"))
	client, err := mongo.NewClient(clientOptions)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = client.Connect(ctx)
	if err != nil {
		return nil, err
	}
	db := client.Database(os.Getenv("MONGO_DB"))
	return &MongoInstance{
		Client:    client,
		DB:        db,
		Lecturers: db.Collection("lecturers"),
	}, nil
}

// main function

func CRUDoperations() {
	godotenv.Load()

	MySQLInstance, err := ConnectMySQL()
	if err != nil {
		log.Fatal(err)
	}
	MongoInstance, err := ConnectMOngo()
	if err != nil {
		log.Fatal(err)
	}

	ha := &HybridHandler{Mongo: MongoInstance, MySQL: MySQLInstance}
	r := mux.NewRouter()
	// MySQL routes
	r.HandleFunc("/students", ha.Createstudents).Methods("POST")
	r.HandleFunc("/students", ha.GetStudents).Methods("GET")
	r.HandleFunc("/students", ha.UpdateStudents).Methods("PUT")
	r.HandleFunc("/students/{id}", ha.Deletestudents).Methods("DELETE")

	// Mongo routes
	r.HandleFunc("/lecturers", ha.CreateLecturers).Methods("POST")
	r.HandleFunc("/lecturers", ha.GetLecturers).Methods("GET")
	r.HandleFunc("/lecturers", ha.Updatelecturers).Methods("PUT")
	r.HandleFunc("/lecturers/{id}", ha.Deletelecturers).Methods("DELETE")

	log.Println("Server rinning on port 8080")
	http.ListenAndServe(":8080", r)
}
