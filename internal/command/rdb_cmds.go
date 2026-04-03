package command

import (
	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

// cmdSave performs a synchronous save to the configured RDB path.
// Returns an error if no RDB path is configured.
func cmdSave(args []resp.Value, s *store.Store) resp.Value {
	if s.RDBPath == "" {
		return resp.Error("ERR RDB persistence is not configured (set GOREDIS_RDB_PATH)")
	}
	if err := s.Save(s.RDBPath); err != nil {
		return resp.Error("ERR " + err.Error())
	}
	return resp.OK
}

// cmdBGSave behaves identically to SAVE in this implementation.
// (Real Redis forks a child process; we save inline since we're single-threaded.)
func cmdBGSave(args []resp.Value, s *store.Store) resp.Value {
	if s.RDBPath == "" {
		return resp.Error("ERR RDB persistence is not configured (set GOREDIS_RDB_PATH)")
	}
	if err := s.Save(s.RDBPath); err != nil {
		return resp.Error("ERR " + err.Error())
	}
	return resp.SimpleString("Background saving started")
}
