package internal

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/miffyG/go-eth-learn/internal/utils"
)

func QueryBlockInfo(blockNumber int64) {
	client := utils.GetClient()
	block, err := client.BlockByNumber(context.Background(), big.NewInt(blockNumber))
	if err != nil {
		fmt.Println("查询区块信息失败: ", err)
		return
	}
	fmt.Printf("区块哈希: %s\n", block.Hash().Hex())
	fmt.Printf("区块时间戳: %d\n", block.Time())
	fmt.Printf("区块交易数量: %d\n", len(block.Transactions()))
}

func SendTransaction() {
	client := utils.GetClient()
	privateKeyHex := utils.GetPrivateKeyHex()
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Println("解析私钥失败: ", err)
		return
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Println("无法将公钥转换为 ECDSA 格式")
		return
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("发送账户地址: %s\n", fromAddress.Hex())
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		fmt.Println("获取账户 nonce 失败: ", err)
		return
	}
	fmt.Printf("账户 nonce: %d\n", nonce)

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Println("获取建议的 Gas 价格失败: ", err)
		return
	}
	fmt.Printf("建议的 Gas 价格: %s\n", gasPrice.String())

	toAddress := common.HexToAddress("0xA843E7d8186DFD2E0647AEe3bE1A2F84AC009aAC")
	fmt.Printf("接收账户地址: %s\n", toAddress.Hex())
	value := big.NewInt(1000000000000000) // 0.001 ETH
	fmt.Printf("转账金额: %s eth\n", new(big.Float).Quo(new(big.Float).SetInt(value), big.NewFloat(1e18)).String())
	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:  fromAddress,
		To:    &toAddress,
		Value: value,
		Data:  nil,
	})
	if err != nil {
		fmt.Println("估算 Gas 限制失败: ", err)
		return
	}
	fmt.Printf("估算的 Gas 限制: %d\n", gasLimit)

	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Println("获取网络 ID 失败: ", err)
		return
	}
	fmt.Printf("网络 ID: %s\n", chainID.String())
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		fmt.Println("签名交易失败: ", err)
		return
	}
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		fmt.Println("发送交易失败: ", err)
		return
	}
	fmt.Printf("交易已发送: %s\n", signedTx.Hash().Hex())
}
