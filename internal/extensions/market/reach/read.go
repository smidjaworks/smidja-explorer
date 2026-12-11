package reach

import (
	"context"
	"errors"

	"reflib/internal/extensions/market"
)

// Serials are the last serials kept of a source's documents: a document
// with a lower one is a rollback, refused. Each source's are its own.
type Serials struct {
	Catalog int64 `json:"catalog"`
	Index   int64 `json:"index"`
}

// Read is a source read and verified: its catalogue, its index of
// extensions and where that index is (the URLs in it resolve against it),
// and the serials to keep.
type Read struct {
	Catalog  market.Catalog
	Index    market.Index
	IndexURL string
	Serials  Serials
}

// Read fetches the catalogue of src and its signature, then its index of
// extensions and that one's signature, and verifies both with src's key:
// the serials never lower than last, a static source's levels at most
// Signed, the index the one the catalogue lists.
func (c *Client) Read(ctx context.Context, src market.Source, last Serials) (Read, error) {
	catURL, err := src.CatalogURL()
	if err != nil {
		return Read{}, &Error{Code: FailedStatus, Err: err}
	}
	cat, err := c.catalog(ctx, src, catURL, last.Catalog)
	if err != nil {
		return Read{}, err
	}
	entry, ok := kindEntry(cat)
	if !ok {
		return Read{}, &market.Refusal{Code: market.RefusedNoKind, Err: errNoKind}
	}
	idxURL, idx, err := c.index(ctx, src, catURL, entry, last.Index)
	if err != nil {
		return Read{}, err
	}
	return Read{Catalog: cat, Index: idx, IndexURL: idxURL, Serials: Serials{Catalog: cat.Serial, Index: idx.Serial}}, nil
}

// catalog fetches and verifies the catalogue at catURL.
func (c *Client) catalog(ctx context.Context, src market.Source, catURL string, last int64) (market.Catalog, error) {
	body, err := c.get(ctx, src.ID, WhatCatalogue, download{address: catURL, limit: maxCatalog})
	if err != nil {
		return market.Catalog{}, err
	}
	sig, err := c.get(ctx, src.ID, WhatSignature, download{address: catURL + ".sig", limit: maxSignature})
	if err != nil {
		return market.Catalog{}, err
	}
	e, err := src.Expect(c.now(), last)
	if err != nil {
		return market.Catalog{}, &market.Refusal{Code: market.RefusedSignature, Err: err}
	}
	return market.VerifyCatalog(body, sig, e)
}

// index fetches and verifies the index entry points to, its URLs resolved
// against the catalogue's.
func (c *Client) index(ctx context.Context, src market.Source, catURL string, entry market.KindEntry, last int64) (string, market.Index, error) {
	idxURL, err := market.Resolve(catURL, entry.Index)
	if err != nil {
		return "", market.Index{}, &Error{Code: FailedStatus, Err: err}
	}
	sigURL, err := market.Resolve(catURL, entry.Signature)
	if err != nil {
		return "", market.Index{}, &Error{Code: FailedStatus, Err: err}
	}
	body, err := c.get(ctx, src.ID, WhatIndex, download{address: idxURL, limit: maxIndex})
	if err != nil {
		return "", market.Index{}, err
	}
	sig, err := c.get(ctx, src.ID, WhatSignature, download{address: sigURL, limit: maxSignature})
	if err != nil {
		return "", market.Index{}, err
	}
	e, err := src.Expect(c.now(), last)
	if err != nil {
		return "", market.Index{}, &market.Refusal{Code: market.RefusedSignature, Err: err}
	}
	idx, err := market.VerifyIndex(body, sig, e, market.Kind, entry.SHA256)
	return idxURL, idx, err
}

// kindEntry is the catalogue's entry of the extensions' index.
func kindEntry(cat market.Catalog) (market.KindEntry, bool) {
	for _, k := range cat.Kinds {
		if k.Kind == market.Kind {
			return k, true
		}
	}
	return market.KindEntry{}, false
}

// errNoKind is a catalogue without an index of extensions.
var errNoKind = errors.New("the catalogue lists no index of extensions")
