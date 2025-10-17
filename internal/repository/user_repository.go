package repository

import (
	"context"
	"project-2/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	ctx    *context.Context
	dbPool *pgxpool.Pool
}

func NewUserRepository(ctx *context.Context, dbPool *pgxpool.Pool) *UserRepository {
	r := UserRepository{
		ctx:    ctx,
		dbPool: dbPool,
	}
	return &r
}

func (r *UserRepository) CreateUser(req models.CreateUserReq) error {
	q := `insert into users (name,email,password) values($1, $2, $3)`
	_, err := r.dbPool.Exec(*r.ctx, q, req.Name, req.Email, req.Password)
	return err
}

func (r *UserRepository) GetUserProfile(id int) (*models.User, error) {
	q := `Select * from users where id=$1`
	u := models.User{}
	err := r.dbPool.QueryRow(*r.ctx, q, id).
		Scan(&u.Id, &u.Name, &u.Email, &u.Password, &u.Created_At, &u.Updated_At)
	return &u, err
}

func (r *UserRepository) CreateTask(req models.CreateTaskReq) error {
	q := "Insert into tasks(user_id,title,description,status,due_date) values($1,$2,$3,$4,$5)"
	_, err := r.dbPool.Exec(*r.ctx, q, req.User_Id, req.Title, req.Description, req.Status, req.Due_Date)
	return err
}

func (r *UserRepository) GetUserTasks(userID int) ([]models.Task, error) {
	q := "Select * from tasks where user_id=$1"

	rows, err := r.dbPool.Query(*r.ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var userTasks []models.Task
	for rows.Next() {
		t := models.Task{}
		err := rows.Scan(&t.Id, &t.User_Id, &t.Title, &t.Description, &t.Status, &t.Due_Date, &t.Created_At, &t.Updated_At)
		if err != nil {
			return nil, err
		}
		userTasks = append(userTasks, t)
	}
	return userTasks, nil
}

func (r *UserRepository) GetTaskByID(id int) (models.Task, error) {
	q := `Select * from tasks where id=$1 `
	t := models.Task{}
	err := r.dbPool.QueryRow(*r.ctx, q, id).
		Scan(&t.Id, &t.User_Id, &t.Title, &t.Description, &t.Status, &t.Due_Date, &t.Created_At, &t.Updated_At)
	return t, err
}

func (r *UserRepository) UpdateTask(t models.Task) error {
	q := "update tasks set title=$1,description=$2,status=$3,due_date=$4 where id=$5"
	_, err := r.dbPool.Exec(*r.ctx, q, t)
	return err
}
func (r *UserRepository) TaskChangeStatus(id int) error {
	var t models.Task
	q1 := "Select * from tasks where id=$1"
	err := r.dbPool.QueryRow(*r.ctx, q1, id).
		Scan(&t.Id, &t.User_Id, &t.Title, &t.Description, &t.Status, &t.Due_Date, &t.Created_At, &t.Updated_At)
	if err != nil {
		return err
	}
	t.Status = "Completed"
	q2 := "update tasks set status=$1 where id=$2"
	_, err = r.dbPool.Exec(*r.ctx, q2, t.Status, id)
	return err
}

func (r *UserRepository) DeleteTask(id int) error {
	q := "Delete from tasks where id=$1"
	_, err := r.dbPool.Exec(*r.ctx, q, id)
	return err
}

func (r *UserRepository) GetUserTasksCompleted(userID int) ([]models.Task, error) {
	q := "Select * from tasks where user_id=$1 and status='completed'"
	rows, err := r.dbPool.Query(*r.ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usersTask []models.Task

	for rows.Next() {
		t := models.Task{}
		err := rows.Scan( &t.Id,&t.User_Id, &t.Title, &t.Description, &t.Status,&t.Due_Date,&t.Created_At,&t.Updated_At)
		if err != nil {
			return nil, err
		}
		usersTask = append(usersTask, t)
	}
	return usersTask, nil
}
