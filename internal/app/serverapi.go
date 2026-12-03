package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/models"
)

// The model server's call surface (board 84): who runs it, the owner's
// address, each model in a role on it, and "Start again".

// ServerService is api.EndpointAPI.
type ServerService struct{ core *Core }

var _ api.EndpointAPI = (*ServerService)(nil)

func NewServerService(core *Core) *ServerService { return &ServerService{core: core} }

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

func errNoServers() error {
	return fail(api.APIUnavailable, "", "The model servers are not set up", nil)
}

// Server is the server's block now.
func (s *ServerService) Server() (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	return s.core.serverStatus(), nil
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
		_, err := models.NewOwnServer(address)
		switch {
		case errors.Is(err, models.ErrRemoteServer):
			return api.ServerStatus{}, errNotLoopback(address)
		case err != nil:
			return api.ServerStatus{}, errServerAddress(address)
		}
	}
	if err := srv.SetAddress(context.Background(), address); err != nil {
		return api.ServerStatus{}, storeError(err, errNotBuilt())
	}
	return s.core.serverStatus(), nil
}

// CheckServer asks the owner's server its list of models; the app's are
// only read. The question ends when the call is cancelled.
func (s *ServerService) CheckServer(ctx context.Context) (api.ServerStatus, error) {
	if s.core.Servers == nil {
		return api.ServerStatus{}, errNoServers()
	}
	st := s.core.serverStatus()
	if own, ok := s.core.Servers.Own(); ok {
		st.Listed, st.Reason = listModels(ctx, own.BaseURL())
	}
	return st, nil
}

// StartServerAgain lets a server that ended twice start again, and the
// descriptions go on.
func (s *ServerService) StartServerAgain() error {
	if s.core.Servers == nil {
		return errNoServers()
	}
	s.core.Servers.StopAll(context.Background()) // a stop forgets the two ends
	if s.core.Describe != nil {
		s.core.Describe.ServerAgain()
	}
	return nil
}

// serverStatus is the block: the kind, the address, and each model in a
// role on a server, its state as the app knows it.
func (k *Core) serverStatus() api.ServerStatus {
	st := api.ServerStatus{Kind: api.ServerApp, Listed: []string{}, Models: []api.ServedModel{}}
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
		st.Models = append(st.Models, servedModel(role))
	}
	return st
}

// servedModel is one role's model on its server.
func servedModel(role models.Role) api.ServedModel {
	m := api.ServedModel{Model: role.Info().ID, Role: string(role.Name), State: api.ServerStopped}
	if base := role.Server.BaseURL(); base != "" {
		m.State, m.Address = api.ServerRunning, hostOf(base)
	}
	a, ok := role.Server.(*appServer)
	if !ok {
		return m
	}
	m.Restarts = a.srv.Ended()
	if err := a.srv.Failed(); err != nil {
		m.State, m.Reason = api.ServerFailed, serverReason(err)
	}
	return m
}

// hostOf is the host and port of an address.
func hostOf(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	return u.Host
}

// listModels asks an OpenAI-style server's /models: the IDs it lists, or
// why it could not tell.
func listModels(ctx context.Context, base string) ([]string, string) {
	ctx, cancel := context.WithTimeout(ctx, checkLimit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return []string{}, api.ReasonNoAnswer
	}
	resp, err := http.DefaultClient.Do(req)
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
