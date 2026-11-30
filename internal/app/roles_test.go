package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The photo tagger's folder rules and the models on a file (board 48), on
// the photo rig: the embedder and the photo tagger in their roles, file 0
// a photo by its score and tagged by the photo tagger, files 1 and 2 not.

func TestAFolderRuleIsOneStepAndLooksAgainAtItsFiles(t *testing.T) {
	r, _, _ := photoRig(t)
	ctx := context.Background()
	roles := NewRoleService(r.core)
	got, err := roles.SetRoleRule([]int64{int64(r.dir)}, api.RolePhotoTagger, api.RoleRuleNever)
	must(t, err)
	if got.Dropped != 1 || got.Due != 0 || len(r.evidenceOf(t, r.files[0], joyID)) != 0 {
		t.Errorf("never: %+v, the photo's rows %d", got, len(r.evidenceOf(t, r.files[0], joyID)))
	}
	rules, err := roles.RoleRules()
	must(t, err)
	if len(rules) != 1 || rules[0].Dir != int64(r.dir) || rules[0].Mode != api.RoleRuleNever || rules[0].Role != api.RolePhotoTagger {
		t.Errorf("rules %+v", rules)
	}
	steps, err := r.lib.Steps(ctx, 1)
	must(t, err)
	dir, err := r.lib.Dir(ctx, r.dir)
	must(t, err)
	if a := steps[0].Args; steps[0].Action != stepRoleRule || a["mode"] != "never" || a["name"] != filepath.Base(dir.Path) || a["count"] != "1" {
		t.Errorf("the step %+v", steps[0].StepInfo)
	}
	if _, err := NewUndoService(r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	if rules, _ := roles.RoleRules(); len(rules) != 0 {
		t.Errorf("after undo: %+v", rules)
	}
	counts, err := r.lib.CountModelJobs(ctx, c.ProducerTagger, joyID)
	must(t, err)
	if counts.Pending != 1 {
		t.Errorf("the photo is not due again after the undo: %+v", counts)
	}
	got, err = roles.SetRoleRule([]int64{int64(r.dir)}, api.RolePhotoTagger, api.RoleRuleAlways)
	must(t, err)
	if got.Due != 3 { // the photo too: it lost its rows to the never and is not read again yet
		t.Errorf("always: %+v", got)
	}
}

func TestAFolderRuleIsRefusedOutsideItsRoleModesAndTheLibrary(t *testing.T) {
	r, _, _ := photoRig(t)
	ctx := context.Background()
	roles := NewRoleService(r.core)
	outside, err := r.lib.EnsureDir(ctx, t.TempDir())
	must(t, err)
	cases := []struct {
		dir          int64
		role, mode   string
		code, reason string
	}{
		{int64(r.dir), string(c.RoleTaggerImage), api.RoleRuleAlways, api.APIInvalid, api.ReasonModelRole},
		{int64(r.dir), api.RolePhotoTagger, "sometimes", api.APIInvalid, ""},
		{int64(outside.ID), api.RolePhotoTagger, api.RoleRuleNever, api.APIInvalid, api.ReasonNotInLibrary},
		{9999, api.RolePhotoTagger, api.RoleRuleNever, api.APINotFound, api.ReasonFolderUnknown},
	}
	for _, tc := range cases {
		_, err := roles.SetRoleRule([]int64{tc.dir}, tc.role, tc.mode)
		var apiErr *api.APIError
		if !errors.As(err, &apiErr) || apiErr.Code != tc.code || apiErr.Reason != tc.reason {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	if rules, _ := roles.RoleRules(); len(rules) != 0 {
		t.Errorf("a refused rule was kept: %+v", rules)
	}
}

func TestTheModelsOnAFileSayWhyThePhotoTaggerReadItOrNot(t *testing.T) {
	r, _, photo := photoRig(t)
	ctx := context.Background()
	roles := NewRoleService(r.core)
	got, err := roles.FileModels(int64(r.files[0]))
	must(t, err)
	if len(got) != 2 || got[0].Role != api.RolePhotoTagger || got[1].Role != string(c.RoleEmbedderImage) {
		t.Fatalf("roles %+v", got)
	}
	if m := got[0]; m.State != api.ModelRead || m.Model != joyID || m.Why != api.WhyScore || m.Score != 0.9 || m.Min != 0.5 || m.ReadMs == 0 {
		t.Errorf("the photo: %+v", m)
	}
	if m := got[1]; m.State != api.ModelRead || m.Model != siglipID {
		t.Errorf("its embedding: %+v", m)
	}
	got, err = roles.FileModels(int64(r.files[1]))
	must(t, err)
	if m := got[0]; m.State != api.ModelNotForFile || m.Why != api.WhyScore || m.Score != 0.2 {
		t.Errorf("not a photo: %+v", m)
	}
	must(t, r.lib.SetState(ctx, 0, []c.FileID{r.files[1]}, photo, c.TagConfirmed))
	_, err = roles.SetRoleRule([]int64{int64(r.dir)}, api.RolePhotoTagger, api.RoleRuleNever)
	must(t, err)
	got, err = roles.FileModels(int64(r.files[1]))
	must(t, err)
	if m := got[0]; m.State != api.ModelWaiting || m.Why != api.WhyConfirmed {
		t.Errorf("confirmed in a folder that says never: %+v", m)
	}
	got, err = roles.FileModels(int64(r.files[2]))
	must(t, err)
	dir, _ := r.lib.Dir(ctx, r.dir)
	if m := got[0]; m.State != api.ModelNotForFile || m.Why != api.WhyFolderNever || m.Folder != dir.Path {
		t.Errorf("a folder that says never: %+v", m)
	}
	if _, err := roles.FileModels(9999); err == nil {
		t.Error("an unknown file")
	}
}

func TestThePhotoTaggerIsListedWithoutAModel(t *testing.T) {
	r := newModelRig(t, 1)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	got, err := NewRoleService(r.core).FileModels(int64(r.files[0]))
	must(t, err)
	if len(got) != 2 || got[0].Role != api.RolePhotoTagger || got[0].State != api.ModelNoneActive || got[0].Model != "" {
		t.Fatalf("models %+v", got)
	}
	if got[1].State != api.ModelWaiting {
		t.Errorf("an embedder that has not read the file: %+v", got[1])
	}
}
