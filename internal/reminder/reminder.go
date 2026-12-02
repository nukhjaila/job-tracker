package reminder

import (
	"context"
	"log"
	"time"

	"job-tracker/internal/model"
)

type Store interface {
	GetUpcomingInterviews(ctx context.Context, from, to time.Time) ([]model.Application, error)
}

func Start(ctx context.Context, store Store, interval, window time.Duration) {
	reminders := make(chan model.Application, 16)

	go check(ctx, store, interval, window, reminders)
	go notify(reminders)
}

func check(ctx context.Context, store Store, interval, window time.Duration, out chan<- model.Application) {
	defer close(out)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sent := make(map[int]time.Time)

	run := func() {
		now := time.Now()

		qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		apps, err := store.GetUpcomingInterviews(qctx, now, now.Add(window))
		if err != nil {
			log.Printf("reminder: load interviews: %v", err)
			return
		}

		for _, app := range apps {
			if prev, ok := sent[app.ID]; ok && prev.Equal(*app.InterviewDate) {
				continue
			}
			select {
			case out <- app:
				sent[app.ID] = *app.InterviewDate
			case <-ctx.Done():
				return
			}
		}
	}

	run()
	for {
		select {
		case <-ticker.C:
			run()
		case <-ctx.Done():
			return
		}
	}
}

func notify(in <-chan model.Application) {
	for app := range in {
		log.Printf("REMINDER: interview with %s (%s) at %s",
			app.Company, app.Position,
			app.InterviewDate.UTC().Format("02 Jan 2006 15:04 MST"))
	}
}
