package main

import (
	"github.com/miffyG/go-eth-learn/internal"
	"github.com/miffyG/go-eth-learn/internal/utils"
)

func main() {
	// internal.QueryBlockInfo(9165625)
	// internal.SendTransaction()
	internal.QueryTokenBalance()
	utils.CloseClient()
}
