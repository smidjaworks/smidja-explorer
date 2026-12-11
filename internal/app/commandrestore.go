package app

import (
	"errors"

	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/shape"
	"reflib/internal/sqlitedb/dbcopy"
)

// restore is smidja restore with the app running (board 122): the copies of
// library.db, and the restore at the next start it names or cancels,
// written as Settings writes it, so the window shows it at once.
func (cl *CommandLine) restore(req instance.Request) (shape.Copies, error) {
	u := cl.a.k.Copies
	if u == nil {
		return shape.Copies{}, errNotBuilt()
	}
	switch {
	case req.Cancel:
		if err := u.CancelRestore(); err != nil {
			return shape.Copies{}, err
		}
	case req.Query != "":
		k, err := dbcopy.Find(u.Path(), req.Query)
		if errors.Is(err, dbcopy.ErrNoCopy) || errors.Is(err, dbcopy.ErrSeveral) {
			return shape.Copies{}, &mcp.Error{Code: mcp.CodeNotFound, Message: err.Error(), Name: req.Query}
		}
		if err != nil {
			return shape.Copies{}, err
		}
		if _, err := u.RestoreAtNextStart(k.Path); err != nil {
			return shape.Copies{}, err
		}
	}
	return dbcopy.Shaped(u.Path())
}
