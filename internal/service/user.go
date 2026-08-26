package service

import (
	"context"
	"cvs/internal/models"
	"strconv"
	"time"

	cmap "github.com/orcaman/concurrent-map/v2"
)

// UserRepository defines the contract for interacting with users in the data store
type UserRepository interface {
	InsertUser(ctx context.Context, u models.User) (int, error)
	UpdatePassword(ctx context.Context, u models.User) error
	UpdateRefreshToken(ctx context.Context, u models.User) error
	ByUserID(ctx context.Context, userID int) (models.User, error)
	ByEmail(ctx context.Context, email string) (models.User, error)
	AllIDs(ctx context.Context) ([]int, error)
	DeleteUser(ctx context.Context, clientID int) error
}

// User implements the business logic for working with users
type User struct {
	repo           UserRepository
	userIDs        cmap.ConcurrentMap[string, string]
	contextTimeout time.Duration
}

// NewUser creates a new user service instance
func NewUser(repo UserRepository, timeout time.Duration) *User {
	return &User{
		repo:           repo,
		userIDs:        cmap.New[string](),
		contextTimeout: timeout,
	}
}

// LoadUserIDs loads all user IDs from the database into the in-memory cache
func (u *User) LoadUserIDs(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	ids, err := u.repo.AllIDs(ctx)
	if err != nil {
		return err
	}

	for _, id := range ids {
		idStr := strconv.Itoa(id)
		u.userIDs.Set(idStr, idStr)
	}
	return nil
}

// InsertUser creates a new user, returns their identifier, and updates the in-memory cache
func (u *User) InsertUser(c context.Context, usr models.User) (int, error) {
	if err := CheckUserData(usr); err != nil {
		return 0, err
	}

	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	id, err := u.repo.InsertUser(ctx, usr)
	if err != nil {
		return 0, MapUserRepositoryError(err)
	}

	u.SetUserIdIntoMemory(id)
	return id, nil
}

// UpdatePassword updates the user password
func (u *User) UpdatePassword(c context.Context, usr models.User) error {
	if usr.ID < 1 {
		return ErrIdBelowOne
	}
	if len(usr.Password) == 0 {
		return ErrPasswordIsEmpty
	}

	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	if err := u.repo.UpdatePassword(ctx, usr); err != nil {
		return MapUserRepositoryError(err)
	}

	return nil
}

// UpdateRefreshToken updates the user refresh token
func (u *User) UpdateRefreshToken(c context.Context, usr models.User) error {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	if err := u.repo.UpdateRefreshToken(ctx, usr); err != nil {
		return MapUserRepositoryError(err)
	}

	return nil
}

// DeleteUser deletes a user and updates the in-memory cache
func (u *User) DeleteUser(c context.Context, userID int) error {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	if err := u.repo.DeleteUser(ctx, userID); err != nil {
		return MapUserRepositoryError(err)
	}

	u.DeleteUserIdFromMemory(userID)
	return nil
}

// ByUserID returns a user by their identifier
func (u *User) ByUserID(c context.Context, userID int) (models.User, error) {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	user, err := u.repo.ByUserID(ctx, userID)
	if err != nil {
		return models.User{}, MapUserRepositoryError(err)
	}

	return user, nil
}

// ByEmail returns a user by their email address
func (u *User) ByEmail(c context.Context, email string) (models.User, error) {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()

	user, err := u.repo.ByEmail(ctx, email)
	if err != nil {
		return models.User{}, MapUserRepositoryError(err)
	}

	return user, nil
}

// UserIDs returns all cached user IDs as a slice
func (u *User) UserIDs(ctx context.Context) ([]int, error) {
	ids := make([]int, 0, u.userIDs.Count())
	for item := range u.userIDs.IterBuffered() {
		id, err := strconv.Atoi(item.Key)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// SetUserIdIntoMemory adds a user ID to the in-memory cache
func (u *User) SetUserIdIntoMemory(userID int) {
	u.userIDs.Set(strconv.Itoa(userID), strconv.Itoa(userID))
}

// DeleteUserIdFromMemory removes a user ID from the in-memory cache
func (u *User) DeleteUserIdFromMemory(userID int) {
	u.userIDs.Remove(strconv.Itoa(userID))
}
