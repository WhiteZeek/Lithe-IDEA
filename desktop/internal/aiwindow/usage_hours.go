package aiwindow

import (
	"context"
	"time"

	"github.com/1lck/Lithe-IDEA/desktop/internal/agents"
)

// A local day may span several UTC offsets. Midnight is the nominal midnight
// under this part's offset, even if a clock change skipped that midnight.
type dayPart struct {
	start, end, midnight time.Time
}

func localDayParts(now time.Time) []dayPart {
	y, m, d := now.Date()
	wall := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	// This UTC window contains the entire local date at every supported offset.
	limit := wall.Add(48 * time.Hour)
	var parts []dayPart
	for at := wall.Add(-24 * time.Hour).In(now.Location()); at.Before(limit); {
		_, next := at.ZoneBounds()
		if !next.After(at) || next.After(limit) {
			next = limit.In(now.Location())
		}
		midnight := wall.Add(-time.Duration(utcOffset(at)) * time.Second).In(now.Location())
		start, end := midnight, midnight.Add(24*time.Hour)
		if at.After(start) {
			start = at
		}
		if next.Before(end) {
			end = next
		}
		if start.Before(end) {
			parts = append(parts, dayPart{start, end, midnight})
		}
		at = next
	}
	return parts
}

// readHourBars fills the display axis from Core's sparse summaries. The
// rolling window has a fixed anchor even when the local clock changes.
func readHourBars(ctx context.Context, source Source, period usagePeriod, now time.Time, query agents.StatsQuery) ([]bucket, error) {
	query.GroupBy = "hour"
	if period == period24h {
		start := time.UnixMilli(query.SinceMs).In(now.Location())
		query.HourAnchorMs = &query.SinceMs
		return readHourPart(ctx, source, dayPart{start, now, start}, now, query)
	}

	var clock [24][]bucket
	for _, part := range localDayParts(now) {
		bars, err := readHourPart(ctx, source, part, now, query)
		if err != nil {
			return nil, err
		}
		for _, bar := range bars {
			h := bar.start.Hour()
			clock[h] = append(clock[h], bar)
		}
	}
	var bars []bucket
	for h, column := range clock {
		if len(column) == 0 {
			// No real instant maps to this clock hour. Keep only a wall-clock label.
			y, m, d := now.Date()
			label := time.Date(y, m, d, h, 0, 0, 0, time.UTC)
			bars = append(bars, bucket{start: label, end: label.Add(time.Hour), skipped: true, width: 1})
		}
		for _, bar := range column {
			bar.width = 1 / float32(len(column))
			bars = append(bars, bar)
		}
	}
	return bars, nil
}

func readHourPart(ctx context.Context, source Source, part dayPart, now time.Time, query agents.StatsQuery) ([]bucket, error) {
	query.SinceMs = part.start.UnixMilli()
	query.UntilMs = min(part.end.UnixMilli(), now.UnixMilli())
	query.UTCOffsetSeconds = utcOffset(part.start)
	byStart := make(map[int64]agents.Summary)
	if query.SinceMs < query.UntilMs {
		stats, err := source.Stats(ctx, query)
		if err != nil {
			return nil, err
		}
		for _, s := range stats.Summaries {
			byStart[s.Key.StartMs] = s
		}
	}

	var bars []bucket
	for base := part.midnight; base.Before(part.end); base = base.Add(time.Hour) {
		end := base.Add(time.Hour)
		if !end.After(part.start) {
			continue
		}
		start := base
		if part.start.After(start) {
			start = part.start
		}
		if part.end.Before(end) {
			end = part.end
		}
		s, found := byStart[base.UnixMilli()]
		t := sums(s.Tokens)
		bars = append(bars, bucket{start: start, end: end, future: start.After(now),
			width: 1, in: t.prompt(), out: t.output, calls: s.Calls, empty: !found})
	}
	return bars, nil
}
