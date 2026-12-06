package service

import "time"

type AccountGroup struct {
	AccountID int64
	GroupID   int64
	Priority  int
	// Models narrows the models this account serves in this group; empty inherits the account's own.
	Models    []string
	CreatedAt time.Time

	Account *Account
	Group   *Group
}
