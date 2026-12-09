package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
	"reflib/internal/models/serve"
)

// The model server's call surface (board 84): who runs it, the owner's
// address and key, each model in a role on it with the app's server's
// live state, Stop and Start, and "Start again".

// ServerService is api.EndpointAPI.
type ServerService struct {
	core *Core
	// limit is how long a check of the owner's server waits: checkLimit,
	// longer in a test that must not depend on how busy the machine is.
	limit time.Duration
}

var _ api.EndpointAPI = (*ServerService)(nil)

func NewServerService(core *Core) *ServerService {
	return &ServerService{core: core, limit: checkLimit}
}

// checkLimit is how long a check of the owner's server waits.
const checkLimit = 5 * time.Second

func errNotLoopback(addr string) error {
	return fail(api.APIInvalid, api.ReasonNotLoopback, "The model server must be on this computer: "+addr,
		map[string]string{"address": addr})
}

func errServerAddress(addr string) error {
	return fail(api.APIInvalid, api.ReasonServerAddress, addr+" is not a model server's address",
		map[string]string{"address": addr})
}

// errNoServers is the refusal while the model servers are not set up: not
// built, with the reason the UI words.
func errNoServers() error { return errNotBuilt() }

// Server is the server's block now.
func (s *ServerService) Server() (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	return s.core.serverNow(), nil
}

// SetServer makes the owner's server at address the one the models run
// on, or the app's own again for "".
func (s *ServerService) SetServer(address string) (api.ServerStatus, error) {
	srv := s.core.Servers
	if srv == nil {
		return api.ServerStatus{}, errNoServers()
	}
	address = strings.TrimSpace(address)
	if address != "" {
		_, err := serve.NewOwnServer(address, "")
		switch {
		case errors.Is(err, serve.ErrRemoteServer):
			return api.ServerStatus{}, errNotLoopback(address)
		case err != nil:
			return api.ServerStatus{}, errServerAddress(address)
		}
	}
	if err := srv.SetAddress(context.Background(), address); err != nil {
		return api.ServerStatus{}, storeError(err, errNotBuilt())
	}
	return s.core.serverNow(), nil
}

// CheckServer asks the owner's server its list of models; the app's are
// only read. The question ends when the call is cancelled.
func (s *ServerService) CheckServer(ctx context.Context) (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	st := s.core.serverNow()
	if own, ok := s.core.Servers.Own(); ok {
		st.Listed, st.Reason = listModels(ctx, own.BaseURL(), own.APIKey(), s.limit)
	}
	return st, nil
}

// SetServerKey keeps the owner's server's API key, "" for none.
func (s *ServerService) SetServerKey(key string) (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	if err := s.core.Servers.SetKey(context.Background(), strings.TrimSpace(key)); err != nil {
		return api.ServerStatus{}, storeError(err, errNotBuilt())
	}
	return s.core.serverNow(), nil
}

// StopServer stops the app's servers now; each starts again with the
// next batch.
func (s *ServerService) StopServer() (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	if err := s.core.Servers.StopNow(context.Background()); err != nil {
		serversLog.Error("the model servers, stopped", "err", err)
	}
	return s.core.serverNow(), nil
}

// StartServer starts the app's servers of the models in roles, in the
// background.
func (s *ServerService) StartServer() (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	s.core.Servers.StartNow()
	return s.core.serverNow(), nil
}

// StartServerAgain lets a server that ended twice start again, and the
// descriptions go on.
func (s *ServerService) StartServerAgain() error {
	if s.core.Servers == nil {
		return errNoServers()
	}
	s.core.Servers.Reset(context.Background()) // a stop forgets the two ends
	if s.core.Describe != nil {
		s.core.Describe.ServerAgain()
	}
	return nil
}

// serverNow is the block with the revision of the last server.changed.
func (k *Core) serverNow() api.ServerStatus {
	st := k.serverStatus()
	st.Rev = k.serverRevs.Last()
	return st
}

// serverStatus is the block: the kind, the address, the program, and
// each model in a role on a server, its state as the app knows it.
func (k *Core) serverStatus() api.ServerStatus {
	st := api.ServerStatus{
		Kind: api.ServerApp, KeySet: k.Servers.KeySet(), Program: programVersion(k.Servers),
		Listed: []string{}, Models: []api.ServedModel{},
	}
	if addr := k.Servers.Address(); addr != "" {
		st.Kind, st.Address = api.ServerOwn, addr
	}
	if k.Models == nil {
		return st
	}
	for _, role := range k.Models.Registry().Roles() {
		if role.Server == nil {
			continue
		}
		st.Models = append(st.Models, k.servedModel(role))
	}
	return st
}

// programVersion is the version of llama-server ready: the name of its
// download's folder, llama-server\<version>; "" for none.
func programVersion(s *ModelServers) string {
	exe, _ := s.program()
	if !models.ProgramThere(exe) {
		return ""
	}
	return filepath.Base(filepath.Dir(exe))
}

// servedModel is one role's model on its server.
func (k *Core) servedModel(role models.Role) api.ServedModel {
	m := api.ServedModel{Model: role.Info().ID, Role: string(role.Name), State: api.ServerStopped, MemoryMB: -1}
	a, ok := role.Server.(*appServer)
	if !ok {
		if base := role.Server.BaseURL(); base != "" {
			m.State, m.Address = api.ServerRunning, hostOf(base)
		}
		return m
	}
	f := a.facts()
	m.NeedMB, m.Restarts, m.Stopped, m.StoppedMs = a.vramMB, f.Ended, f.stopped, unixMs(f.stoppedAt)
	switch {
	case f.Failed != nil:
		m.State, m.Reason = api.ServerFailed, serverReason(f.Failed)
	case f.PID != 0:
		m.State, m.Address, m.PID, m.SinceMs = api.ServerStarting, hostOf(f.Base), f.PID, unixMs(f.Since)
		if f.Ready {
			m.State = api.ServerRunning
		}
		if k.Governor != nil {
			m.MemoryMB = k.Governor.MemoryOf(f.PID)
		}
	}
	return m
}

// unixMs is t in Unix milliseconds, 0 for the zero time.
func unixMs(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// sendServer sends the block now as server.changed.
func (k *Core) sendServer() {
	if k.Servers == nil {
		return
	}
	k.serverRevs.Send(k.Emit, api.EvServerChanged, func(rev api.Rev) (any, bool) {
		st := k.serverStatus()
		st.Rev = rev
		return st, true
	})
}

// hostOf is the host and port of an address.
func hostOf(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	return u.Host
}

// listModels asks an OpenAI-style server's /models, waiting at most limit:
// the IDs it lists, or why it could not tell.
func listModels(ctx context.Context, base, key string, limit time.Duration) ([]string, string) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return []string{}, api.ReasonNoAnswer
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := serve.ServerClient(limit).Do(req)
	if err != nil {
		return []string{}, api.ReasonNoAnswer
	}
	defer resp.Body.Close()
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&list) != nil {
		return []string{}, api.ReasonNoAnswer
	}
	out := []string{}
	for _, m := range list.Data {
		out = append(out, m.ID)
	}
	if len(out) == 0 {
		return out, api.ReasonNoModel
	}
	return out, ""
}
