package app

import (
	"context"

	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The description groups as the assembly puts them together (ADR 0080):
// the look-alikes' feature over textvectors.db and the text model, run
// after the text model wrote description vectors and when the models in
// their roles change.

// UseDescriptionGroups hands the core the job of the description groups,
// with the duplicates groups and the models' names, and has it run after
// new description vectors.
func (k *Core) UseDescriptionGroups(g *lookalikes.Lookalikes) {
	k.DescriptionGroups = g
	g.DuplicateGroups = k.Duplicates.Groups // copies of one picture count once, as in the look-alikes
	g.DuplicateCopies = k.Duplicates.Copies
	g.ModelName = k.modelName
	k.Runner.Add(g)
	k.textsRead.Add(func([]c.FileID) { g.Kick() })
	k.RolesChanged.Add(func(*models.Registry) { g.Kick() })
}

// groupFiles are the files of the description group the query names, nil
// for none asked; a group no longer there is refused.
func (k *Core) groupFiles(ctx context.Context, group int64) ([]c.FileID, error) {
	if group == 0 {
		return nil, nil
	}
	if k.DescriptionGroups == nil {
		return nil, errDescriptionGroup()
	}
	files, ok, err := k.DescriptionGroups.Members(ctx, c.FileID(group))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errDescriptionGroup()
	}
	return files, nil
}
