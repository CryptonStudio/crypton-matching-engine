package matching_test

import (
	"testing"
	"time"

	matching "github.com/cryptonstudio/crypton-matching-engine/matching"
	"github.com/stretchr/testify/require"
)

func TestWaitCompletion(t *testing.T) {
	addOrderBook := func(t *testing.T, engine *matching.Engine, id uint32) {
		t.Helper()
		limits := matching.Limits{
			Min:  matching.NewUint(matching.UintPrecision),
			Max:  matching.NewUint(matching.UintPrecision).Mul64(1000),
			Step: matching.NewUint(matching.UintPrecision),
		}
		_, err := engine.AddOrderBook(
			matching.NewSymbolWithLimits(id, "", limits, limits),
			matching.NewUint(0),
			matching.StopPriceModeConfig{Market: true, Mark: true, Index: true},
		)
		require.NoError(t, err)
	}

	addOrders := func(engine *matching.Engine, symbol uint32, count int) {
		for i := range count {
			engine.AddOrder(matching.NewLimitOrder(symbol, uint64(i+1), //nolint:errcheck
				matching.OrderSideBuy,
				matching.OrderDirectionOpen,
				matching.OrderTimeInForceGTC,
				matching.NewUint(matching.UintPrecision).Mul64(2),
				matching.NewUint(matching.UintPrecision).Mul64(2),
				matching.NewMaxUint(),
				matching.NewMaxUint(),
			))
		}
	}

	t.Run("multi thread", func(t *testing.T) {
		for range 20 {
			wtch := newWatchHandler()
			engine := matching.NewEngine(wtch, true)
			addOrderBook(t, engine, 1)
			addOrderBook(t, engine, 2)
			wtch.start()

			addOrders(engine, 1, 50)
			addOrders(engine, 2, 50)
			engine.WaitCompletion()

			done := wtch.counter.Load()
			require.NotZero(t, done)
			time.Sleep(10 * time.Millisecond)
			require.Equal(t, done, wtch.counter.Load(), "tasks still running after WaitCompletion")

			engine.Stop(false)
		}
	})

	t.Run("single thread", func(t *testing.T) {
		engine := matching.NewEngine(newWatchHandler(), false)
		addOrderBook(t, engine, 1)
		engine.WaitCompletion()
		engine.Stop(false)
	})

	t.Run("no order books", func(t *testing.T) {
		engine := matching.NewEngine(newWatchHandler(), true)
		engine.WaitCompletion()

		addOrderBook(t, engine, 1)
		_, err := engine.DeleteOrderBook(1)
		require.NoError(t, err)
		engine.WaitCompletion()
		engine.Stop(false)
	})
}
