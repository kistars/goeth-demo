package main

import (
	"context"
	"fmt"
	"goeth-demo/config"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func FilterLogs() {
	client, err := ethclient.Dial(config.SepoliaAddr)
	if err != nil {
		log.Fatal(err)
	}
	contractAddr := common.HexToAddress("0xcEE5AA84032D4a53a0F9d2c33F36701c3eAD5895")
	logs, err := client.FilterLogs(context.Background(), ethereum.FilterQuery{
		FromBlock: big.NewInt(8923600),
		ToBlock:   big.NewInt(8923699),
		Addresses: []common.Address{contractAddr},
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, l := range logs {
		fmt.Println("l.blockNum:", l.BlockNumber)
		fmt.Printf("l.Topics[0]: %v\n", l.Topics[0])
	}
}
