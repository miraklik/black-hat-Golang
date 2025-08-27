package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	WalletAddress = "0x9823dda4Bac5331a6dFe7A2883075A7f3D72Bb64"
)

func main() {
	client, err := ethclient.Dial("https://mainnet.infura.io/v3/dfa0335a8d2b4364bd669159aa3dc734")
	if err != nil {
		log.Fatal("Failed to connect to Ethereum client:", err)
	}

	fmt.Printf("Start Ethereum Classic (ETC) mining with wallet address %s\n", WalletAddress)
	start := time.Now()

	WalletAddressHex := common.HexToAddress(WalletAddress)

	for {
		block, err := client.BlockByNumber(context.Background(), nil)
		if err != nil {
			log.Fatalf("Failed to get latest block: %v", err)
		}

		newBlock := createNewBlock(block, WalletAddressHex)

		fmt.Printf("Block forged in %s | height %v | hash %s | nonce %d\n",
			time.Since(start), newBlock.Number(), newBlock.Hash(), newBlock.Nonce())
	}
}

func createNewBlock(parent *types.Block, miner common.Address) *types.Block {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		log.Fatalf("failed to generate nonce: %v", err)
	}

	header := &types.Header{
		ParentHash: parent.Hash(),
		Number:     new(big.Int).Add(parent.Number(), big.NewInt(1)),
		Time:       uint64(time.Now().Unix()),
		Difficulty: parent.Difficulty(),
		Coinbase:   miner,
		Nonce:      types.BlockNonce(nonce),
	}

	emptyTxs := types.Transactions{}
	emptyUncles := []*types.Header{}
	emptyWithdrawals := types.Withdrawals{}

	newBlock := types.NewBlock(header, &types.Body{
		Transactions: emptyTxs,
		Uncles:       emptyUncles,
		Withdrawals:  emptyWithdrawals,
	}, nil, nil)

	return newBlock
}
