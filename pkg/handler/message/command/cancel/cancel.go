package cancel

import (
	"github.com/mishakrpv/blundersen/pkg/db"
	puser "github.com/mishakrpv/blundersen/pkg/user"
)

func Cancel(user *puser.User) (string, error) {
	if !user.Conversation.Waiting {
		return "👌 We're good.", nil
	}

	user.Conversation.Clear()

	err := db.UpdateUser(user)
	if err != nil {
		return "", err
	}

	return "👌 Done.", nil
}
