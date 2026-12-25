package modelmanager

import (
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
)

// The manager's errors for the UI, each built in one place: a code, a
// reason with its values, and an English message for the log (ADR 0030).

var fail = apierr.New

func errUnknown(id string) error {
	return fail(api.APINotFound, api.ReasonModelUnknown, "The catalogue has no model "+id, map[string]string{"id": id})
}

func errUnsupported(id string) error {
	return fail(api.APIInvalid, api.ReasonModelUnsupported, id+" needs a newer version of the app", map[string]string{"id": id})
}

func errNotAccepted(id string) error {
	return fail(api.APIInvalid, api.ReasonLicenceNotAccepted, "The licence of "+id+" was not accepted", map[string]string{"id": id})
}

func errFeaturesOff(f api.Features) error {
	return fail(api.APIUnavailable, api.ReasonModelFeaturesOff, "The model features cannot run on this computer: "+f.Reason,
		map[string]string{"reason": f.Reason, "driver": f.Driver, "missing": strings.Join(f.VCMissing, ", ")})
}

func errFolder(state, path string) error {
	return fail(api.APIFileSystem, api.ReasonModelsFolder, "The models folder cannot be used ("+state+"): "+path,
		map[string]string{"state": state, api.ValuePath: path})
}

func errDiskFull(path string, need, free int64) error {
	return fail(api.APIFileSystem, api.ReasonModelsDiskFull,
		"The models folder needs "+strconv.FormatInt(need, 10)+" bytes and has "+strconv.FormatInt(free, 10)+": "+path,
		map[string]string{api.ValuePath: path, "need": strconv.FormatInt(need, 10), "free": strconv.FormatInt(free, 10)})
}

func errBusy(id string) error {
	return fail(api.APIBusy, api.ReasonModelBusy, "A download, a check or a move of the models runs: "+id, map[string]string{"id": id})
}

func errState(id, state string) error {
	return fail(api.APIInvalid, api.ReasonModelState, id+" is "+state, map[string]string{"id": id, "state": state})
}

func errMoveSame(path string) error {
	return fail(api.APIInvalid, api.ReasonModelsMoveSame, "The models folder is there already: "+path, map[string]string{api.ValuePath: path})
}

func errMoveTaken(path string) error {
	return fail(api.APIInvalid, api.ReasonModelsMoveTaken, "That folder holds models already: "+path, map[string]string{api.ValuePath: path})
}

func errMoveFailed(file string, err error) error {
	return fail(api.APIFileSystem, api.ReasonModelsMoveFailed, "Copying "+file+" failed: "+err.Error(),
		map[string]string{"file": file, api.ValueDetail: err.Error()})
}

func errMoveNoRoom(path string, need, free int64) error {
	return fail(api.APIFileSystem, api.ReasonModelsMoveNoRoom,
		"The models need "+strconv.FormatInt(need, 10)+" bytes and there are "+strconv.FormatInt(free, 10)+" free: "+path,
		map[string]string{api.ValuePath: path, "need": strconv.FormatInt(need, 10), "free": strconv.FormatInt(free, 10)})
}

func errRole(id, role string) error {
	return fail(api.APIInvalid, api.ReasonModelRole, id+" does not take the role "+role, map[string]string{"id": id, "role": role})
}
