package services

import (
	"errors"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/kauanpecanha/odsquiz-auth/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-auth/internal/models"
	"github.com/kauanpecanha/odsquiz-auth/internal/repositories"
	"github.com/kauanpecanha/odsquiz-auth/internal/utils"
	"gorm.io/gorm"
)

var nonDigits = regexp.MustCompile(`\D`)

// maxTermsVersionLength matches the users.terms_version column.
const maxTermsVersionLength = 32

type Service struct {
	Repo repositories.Repository
}

func (s *Service) CreateOne(req *models.SignupRequest) (*models.User, error) {
	termsVersion := strings.TrimSpace(req.TermsVersion)
	if termsVersion == "" {
		return nil, apperrors.BadRequest(apperrors.CodeTermsNotAccepted, nil)
	}
	if len(termsVersion) > maxTermsVersionLength {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, nil)
	}

	name, ok := normalizeName(req.Name)
	if !ok {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidName, nil)
	}

	email, ok := normalizeEmail(req.Email)
	if !ok {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidEmail, nil)
	}

	if !validPassword(req.Password) {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidPassword, nil)
	}

	cep, city, state, err := normalizeLocation(req.CEP, req.City, req.State, false)
	if err != nil {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	acceptedAt := time.Now()
	one := &models.User{
		Name:            name,
		Email:           email,
		Password:        hashedPassword,
		CEP:             cep,
		City:            city,
		State:           state,
		Role:            models.RoleUser,
		TermsVersion:    &termsVersion,
		TermsAcceptedAt: &acceptedAt,
	}

	createdOne, err := s.Repo.CreateOne(one)
	if err != nil {
		return nil, mapUserWriteError(err)
	}

	return createdOne, nil
}

func (s *Service) Login(one *models.LoginRequest) (string, error) {
	dbUser, err := s.Repo.ReadOneByEmail(strings.ToLower(strings.TrimSpace(one.Email)))
	if err != nil {
		return "", apperrors.Unauthorized(
			apperrors.CodeInvalidCredentials,
			err,
		)
	}

	if !utils.CheckPasswordHash(one.Password, dbUser.Password) {
		return "", apperrors.Unauthorized(
			apperrors.CodeInvalidCredentials,
			nil,
		)
	}

	if dbUser.SuspendedAt != nil {
		return "", apperrors.Forbidden(apperrors.CodeAccountSuspended, nil)
	}

	// A hash made with another cost is replaced while the password is at hand; a failure keeps the old one.
	if utils.NeedsRehash(dbUser.Password) {
		if err := s.rehash(dbUser.ID, one.Password); err != nil {
			log.Printf("rehash password: %v", err)
		}
	}

	token, err := utils.CreateToken(dbUser.ID, dbUser.Email)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) rehash(id, password string) error {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	return s.Repo.UpdatePassword(id, hash)
}

// GetActiveOneByID returns the user, rejecting suspended accounts.
func (s *Service) GetActiveOneByID(id string) (*models.User, error) {
	one, err := s.Repo.ReadOneByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.NotFound(apperrors.CodeUserNotFound, err)
	}
	if err != nil {
		return nil, err
	}

	if one.SuspendedAt != nil {
		return nil, apperrors.Forbidden(apperrors.CodeAccountSuspended, nil)
	}

	return one, nil
}

func (s *Service) UpdateProfile(id string, req *models.UpdateProfileRequest) (*models.User, error) {
	if _, err := s.GetActiveOneByID(id); err != nil {
		return nil, err
	}

	name, ok := normalizeName(req.Name)
	if !ok {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidName, nil)
	}

	cep, city, state, err := normalizeLocation(req.CEP, req.City, req.State, true)
	if err != nil {
		return nil, err
	}

	one := &models.User{ID: id, Name: name, CEP: cep, City: city, State: state}

	updatedOne, err := s.Repo.UpdateProfile(one)
	if err != nil {
		return nil, mapUserWriteError(err)
	}

	return updatedOne, nil
}

func mapUserWriteError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperrors.Conflict(
			apperrors.CodeEmailAlreadyExists,
			err,
		)
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperrors.NotFound(apperrors.CodeUserNotFound, err)
	default:
		return err
	}
}
