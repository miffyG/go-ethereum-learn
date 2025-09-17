package internal

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/miffyG/go-eth-learn/internal/token"
	"github.com/miffyG/go-eth-learn/internal/utils"
)

func QueryTokenBalance() {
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
	fmt.Printf("代币所在地址: %s\n", fromAddress.Hex())
	tokenAddressHex := utils.GetERC20Address()
	fmt.Printf("代币合约地址: %s\n", tokenAddressHex)
	instance, err := token.NewToken(common.HexToAddress(tokenAddressHex), client)
	if err != nil {
		fmt.Println("实例化代币合约失败: ", err)
		return
	}

	balance, err := instance.BalanceOf(nil, fromAddress)
	if err != nil {
		fmt.Println("查询代币余额失败: ", err)
		return
	}
	fmt.Printf("代币余额: %s\n", balance.String())
}
