package engine

import (
	"log"
	"lumina-nexus/internal/database"
	"time"

	"gorm.io/gorm"
)

type MatrixEngine struct {
	DB *gorm.DB
}

// FindSmallestTimeSearch calculates the delta between events to optimize sync speed
func (m *MatrixEngine) FindSmallestTimeSearch() time.Duration {
	var last database.RWAEvent
	res := m.DB.Order("created_at desc").First(&last)

	if res.Error != nil {
		return 5 * time.Second // Default fallback window
	}

	delta := time.Since(last.CreatedAt)
	if delta < 15*time.Second {
		return 1 * time.Second // High activity: minimize window
	}
	return 10 * time.Second // Low activity: save resources
}

func (m *MatrixEngine) ProcessSync(assetID string, hash string) {
	window := m.FindSmallestTimeSearch()
	log.Printf("[Matrix] Optimizing sync gap. Smallest time found: %v", window)

	time.Sleep(window)

	// Update database state
	m.DB.Model(&database.RWAEvent{}).Where("tx_hash = ?", hash).Update("is_processed", true)
	log.Println("[Matrix] Global state updated.")
}
