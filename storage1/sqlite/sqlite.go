package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/DhirenJung/students-api/internal/config"
	"github.com/DhirenJung/students-api/internal/config/types"

	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS student (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER 
	)`)

	if err != nil {
		return nil, err

	}
	return &Sqlite{
		Db: db,
	}, nil
}
func (s *Sqlite) CreateStudent(name string, email string, age int) (int, error) {

	stmt, _ := s.Db.Prepare("INSERT INTO STUDENT (name , email ,age ) VALUES (?,?,?)")
	defer stmt.Close()
	result, _ := stmt.Exec(name, email, age)
	lastId, _ := result.LastInsertId()

	return int(lastId), nil
}
func (s *Sqlite) GetStudentById(id int) (types.Students, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM students WHERE id=? LIMIT 1")
	if err != nil {
		return types.Students{}, err
	}
	defer stmt.Close()
	var student types.Students
	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err == sql.ErrNoRows {
		return types.Students{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
	}
	if err != nil {
		return types.Students{}, fmt.Errorf("query error :%w", err)
	}
	return student, nil
}
func (s *Sqlite) GetAllStudents() ([]types.Students, error) {
	stmt , err := s.Db.Prepare("SELECT id , name ,email, age FROM students")
	if err!=nil {
		return nil ,err 
	}
 defer stmt.Close()
 rows,err := stmt.Query()
 if err!=nil {
	return nil ,err 
}
defer rows.Close()
var students[]types.Students
for rows.Next() {
	var student types.Students
	err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err !=nil {
		return nil , err 
}
students = append (students , student)
}
return students, nil 
}