// Package server implements the TCP server and the single command-processor goroutine.
//
// Concurrency model:
//
//   Each client connection gets its own goroutine (connHandler).
//   That goroutine reads RESP commands and sends them to a shared command channel.
//   A single commandProcessor goroutine reads from that channel, executes commands
//   against the Store, and sends responses back via per-request reply channels.
//
//   This means the Store is NEVER accessed concurrently -- no locks required.
//
//   Client goroutine:  read RESP  →  cmdRequest{args, replyCh}  →  command channel
//   Processor goroutine:  read channel  →  Dispatch(args, store)  →  replyCh <- result
//   Client goroutine:  read replyCh  →  write RESP response to client
package server

import (
	"context"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/akshatpandey/goredis/internal/command"
	"github.com/akshatpandey/goredis/internal/resp"
	"github.com/akshatpandey/goredis/internal/store"
)

// cmdRequest is a command queued for execution by the processor goroutine.
type cmdRequest struct {
	args    []resp.Value
	replyCh chan<- resp.Value
}

// Server is the TCP server.
type Server struct {
	addr     string
	store    *store.Store
	registry *command.Registry
	cmdCh    chan cmdRequest
	rdbPath  string
}

func New(addr, rdbPath string) *Server {
	s := store.New()
	s.RDBPath = rdbPath
	return &Server{
		addr:     addr,
		store:    s,
		registry: command.New(),
		cmdCh:    make(chan cmdRequest, 1024), // buffered so fast clients don't block on slow ones
		rdbPath:  rdbPath,
	}
}

// Run starts the server and blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	// Restore state from RDB before accepting any connections
	if s.rdbPath != "" {
		n, err := s.store.Load(s.rdbPath)
		if err != nil {
			slog.Warn("RDB load failed", "path", s.rdbPath, "err", err)
		} else if n > 0 {
			slog.Info("RDB loaded", "path", s.rdbPath, "keys", n)
		} else {
			slog.Info("RDB file not found or empty, starting fresh", "path", s.rdbPath)
		}
	}

	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	slog.Info("goredis listening", "addr", s.addr)

	// Start the single command processor goroutine
	go s.commandProcessor(ctx)

	// Start the active expiry goroutine
	go s.expiryLoop(ctx)

	// Start the periodic auto-save goroutine
	go s.autoSaveLoop(ctx)

	// Accept loop -- shut down when ctx is cancelled
	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil // clean shutdown
			default:
				slog.Error("accept error", "err", err)
				continue
			}
		}
		go s.connHandler(ctx, conn)
	}
}

// commandProcessor is the ONLY goroutine that accesses the store.
// It runs forever, draining cmdCh and dispatching each command.
// On shutdown it flushes remaining queued commands and saves the RDB.
func (s *Server) commandProcessor(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// Drain any commands already in the channel before saving
			for {
				select {
				case req := <-s.cmdCh:
					result := s.registry.Dispatch(req.args, s.store)
					req.replyCh <- result
				default:
					goto save
				}
			}
		save:
			if s.rdbPath != "" {
				if err := s.store.Save(s.rdbPath); err != nil {
					slog.Error("RDB save on shutdown failed", "err", err)
				}
			}
			return
		case req := <-s.cmdCh:
			result := s.registry.Dispatch(req.args, s.store)
			req.replyCh <- result
		}
	}
}

// expiryLoop periodically triggers active key expiry.
// It sends a special internal expiry tick through the command channel
// so that expiry always happens on the command processor goroutine.
func (s *Server) expiryLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			replyCh := make(chan resp.Value, 1)
			// Use a sentinel command to trigger expiry inside the processor goroutine
			s.cmdCh <- cmdRequest{
				args:    []resp.Value{{Type: '$', Str: "_EXPIRE_TICK"}},
				replyCh: replyCh,
			}
			<-replyCh // drain the reply so the channel doesn't block
		}
	}
}

// autoSaveLoop triggers a periodic RDB save every 60 seconds via the command channel
// so the save always executes on the command-processor goroutine (safe, no locking needed).
func (s *Server) autoSaveLoop(ctx context.Context) {
	if s.rdbPath == "" {
		return
	}
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			replyCh := make(chan resp.Value, 1)
			s.cmdCh <- cmdRequest{
				args:    []resp.Value{{Type: '$', Str: "_RDB_SAVE"}},
				replyCh: replyCh,
			}
			<-replyCh
		}
	}
}

// connHandler runs in its own goroutine, one per client connection.
// It reads RESP commands and forwards them to the command processor.
func (s *Server) connHandler(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	remoteAddr := conn.RemoteAddr().String()
	slog.Debug("client connected", "addr", remoteAddr)
	defer slog.Debug("client disconnected", "addr", remoteAddr)

	reader := resp.NewReader(conn)
	writer := resp.NewWriter(conn)

	for {
		// Check for server shutdown
		select {
		case <-ctx.Done():
			return
		default:
		}

		val, err := reader.Read()
		if err != nil {
			if err != io.EOF {
				slog.Debug("read error", "addr", remoteAddr, "err", err)
			}
			return
		}

		// RESP commands arrive as arrays of bulk strings
		var args []resp.Value
		if val.Type == '*' {
			args = val.Array
		} else {
			// Shouldn't happen (inline commands become arrays in the reader), but be safe
			args = []resp.Value{val}
		}

		if len(args) == 0 {
			continue
		}

		replyCh := make(chan resp.Value, 1)
		s.cmdCh <- cmdRequest{args: args, replyCh: replyCh}

		result := <-replyCh

		if err := writer.Write(result); err != nil {
			slog.Debug("write error", "addr", remoteAddr, "err", err)
			return
		}
	}
}
