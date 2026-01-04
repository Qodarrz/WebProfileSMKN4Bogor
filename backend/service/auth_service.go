package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	dto "github.com/muhammadridwansurya/api-go/dto"
	"github.com/muhammadridwansurya/api-go/helpers"
	"github.com/muhammadridwansurya/api-go/model"
	repo "github.com/muhammadridwansurya/api-go/repository"
)

type AuthServiceInterface interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (*model.User, error)
	Login(ctx context.Context, req *dto.LoginRequest, ip, userAgent string) (*model.User, string, error)
	Logout(ctx context.Context, userID, ip, userAgent string) error
	GetProfile(ctx context.Context, userID string) (*model.User, error)
	VerifyEmail(ctx context.Context, req *dto.VerifyEmailRequest) error
}

type authService struct {
	repo            repo.AuthRepositoryInterface
	activityLogRepo repo.ActivityLogsRepositoryInterface
}

func InitAuthService(r repo.AuthRepositoryInterface, al repo.ActivityLogsRepositoryInterface) AuthServiceInterface {
	return &authService{
		repo:            r,
		activityLogRepo: al,
	}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*model.User, error) {
	user, err := s.repo.Register(ctx, req)
	if err != nil {
		return nil, err
	}

	if user.Email != nil {
		token, err := helpers.GenerateEmailVerificationToken(user.ID, *user.Email)
		if err != nil {
			fmt.Printf("gagal generate token verifikasi email: %v\n", err)
		} else {
			go helpers.SendEmailVerification(*user.Email, token)
		}
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, ipStr, userAgent string) (*model.User, string, error) {
	user, err := s.repo.Login(ctx, req)
	if err != nil {
		return nil, "", err
	}

	tokenStr, err := helpers.GenerateJWT(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("gagal membuat token: %w", err)
	}

	_ = s.repo.UpdateRememberToken(ctx, user.ID, &tokenStr)

	userRole, err := s.repo.GetUserRoleByUserID(ctx, user.ID)
	if err != nil {
		fmt.Printf("gagal mengambil user role: %v\n", err)
	}

	var ip net.IP
	if ipStr != "" {
		ip = net.ParseIP(ipStr)
	}

	log := &model.ActivityLog{
		UserRoleID:   userRole.ID,
		Activity:     "User Login",
		Description:  helpers.ToPtr(fmt.Sprintf("User %s login", user.Username)),
		IPAddress:    &ip,
		UserAgent:    helpers.ToPtr(userAgent),
		ActivityTime: time.Now(),
	}

	if err := s.activityLogRepo.InsertActivityLog(ctx, log); err != nil {
		fmt.Printf("Gagal mencatat login activity log: %v\n", err)
	}

	return user, tokenStr, nil
}

func (s *authService) Logout(ctx context.Context, userID, ipStr, userAgent string) error {
	// Logout dari repository
	err := s.repo.Logout(ctx, userID)

	// Parse IP
	var ip net.IP
	if ipStr != "" {
		ip = net.ParseIP(ipStr)
	}

	// Ambil user berdasarkan userID
	user, getUserErr := s.repo.GetUserByID(ctx, userID)
	if getUserErr != nil {
		fmt.Printf("gagal mengambil user: %v\n", getUserErr)
		return err // tetap kembalikan error logout meskipun gagal ambil user
	}
	userRole, roleErr := s.repo.GetUserRoleByUserID(ctx, userID)
	if roleErr != nil {
		fmt.Printf("gagal mengambil user role: %v\n", roleErr)
	}

	// Buat log jika userRole tersedia
	if userRole != nil {
		log := &model.ActivityLog{
			UserRoleID:   userRole.ID,
			Activity:     "LOGOUT",
			Description:  helpers.ToPtr(fmt.Sprintf("User %s logout", user.Username)),
			IPAddress:    &ip,
			UserAgent:    helpers.ToPtr(userAgent),
			ActivityTime: time.Now(),
		}
		if logErr := s.activityLogRepo.InsertActivityLog(ctx, log); logErr != nil {
			fmt.Printf("gagal menyimpan activity log: %v\n", logErr)
		}
	}

	return err
}

func (s *authService) GetProfile(ctx context.Context, userID string) (*model.User, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID tidak valid")
	}
	return s.repo.GetUserByID(ctx, userID)
}

func (s *authService) VerifyEmail(ctx context.Context, req *dto.VerifyEmailRequest) error {
	claims := jwt.MapClaims{}

	token, err := jwt.ParseWithClaims(req.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_EMAIL_SECRET")), nil
	})
	if err != nil || !token.Valid {
		return fmt.Errorf("token verifikasi tidak valid")
	}

	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return fmt.Errorf("email dalam token tidak valid")
	}

	return s.repo.VerifyEmail(ctx, &dto.VerifyEmailRequest{Token: email})
}
