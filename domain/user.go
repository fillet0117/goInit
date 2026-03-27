package domain

type User struct {
	Id       int64  `json:"id"`
	Username string `json:"username"`
}

type UserRepository interface {
	GetById(id int64) (*User, error)
}

type UserUsecase interface {
	GetById(id int64) (*User, error)
}
