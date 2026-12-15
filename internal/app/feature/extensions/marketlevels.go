package extensions

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// The least level to install (board 211, 2): Any until the owner sets one;
// an install or an update below it is refused, from a source or a file,
// and those installed below it keep running, marked. A folder and an
// address are the owner's own code and are not held to it.

// keyMinLevel is the least level to install; any when never written.
const keyMinLevel = "extensionsMinLevel"

// levels are the levels lowest first; a level's rank is its place.
var levels = []string{
	api.ExtensionLevelUnsigned, api.ExtensionLevelSigned,
	api.ExtensionLevelVerifiedPublisher, api.ExtensionLevelReviewed,
}

// rankOf is level's place among levels; any and an unknown word rank
// lowest.
func rankOf(level string) int {
	return max(slices.Index(levels, level), 0)
}

// below says whether level is below least.
func below(level, least string) bool {
	return least != api.ExtensionLevelAny && rankOf(level) < rankOf(least)
}

// MinLevel is the least level to install.
func (x *Extensions) MinLevel(ctx context.Context) (string, error) {
	l, err := setting.ReadOr(ctx, x.store, keyMinLevel, api.ExtensionLevelAny)
	if err != nil {
		return l, storeError(err)
	}
	if l != api.ExtensionLevelAny && !slices.Contains(levels[1:], l) {
		return api.ExtensionLevelAny, nil
	}
	return l, nil
}

// SetMinLevel sets the least level to install: any, or a level a source
// lists.
func (x *Extensions) SetMinLevel(ctx context.Context, level string) error {
	if level != api.ExtensionLevelAny && !slices.Contains(levels[1:], level) {
		return apierr.New(api.APIInvalid, "", "Not a level: "+level, nil)
	}
	if err := setting.Write(ctx, x.store, keyMinLevel, level); err != nil {
		return storeError(err)
	}
	logger.Info("the least level to install was set", "level", level)
	x.changed(nil)
	return nil
}

// levelOf is e's level: its source's word, else its signature's.
func levelOf(e c.Extension) string {
	if e.Level != "" {
		return e.Level
	}
	return signatureLevel(e.Signer)
}

// signatureLevel is the level of a package signed by key, "" unsigned.
func signatureLevel(key string) string {
	if key == "" {
		return api.ExtensionLevelUnsigned
	}
	return api.ExtensionLevelSigned
}

// verdictLevel is the level of the package v: listed, the source's word,
// else its signature's.
func verdictLevel(v pack.Verdict, listed string) string {
	if listed != "" {
		return listed
	}
	return signatureLevel(v.Key)
}

// atLeast refuses the version of id at level when it is below the least
// level to install.
func (x *Extensions) atLeast(ctx context.Context, id, version, level string) error {
	least, err := x.MinLevel(ctx)
	if err != nil || !below(level, least) {
		return err
	}
	return apierr.New(api.APIInvalid, api.ReasonMarketBelowLevel, id+" "+version+" is "+level+"; the least level to install is "+least,
		map[string]string{valName: id, "version": version, "level": level, "min": least})
}

// reviewLevel gives rev its level, and the least level when it is below.
func (x *Extensions) reviewLevel(ctx context.Context, rev *api.ExtensionReview, level string) error {
	least, err := x.MinLevel(ctx)
	if err != nil {
		return err
	}
	rev.Level = level
	if below(level, least) {
		rev.MinLevel = least
	}
	return nil
}
