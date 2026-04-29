package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/DhirenJung/students-api/internal/config/types"
	"github.com/DhirenJung/students-api/internal/config/utils/response"
	"github.com/DhirenJung/students-api/storage1"
	"github.com/go-playground/validator/v10"
)

func New(storage storage1.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating a student")
		var student types.Students
		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return

		}
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		//request validation
		if err := validator.New().Struct(student); err != nil {
			response.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return

		}

		lastId, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)
		slog.Info("user created sucessfully ", slog.String("userid", fmt.Sprint(lastId)))

		if err != nil {
			response.WriteJSON(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJSON(w, http.StatusCreated, map[string]int{"id": lastId})
		w.Write([]byte("Welcome to the Students API"))
	}
}
func GetById(storage storage1.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("getting a student ", slog.String("id", id))
		intId, err := strconv.Atoi(id)
		if err != nil {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid id")))
		}
		student, err := storage.GetStudentById(intId)
		if err != nil {
			slog.Error("error getting user ", slog.String("id ", id))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		response.WriteJSON(w, http.StatusOK, student)
	}
}
func GetList(storage storage1.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("getting all students")
		students, err := storage.GetAllStudents()
		if err !=nil {
			response.WriteJSON(w, http.StatusInternalServerError,err)
			return 
		}
		response.WriteJSON(w,http.StatusOK,students)
	}
}
