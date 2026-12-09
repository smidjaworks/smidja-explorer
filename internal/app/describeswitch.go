package app

import (
	"context"

	"reflib/internal/models"
)

// The end of a switch (ADR 0014, 0047 §15): a pending model describes the
// library beside the active one, and the switch is done when it has
// described every file it must cover: its filler read to the end since the
// last kick, and none of its jobs is pending or running. A file whose job
// failed does not hold the switch; it stays due for the next pass.

// endSwitches tells SwitchDone each pending role whose model is done.
func (d *Describe) endSwitches(ctx context.Context, running []models.Role) {
	if d.SwitchDone == nil {
		return
	}
	for _, role := range running {
		if !role.Pending {
			continue
		}
		done, err := d.switchDone(ctx, role)
		if err != nil {
			describeLog.Error("the switch of a role", "role", role.Name, "err", err)
			continue
		}
		if done {
			d.SwitchDone(ctx, role.Name)
		}
	}
}

// switchDone says whether a pending model has described every file it
// must cover.
func (d *Describe) switchDone(ctx context.Context, role models.Role) (bool, error) {
	info := role.Info()
	if !d.isCaught(info.ID) {
		return false, nil
	}
	counts, err := d.lib.CountModelJobs(ctx, info.Producer, info.ID)
	if err != nil {
		return false, err
	}
	return counts.Pending == 0 && counts.Running == 0, nil
}
