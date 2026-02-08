package blockchain

import (
	"context"
	"log"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type EthWorker struct {
	Client *ethclient.Client
}

func NewEthWorker(url string) *EthWorker {
	c, err := ethclient.Dial(url)
	if err != nil {
		log.Fatalf("[ETH] Dial error: %v", err)
	}
	return &EthWorker{Client: c}
}

// ListenEvents monitors the Etherlink smart contract for RWA updates
func (e *EthWorker) ListenEvents(contractHex string, logsChan chan types.Log) {
	contractAddr := common.HexToAddress(contractHex)
	query := ethereum.FilterQuery{Addresses: []common.Address{contractAddr}}

	sub, err := e.Client.SubscribeFilterLogs(context.Background(), query, logsChan)
	if err != nil {
		log.Fatalf("[ETH] Subscription failed: %v", err)
	}

	log.Printf("[ETH] Listening for events at %s...", contractHex)
	for err := range sub.Err() {
		log.Printf("[ETH] Stream error: %v", err)
	}
}
