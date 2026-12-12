package app

import (
	"context"

	"reflib/internal/api"
)

// The calls of api.TrayAPI: the tray's text, and the answers to the
// questions of closing and quitting (ADR 0040).

var _ api.TrayAPI = (*AppService)(nil)

// SetTray takes the text of the tray icon and its menu from the UI.
func (s *AppService) SetTray(text api.TrayText) error {
	return s.core.SetTray(context.Background(), text)
}

// AnswerClose takes the answer to the first close.
func (s *AppService) AnswerClose(keep, dontAsk bool) error {
	return s.core.AnswerClose(context.Background(), keep, dontAsk)
}

// SetUnsaved takes whether the UI holds a text not saved.
func (s *AppService) SetUnsaved(unsaved bool) error {
	s.core.SetUnsaved(unsaved)
	return nil
}

// LeaveNow goes on with what asked about a text not saved.
func (s *AppService) LeaveNow() error {
	s.core.LeaveNow()
	return nil
}

// Quit ends the app, asking first for a text not saved and while a copy or move runs.
func (s *AppService) Quit() error {
	s.core.RequestQuit()
	return nil
}

// QuitNow ends the app without asking.
func (s *AppService) QuitNow() error {
	s.core.Lifetime.EndApp()
	return nil
}

// QueueSeen says the queue was opened.
func (s *AppService) QueueSeen() error {
	if s.core.Tray != nil {
		s.core.Tray.Seen()
	}
	return nil
}
