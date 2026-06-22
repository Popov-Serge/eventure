package user

import (
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	uuid         string
	phone        string
	passwordHash string
	role         Role
	createdAt    time.Time
}

func NewUser(uuid, phone, password string) (*User, error) {
	if phone == "" {
		return nil, ErrInvalidPhone
	}

	if !validatePassword(password) {
		return nil, ErrInvalidPass
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	return &User{
		uuid:         uuid,
		phone:        phone,
		passwordHash: passwordHash,
		role:         RoleUser,
		createdAt:    time.Now(),
	}, nil

}

// Reconstruct восстанавливает сущность из уже сохранённых данных (например, из БД),
// без повторного хеширования пароля и без валидации.
func Reconstruct(uuid, phone, passwordHash string, role Role, createdAt time.Time) *User {
	return &User{
		uuid:         uuid,
		phone:        phone,
		passwordHash: passwordHash,
		role:         role,
		createdAt:    createdAt,
	}
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func validatePassword(password string) bool {
	var hasUpper bool
	var hasLower bool
	var hasDigit bool
	var hasSpecial bool

	if len([]rune(password)) < 8 {
		return false
	}

	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true

		case unicode.IsLower(r):
			hasLower = true

		case unicode.IsDigit(r):
			hasDigit = true

		case isSpecial(r):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.passwordHash), []byte(password))
	return err == nil
}

func (u *User) ChangePhone(newPhone string) error {
	if newPhone == "" {
		return ErrInvalidPhone
	}

	u.phone = newPhone

	return nil
}

func (u *User) UUID() string {
	return u.uuid
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) Phone() string {
	return u.phone
}

func (u *User) PasswordHash() string {
	return u.passwordHash
}

func (u *User) Role() Role {
	return u.role
}

func (u *User) HasRole(role Role) bool {
	return u.role == role
}

func isSpecial(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}
