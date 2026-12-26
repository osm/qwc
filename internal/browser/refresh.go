package browser

import (
	"context"
	"errors"
	"slices"

	"github.com/osm/qwc/internal/quake"
)

// Refresh reads from the newest match until the results overlap the
// loaded archive. Older pages and their pagination cursor are reusable.
func (a Archive) Refresh(ctx context.Context, src Source) (Archive, error) {
	fresh, err := LoadArchive(ctx, src, a.GameSearch, nil)
	if err != nil || len(a.Games) == 0 {
		return fresh, err
	}

	for fresh.Next != nil {
		last := *fresh.Next
		if !olderThan(a.Games[0], last) {
			fresh.keepOlder(a, last)
			break
		}

		page, err := LoadArchive(ctx, src, a.GameSearch, &last)
		if err != nil {
			return Archive{}, err
		}
		if len(page.Games) > 0 && !olderThan(page.Games[0], last) {
			return Archive{}, errors.New("repeated demo page")
		}
		fresh.Games = append(fresh.Games, page.Games...)
		fresh.Next = page.Next
	}
	return fresh, nil
}

func (a *Archive) keepOlder(old Archive, last quake.GameCursor) {
	start := slices.IndexFunc(old.Games, func(g quake.Game) bool {
		return olderThan(g, last)
	})
	if start >= 0 {
		a.Games = append(a.Games, old.Games[start:]...)
		a.Next = old.Next
	}
}

// Match the Hub's descending order, including ties on the timestamp.
func olderThan(g quake.Game, cursor quake.GameCursor) bool {
	return g.Time.Before(cursor.Time) ||
		g.Time.Equal(cursor.Time) && g.ID < cursor.ID
}
