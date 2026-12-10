package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Complete    bool   `json:"complete"`
}

var tasks = []Task{
	{
		ID:          1,
		Description: "college home",
		Complete:    true,
	},
	{
		ID:          2,
		Description: "tution task",
		Complete:    true,
	},
}

func GetAllTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func CreateTask(w http.ResponseWriter, r *http.Request) {
	var task Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, "Invalid Input", http.StatusBadRequest)
		return
	}
	tasks = append(tasks, task)
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func GetTask(w http.ResponseWriter, r *http.Request){
	id := r.PathValue("id")
	ID,err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var NewTask Task
	Found := false

	for _ ,v := range tasks{
		if v.ID == ID{
			NewTask = v
			Found = true
			break
		}
	}

	if !Found {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(NewTask)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", GetAllTask)
	mux.HandleFunc("GET /tasks/{id}", GetTask)
	mux.HandleFunc("POST /tasks", CreateTask)

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("server start nhi hua")
		return
	}
	
}
