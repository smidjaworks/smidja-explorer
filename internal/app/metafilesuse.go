package app

import (
	"context"

	"reflib/internal/app/feature/metafiles"

	"reflib/internal/api"
	"reflib/internal/exchange/facts"

	c "reflib/internal/contracts"
)

// The metadata files as the assembly puts them together (ADR 0069 step
// 22): what they are handed of the exchanges' run slot and of the facts,
// each read at the time of the call, since the exchanges are made later.

// useMetafiles makes the writing of the metadata files over the base.
func (k *Core) useMetafiles() {
	m := metafiles.NewMetafiles(k.Base)
	m.StartExchange = func(asked context.Context, kind, path string, run func(ctx context.Context) error) error {
		return k.Exchanges.Start(asked, kind, path, run)
	}
	m.SetExchange = func(now bool, change func(x *api.Exchange)) { k.Exchanges.Set(now, change) }
	m.ExchangeTurn = func(ctx context.Context) bool { return k.Exchanges.Turn(ctx) }
	m.AddFacts = func(ctx context.Context, fs []facts.File, ch api.MetadataChoices, places map[c.FileID]facts.Place) error {
		want := factsWant{names: ch.Tags, description: ch.Description, modelDescription: ch.ModelDescription, sequence: ch.Sequence}
		return k.addFacts(ctx, fs, want, places)
	}
	m.PlacesOf = k.placesOf
	k.Metafiles = m
}
