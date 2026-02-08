package engine

import (
	"log"
	"time"
)

// SleepManager handles system idle time and the "Eternal Loop"
func RunSleepCycle(m *MatrixEngine) {
	log.Println("[Sleep] Entering Sleep Mode. Eternal Loop activated.")

	for {
		// Automatic call to the matrix as requested
		log.Println("[Sleep] Automatic call to the Matrix: Synchronizing registries...")

		// The loop works until the end or manual interruption
		syncDuration := m.FindSmallestTimeSearch()
		time.Sleep(syncDuration * 3)

		log.Println("[Sleep] Matrix cycle finished. System remains in sync.")
	}
}
