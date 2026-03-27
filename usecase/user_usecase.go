package usecase

import "goInit/domain"

type UserUsecase struct {
	repos domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &UserUsecase{
		repos: repo,
	}
}

func (uu *UserUsecase) GetById(id int64) (*domain.User, error) {
	user, err := uu.repos.GetById(id)
	if err != nil {
		return user, err
	}

	return user, nil
}
