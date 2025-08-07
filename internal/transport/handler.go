package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"

	"06.08.25/archiver/internal/domain"
	"github.com/gorilla/mux"
)

type Archive interface {
	Create(ctx context.Context, task domain.Archive) error
	GetTask(ctx context.Context, id int64) (domain.Archive, error)
	AddUrl(ctx context.Context, id int64, url string) error
}

type Handler struct {
	archiveService Archive
}

func NewHandler(archive Archive) *Handler {
	return &Handler{
		archiveService: archive,
	}
}

func (h *Handler) InitRouter() *mux.Router {
	r := mux.NewRouter()
	r.Use(loggingMiddleware)

	tasks := r.PathPrefix("/tasks").Subrouter()
	{
		tasks.HandleFunc("", h.createTask).Methods(http.MethodPost)
		tasks.HandleFunc("/{id:[0-9]+}", h.getStatus).Methods(http.MethodGet)
		tasks.HandleFunc("/{id:[0-9]+}/urls", h.addUrl).Methods(http.MethodPost)
	}

	return r
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	reqBytes, err := ioutil.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var task domain.Archive
	if err = json.Unmarshal(reqBytes, &task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.archiveService.Create(context.TODO(), task)
	if err != nil {
		log.Println("CreateTask error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) getStatus(w http.ResponseWriter, r *http.Request) {
	id, err := getIdFromRequest(r)
	if err != nil {
		log.Println("getStatus() error:", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	task, err := h.archiveService.GetTask(context.TODO(), id)
	if err != nil {
		if errors.Is(err, domain.ErrTaskNotFound) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		log.Println("getStatus() error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	response, err := json.Marshal(task)
	if err != nil {
		log.Println("getStatus() error:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(response)
}

func getIdFromRequest(r *http.Request) (int64, error) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		return 0, err
	}

	if id == 0 {
		return 0, errors.New("id can't be 0")
	}

	return id, nil
}

type urlRequest struct {
	URL string `json:"url"`
}

func (h *Handler) addUrl(w http.ResponseWriter, r *http.Request) {
	id, err := getIdFromRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req urlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "missing url", http.StatusBadRequest)
		return
	}

	err = h.archiveService.AddUrl(context.TODO(), id, req.URL)
	if err != nil {
		if errors.Is(err, domain.ErrTaskNotFound) {
			http.Error(w, "task not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
