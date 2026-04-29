package storage1

import (
	"github.com/DhirenJung/students-api/internal/config/types"
)

type Storage interface {
	CreateStudent(name string, email string, age int) (int, error)
	GetStudentById(id int) (types.Students, error)
	GetAllStudents() ([]types.Students, error)
}
