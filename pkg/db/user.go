package db

import (
	"encoding/json"
	"fmt"

	"github.com/mishakrpv/blundersen/pkg/user"
)

type RawUser struct {
	ID           int64           `db:"id"`
	Rating       int             `db:"rating"`
	Preferences  json.RawMessage `db:"preferences"`
	Conversation json.RawMessage `db:"conversation"`
}

func CreateUser(user *user.User) error {
	db, err := connect()
	if err != nil {
		return err
	}

	user.Normalize()

	prefsJSON, err := json.Marshal(user.Preferences)
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	conversationJSON, err := json.Marshal(user.Conversation)
	if err != nil {
		return fmt.Errorf("failed to marshal conversation: %w", err)
	}

	query := `
		INSERT INTO users (id, rating, preferences, conversation)
		VALUES (:id, :rating, :preferences, :conversation)
		RETURNING id, rating, preferences, conversation;
	`

	params := map[string]any{
		"id":           user.ID,
		"rating":       user.Rating,
		"preferences":  prefsJSON,
		"conversation": conversationJSON,
	}

	_, err = db.NamedExec(query, params)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

func GetUser(userID int64) (*user.User, error) {
	db, err := connect()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, rating, preferences, conversation
		FROM users
		WHERE id = $1;
	`

	var rawUser RawUser
	err = db.Get(&rawUser, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user := user.User{
		ID:     rawUser.ID,
		Rating: rawUser.Rating,
	}

	err = json.Unmarshal(rawUser.Preferences, &user.Preferences)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal preferences: %w", err)
	}

	err = json.Unmarshal(rawUser.Conversation, &user.Conversation)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal conversation: %w", err)
	}

	user.Normalize()

	return &user, nil
}

func UpdateUser(user *user.User) error {
	db, err := connect()
	if err != nil {
		return err
	}

	user.Normalize()

	prefsJSON, err := json.Marshal(user.Preferences)
	if err != nil {
		return fmt.Errorf("failed to marshal preferences: %w", err)
	}

	conversationJSON, err := json.Marshal(user.Conversation)
	if err != nil {
		return fmt.Errorf("failed to marshal conversation: %w", err)
	}

	query := `
		UPDATE users
		SET rating = :rating,
		    preferences = :preferences,
		    conversation = :conversation
		WHERE id = :id
		RETURNING id, rating, preferences, conversation;
	`

	params := map[string]any{
		"id":           user.ID,
		"rating":       user.Rating,
		"preferences":  prefsJSON,
		"conversation": conversationJSON,
	}

	_, err = db.NamedExec(query, params)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}
