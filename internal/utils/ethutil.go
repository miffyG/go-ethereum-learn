package utils

import (
	"fmt"
	"log"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

var client *ethclient.Client

func init() {
	initializeClient()
}

func initializeClient() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("加载 .env 文件失败: ", err)
		return
	}
	if client == nil {
		client, err = ethclient.Dial(os.Getenv("API_HTTPS_URL"))
		if err != nil {
			log.Fatalln("连接以太坊客户端失败: ", err)
		}
		fmt.Println("以太坊客户端连接成功")
	}
}

func GetClient() *ethclient.Client {
	if client == nil {
		initializeClient()
	}
	return client
}

func GetPrivateKeyHex() string {
	privateKey := os.Getenv("PRIVATE_KEY")
	if privateKey == "" {
		fmt.Println("未设置 PRIVATE_KEY 环境变量")
	}
	return privateKey
}

func GetERC20Address() string {
	tokenAddress := os.Getenv("TOKEN_CONTRACT_ADDRESS")
	if tokenAddress == "" {
		fmt.Println("未设置 TOKEN_CONTRACT_ADDRESS 环境变量")
	}
	return tokenAddress
}

func CloseClient() {
	if client != nil {
		client.Close()
		client = nil
	}
}
