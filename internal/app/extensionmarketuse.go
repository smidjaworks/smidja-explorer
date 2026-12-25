package app

import (
	"reflib/internal/app/base"
	"reflib/internal/app/feature/extensionmarket"
	"reflib/internal/app/feature/extensions"

	c "reflib/internal/contracts"
)

// newExtensionMarket is the marketplace's sources (ADR 0076) tied to the
// registry x of the extensions, two features that do not know each other
// (ADR 0069): a package a source lists is reviewed, added and updated by
// the registry as a file's is, and the registry asks the sources what they
// revoked and what they are called.
func newExtensionMarket(b *base.Base, lib c.Library, x *extensions.Extensions) *extensionmarket.Market {
	m := extensionmarket.New(b, lib, extensionmarket.Registry{
		Review: x.ReviewListed, Add: x.AddListed, Update: x.UpdateListed, ForgetUpdate: x.ForgetListed,
		Switch: x.Switch, HoldInstalls: x.HoldInstalls, Previous: x.Previous,
		MinLevel: x.MinLevel, AtLeast: x.AtLeast,
		View: x.View, Changed: x.Changed, Rev: x.Rev,
	})
	x.Market = extensions.Marketplace{RevokedBy: m.RevokedBy, SourceName: m.SourceName, Start: m.Start, Stop: m.Stop}
	return m
}
