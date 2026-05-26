package main

import (
	"fmt"
	"sync/atomic"
	"time"

	ext "github.com/reugn/go-streams/extension"
	"github.com/reugn/go-streams/flow"
)

// main demonstrates adaptive throttling with simulated resource pressure.
// The demo:
// 1. Produces 250 elements in bursts
// 2. Processes elements with CPU-intensive work (50ms each)
// 3. Simulates memory pressure that increases then decreases (creating throttling-recovery cycle)
// 4. The adaptive throttler adjusts throughput based on CPU/memory usage
// 5. Shows throttling down to ~1/sec during high memory, then recovery back to 40/sec
// 6. Stats are logged every 500ms showing rate adaptation
func main() {
	var elementsProcessed atomic.Int64

	// Set up demo configuration with memory simulation
	throttler := setupDemoThrottler(&elementsProcessed)

	in := make(chan any)
	out := make(chan any) // Unbuffered channel to prevent apparent bursts

	source := ext.NewChanSource(in)
	sink := ext.NewChanSink(out)

	statsDone := make(chan struct{})
	go logThrottlerStats(throttler, statsDone)
	defer close(statsDone)

	go func() {
		source.
			Via(throttler).
			Via(flow.NewPassThrough()).
			To(sink)
	}()

	go produceBurst(in, 250)

	var cpuWorkChecksum uint64

	// Process the output
	elementsReceived := 0
	for element := range sink.Out {
		fmt.Printf("consumer received %v\n", element)
		elementsProcessed.Add(1)
		elementsReceived++

		// Perform CPU-intensive work
		burnCPU(50*time.Millisecond, &cpuWorkChecksum)

		time.Sleep(25 * time.Millisecond)
	}

	fmt.Printf("CPU work checksum: %d\n", cpuWorkChecksum)
	fmt.Printf("Total elements produced: 250, Total elements received: %d\n", elementsReceived)
	if elementsReceived == 250 {
		fmt.Println("✅ SUCCESS: All elements processed without dropping!")
	} else {
		fmt.Printf("❌ FAILURE: %d elements were dropped!\n", 250-elementsReceived)
	}

	fmt.Println("adaptive throttling pipeline completed")
}

// setupDemoThrottler creates and configures an adaptive throttler with demo settings
func setupDemoThrottler(elementsProcessed *atomic.Int64) *flow.AdaptiveThrottler {
	_ = "STUB: not implemented"
	return nil
}

// Memory Reader Simulation - Creates a cycle: low -> high -> low memory usage

// Phase 1: Low memory, allow high throughput
// 5% to 13%
// Phase 2: Increasing memory pressure, cause throttling
// 15% to 43%
// Phase 3: High memory, keep throttled down to ~1/sec
// 30% to 42%
// Phase 4: Memory decreases, allow recovery back to 40/sec
// 25% down to ~5%

func produceBurst(in chan<- any, total int) { _ = "STUB: not implemented"; return }

func burnCPU(duration time.Duration, checksum *uint64) { _ = "STUB: not implemented"; return }

func logThrottlerStats(at *flow.AdaptiveThrottler, done <-chan struct{}) {
	_ = "STUB: not implemented"
	return
}
