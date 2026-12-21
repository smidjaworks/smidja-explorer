// Package modelmanager is the model manager (ADR 0047 §4, §11, §16, 0071
// §3), the one feature without the base: Manager over its narrow Store,
// handed Emit, Sent, CanLoad, Runtime, StateChanged, ServerFor, Imager,
// StopServers, StopVideos and VideosChanged by the shell, which makes it (useModelManager).
//
// Its rows and queue (manager.go, queue.go); download and install through
// internal/models/fetch (install.go); the GPU pack and llama-server's
// download (pack.go); the video pack, ffmpeg (videopack.go); the catalogue's updates from models.CatalogueURL
// (updates.go); the known-answer checks on the worker and, through
// internal/models/serve, on a model server (check.go, check_faces.go,
// check_served.go); the models folder and its move (folder.go, move.go); a
// model's files and their removal (files.go); files got by hand (byhand.go);
// the models the owner's own server runs, which need no files (ownserver.go);
// the screen's state and answers (status.go, screen.go); the registry's
// reader (registry_entry.go); its errors (errors.go); and Service, the
// Models screen's calls (service.go).
package modelmanager

import "reflib/internal/applog"

var logger = applog.For("modelmanager")
