package usecase

import (
    "context"
    "time"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
    "github.com/samObot19/salary-advance-loan-service/internal/repository"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/security"
    "github.com/golang-jwt/jwt/v5"
)

type AuthUsecase struct {
    userRepo repository.UserRepositoryInterface
}

func NewAuthUsecase(userRepo repository.UserRepositoryInterface) *AuthUsecase {
    return &AuthUsecase{userRepo: userRepo}
}

func (u *AuthUsecase) SignUp(ctx context.Context, username, password, role string) error {
    hash, err := security.HashPassword(password)
    if err != nil {
        return err
    }
    user := &domain.User{
        Username: username,
        Password: hash,
        Role:     role,
    }
    return u.userRepo.Create(ctx, user)
}

func (u *AuthUsecase) Login(ctx context.Context, username, password string) (string, error) {
    user, err := u.userRepo.GetByUsername(ctx, username)
    if err != nil {
        return "", err
    }
    if !security.CheckPasswordHash(password, user.Password) {
        return "", domain.ErrInvalidCredentials
    }
    claims := security.Claims{
        Username: user.Username,
        Role:     user.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenStr, err := token.SignedString(security.JwtSecret())
    if err != nil {
        return "", err
    }
    return tokenStr, nil
}
