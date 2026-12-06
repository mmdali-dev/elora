package services

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/normalize"
)

func (s *Services) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthData, error) {
	canonical, err := normalize.Phone(req.Phone, s.Cfg.DefaultPhoneRegion)
	if err != nil {
		return nil, httpx.Field("phone", "Invalid phone number.")
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.Cfg.BcryptCost)
	if err != nil {
		return nil, httpx.Internal()
	}

	var user models.User
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user = models.User{Phone: canonical, PasswordHash: string(hash)}
		if err := tx.Create(&user).Error; err != nil {
			if isUniqueViolation(err) {
				return httpx.Conflict("An account with this phone number already exists.")
			}
			return err
		}
		profile := models.BusinessProfile{UserID: user.ID}
		if err := tx.Create(&profile).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	access, expiresAt, err := s.Tokens.Issue(user.ID)
	if err != nil {
		return nil, httpx.Internal()
	}
	account, err := s.accountFor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &dto.AuthData{
		AccessToken: access,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.Cfg.AccessTokenTTL.Seconds()),
		ExpiresAt:   expiresAt,
		Account:     *account,
	}, nil
}

func (s *Services) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthData, error) {
	generic := httpx.Unauthorized("Invalid phone or password.")
	if len([]byte(req.Password)) > maxPasswordBytes {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password[:maxPasswordBytes]))
		return nil, generic
	}
	canonical, err := normalize.Phone(req.Phone, s.Cfg.DefaultPhoneRegion)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password))
		return nil, generic
	}

	var user models.User
	err = s.DB.WithContext(ctx).Where("phone = ?", canonical).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password))
		return nil, generic
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, generic
	}

	access, expiresAt, err := s.Tokens.Issue(user.ID)
	if err != nil {
		return nil, httpx.Internal()
	}
	account, err := s.accountFor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &dto.AuthData{
		AccessToken: access,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.Cfg.AccessTokenTTL.Seconds()),
		ExpiresAt:   expiresAt,
		Account:     *account,
	}, nil
}

func (s *Services) Me(ctx context.Context, userID uint) (*dto.Account, error) {
	return s.accountFor(ctx, userID)
}
