package main

import (
	"lumina-nexus/internal/api"
	"lumina-nexus/internal/blockchain"
	"lumina-nexus/internal/database"
	"lumina-nexus/internal/engine"
	"os"

	"github.com/ethereum/go-ethereum/core/types"
)

func main() {
	// Initialize Components
	db := database.InitDB()
	matrix := &engine.MatrixEngine{DB: db}
	eth := blockchain.NewEthWorker(os.Getenv("ETHERLINK_WS"))
	tez := blockchain.NewTezosWorker(os.Getenv("TEZOS_RPC"))

	logsChan := make(chan types.Log)

	// Background Workers
	go eth.ListenEvents(os.Getenv("CONTRACT_ADDR"), logsChan)
	go engine.RunSleepCycle(matrix)

	// API
	go api.StartServer()

	// Main Event Loop
	for logEntry := range logsChan {
		assetID := logEntry.Topics[1].Hex()

		// 1. Record in DB
		db.Create(&database.RWAEvent{TxHash: logEntry.TxHash.Hex(), AssetID: assetID})

		// 2. Push to Tezos
		l1Hash := tez.PushToTezos(assetID, "Update_State")

		// 3. Matrix Optimization
		matrix.ProcessSync(assetID, logEntry.TxHash.Hex())

		_ = l1Hash
	}
}
