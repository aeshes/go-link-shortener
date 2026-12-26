package user

import "go/adv-demo/pkg/db"

type UserRepository struct {
	database *db.Db
}

func NewUserRepository(database *db.Db) *UserRepository {
	return &UserRepository{
		database: database,
	}
}

func (repository *UserRepository) Create(user *User) (*User, error) {
	result := repository.database.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

func (repository *UserRepository) FindByEmail(email string) (*User, error) {
	var user User
	result := repository.database.DB.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}
