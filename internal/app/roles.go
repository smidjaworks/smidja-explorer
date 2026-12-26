package app

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The folders' rules for a conditional role and the models on a file
// (ADR 0047 §3, §14; board 48), as the UI calls them.

// RoleService is api.RoleAPI.
type RoleService struct{ core *Core }

var _ api.RoleAPI = (*RoleService)(nil)

func NewRoleService(core *Core) *RoleService { return &RoleService{core: core} }

// stepRoleRule is the undo step of a change of folders' rules. Its args:
// mode, the first folder's name, how many folders, and, for the app, the
// role and the folders' IDs.
const stepRoleRule = "roles.rule"

// conditionalRoles are the roles a folder's rule may be set for.
var conditionalRoles = []c.ModelRole{c.RoleTaggerImagePhoto}

// fileModelOrder is the order of the roles on a file: the taggers, then
// the embedder.
var fileModelOrder = []c.ModelRole{c.RoleTaggerImage, c.RoleTaggerImagePhoto, c.RoleEmbedderImage}

func errRoleUnknown(role string) error {
	return fail(api.APIInvalid, api.ReasonRoleNoRule, "No folder rule can be set for the role "+role, map[string]string{"role": role})
}

func errRoleMode(mode string) error {
	return fail(api.APIInvalid, "", "A folder's rule is always, never or none, not "+mode, map[string]string{"mode": mode})
}

func errNotLibraryFolder(path string) error {
	return fail(api.APIInvalid, api.ReasonNotInLibrary, "Only a library folder has a rule: "+path, map[string]string{api.ValuePath: path})
}

// RoleRules lists every folder's rule, by path, then role.
func (s *RoleService) RoleRules() ([]api.RoleRule, error) {
	ctx := context.Background()
	rules, err := s.core.Lib.RoleRules(ctx)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	hidden := s.core.HiddenPaths(ctx, conv.Map(rules, func(r c.RoleRule) string { return r.Path })...)
	rules = slices.DeleteFunc(rules, func(r c.RoleRule) bool { return hidden[r.Path] })
	return conv.Map(rules, func(r c.RoleRule) api.RoleRule {
			return api.RoleRule{Dir: int64(r.Dir), Path: r.Path, Role: string(r.Role), Mode: string(r.Mode)}
		}),

		nil
}

// SetRoleRule sets the rule of library folders for a role, one step of
// undo, and looks again at the files below them.
func (s *RoleService) SetRoleRule(dirs []int64, role, mode string) (api.RoleRuleChange, error) {
	ctx := context.Background()
	if !slices.Contains(conditionalRoles, c.ModelRole(role)) {
		return api.RoleRuleChange{}, errRoleUnknown(role)
	}
	if mode != "" && mode != api.RoleRuleAlways && mode != api.RoleRuleNever {
		return api.RoleRuleChange{}, errRoleMode(mode)
	}
	folders, err := s.core.libraryFolders(ctx, conv.Typed[c.DirID](dirs))
	if err != nil || len(folders) == 0 {
		return api.RoleRuleChange{}, err
	}
	files, err := s.core.Lib.QueryIDs(ctx, filesBelow(folders))
	if err != nil {
		return api.RoleRuleChange{}, storeError(err, errFolderUnknown())
	}
	err = s.core.InStep(ctx, roleRuleStep(folders, role, mode, len(files)), func(step c.StepID) error {
		for _, d := range folders {
			if err := s.core.Lib.SetRoleRule(ctx, step, d.ID, c.ModelRole(role), c.RoleMode(mode)); err != nil {
				return storeError(err, errFolderUnknown())
			}
		}
		return nil
	})
	if err != nil {
		return api.RoleRuleChange{}, err
	}
	return s.core.rulesChanged(ctx, c.ModelRole(role), files)
}

// libraryFolders are the folders by ID, each a library folder; an
// unknown one or one outside the library refuses them all.
func (k *Core) libraryFolders(ctx context.Context, dirs []c.DirID) ([]c.Dir, error) {
	out := make([]c.Dir, 0, len(dirs))
	for _, id := range dirs {
		d, err := k.Lib.Dir(ctx, id)
		switch {
		case errors.Is(err, c.ErrNoRow):
			return nil, errFolderUnknown()
		case err != nil:
			return nil, storeError(err, errFolderUnknown())
		case !d.Library:
			return nil, errNotLibraryFolder(d.Path)
		}
		out = append(out, d)
	}
	return out, nil
}

// filesBelow asks for the images in the folders and below them.
func filesBelow(folders []c.Dir) c.Query {
	return c.Query{
		Dirs: conv.Map(folders, func(d c.Dir) c.DirID { return d.ID }), Recursive: true, InLibrary: true,
		Kinds: []c.MediaKind{c.KindImage}, ShowHidden: true,
	}
}

// roleRuleStep is the step's info: what the history and the toast say,
// and the folders and role the app looks at again after an undo.
func roleRuleStep(folders []c.Dir, role, mode string, files int) c.StepInfo {
	dirs := make([]string, len(folders))
	for i, d := range folders {
		dirs[i] = strconv.FormatInt(int64(d.ID), 10)
	}
	return stepOf(stepRoleRule, files, "mode", mode, "name", folders[0].Name,
		"count", strconv.Itoa(len(folders)), "role", role, "dirs", strings.Join(dirs, ","))
}

// rulesChanged looks again at the files of changed rules: the scheduler
// makes the jobs of those that now match and drops the evidence of those
// that no longer do.
func (k *Core) rulesChanged(ctx context.Context, role c.ModelRole, files []c.FileID) (api.RoleRuleChange, error) {
	if k.Describe == nil {
		return api.RoleRuleChange{}, nil
	}
	due, dropped, err := k.Describe.RulesChanged(ctx, role, files)
	if err != nil {
		return api.RoleRuleChange{}, storeError(err, errNotBuilt())
	}
	return api.RoleRuleChange{Due: due, Dropped: dropped}, nil
}

// roleRuleTurned looks again at the files of a step of folders' rules
// that was undone or done again.
func (k *Core) roleRuleTurned(ctx context.Context, st c.Step) {
	var dirs []c.DirID
	for part := range strings.SplitSeq(st.Args["dirs"], ",") {
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			dirs = append(dirs, c.DirID(id))
		}
	}
	if len(dirs) == 0 {
		return
	}
	files, err := k.Lib.QueryIDs(ctx, filesBelow(conv.Map(dirs, func(id c.DirID) c.Dir { return c.Dir{ID: id} })))
	if err == nil {
		_, err = k.rulesChanged(ctx, c.ModelRole(st.Args["role"]), files)
	}
	logError("undo: the files of a folder's rule", err)
}
