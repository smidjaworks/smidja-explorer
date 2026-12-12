package counts

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The review counts held by the count service (ADR 0051 §3, §4): the
// sidebar's "To review" and the review tab's kinds. Waiting, the names
// waiting for the census, is a stored setting, read at each read and each
// send; the census asks for a send after it writes it.

// Review is the review counts held, with the names waiting, at once; the
// first read waits for the first count.
func (k *Counts) Review(ctx context.Context) (api.ReviewCount, error) {
	v, asOf, err := k.review.get(ctx, k.Nsfw())
	if err != nil {
		return api.ReviewCount{}, err
	}
	out := reviewCount(v)
	out.AsOf = int64(asOf)
	out.Waiting = k.waitingNames(ctx)
	return out, nil
}

// SendReview sends the review counts held again, without a recount, if
// they are not the ones sent last: the census changed the names waiting.
func (k *Counts) SendReview(ctx context.Context) {
	waiting := k.waitingNames(ctx)
	k.mu.Lock()
	var ev api.CountsChanged
	changed := k.reviewChanged(&ev, waiting, 0)
	k.mu.Unlock()
	if changed {
		k.sendEvent(ev)
	}
}

// reviewChanged puts the review counts held into the event when they are
// not the ones sent last, or when they are as of an answer the review
// screen waits for. The event is as of the counts when asOf is 0. The
// caller holds the lock.
func (k *Counts) reviewChanged(ev *api.CountsChanged, waiting int, asOf uint64) bool {
	v, at, ok := k.review.last()
	if !ok {
		return false
	}
	out := reviewCount(v)
	out.Waiting, out.AsOf = waiting, int64(at)
	promised := k.promised != 0 && at >= k.promised
	if k.sent != nil && sameCounts(*k.sent, out) && !promised {
		return false
	}
	if promised {
		k.promised = 0
	}
	k.sent, ev.Review = &out, &out
	if asOf == 0 {
		ev.AsOf = int64(at)
	}
	return true
}

// sameCounts says whether two review counts are the same but for when.
func sameCounts(a, b api.ReviewCount) bool {
	a.AsOf, b.AsOf = 0, 0
	return a == b
}

// reviewCount is the counts as the UI gets them.
func reviewCount(r c.ReviewCounts) api.ReviewCount {
	return api.ReviewCount{
		Suggested: r.Suggested, Unsure: r.Unsure, Conflicts: r.Conflicts, NewNames: r.NewNames,
		NewNamesFromSites: r.NewNamesFromSites, Recheck: r.Recheck, Total: r.Total(), Files: r.Files,
	}
}
