package maxibot

import (
	"sync/atomic"
	"testing"
)

// No HTTP or user work. Measure routing and, for FSM, lock/store overhead.
func BenchmarkDispatch(b *testing.B) {
	for _, mode := range []string{"Command", "ParallelCommand", "ParallelDialogs", "SharedDialog"} {
		b.Run(mode, func(b *testing.B) {
			bot := &Bot{}
			ctx := b.Context()
			handler := func(Context) error { return nil }
			if err := bot.Handle("/ping", handler); err != nil {
				b.Fatal(err)
			}
			stateful := mode == "ParallelDialogs" || mode == "SharedDialog"
			if stateful {
				if err := bot.OnState("step", handler); err != nil {
					b.Fatal(err)
				}
			}
			setup := func(id int64) Update {
				if !stateful {
					return commandUpdate("/ping")
				}
				u := dialogMessage(id, 1, "answer")
				if err := bot.NewContext(ctx, u).SetState("step", nil); err != nil {
					b.Error(err)
				}
				return u
			}
			u := setup(1)
			b.ReportAllocs()
			b.ResetTimer()
			if mode == "Command" {
				for b.Loop() {
					if err := bot.Dispatch(ctx, u); err != nil {
						b.Fatal(err)
					}
				}
				return
			}
			var next atomic.Int64
			b.RunParallel(func(pb *testing.PB) {
				update := u
				if mode == "ParallelDialogs" {
					update = setup(next.Add(1) + 1)
				}
				for pb.Next() {
					if err := bot.Dispatch(ctx, update); err != nil {
						b.Error(err)
						return
					}
				}
			})
		})
	}
}
