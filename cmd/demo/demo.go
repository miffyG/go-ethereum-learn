package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
	"github.com/miffyG/go-eth-learn/internal/token"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("加载 .env 文件失败: ", err)
		return
	}

	client, err := ethclient.Dial(os.Getenv("API_HTTPS_URL"))
	if err != nil {
		log.Fatal(err)
	}

	// blockNumber := big.NewInt(9165625)
	// 获取区块头信息
	/* header, err := client.HeaderByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(header.Number.Uint64())     // 5671744
	fmt.Println(header.Time)                // 1712798400
	fmt.Println(header.Difficulty.Uint64()) // 0
	fmt.Println(header.Hash().Hex())        // 0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5 */

	// 获取完整区块信息
	/* block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.Number().Uint64())     // 5671744
	fmt.Println(block.Time())                // 1712798400
	fmt.Println(block.Difficulty().Uint64()) // 0
	fmt.Println(block.Hash().Hex())          // 0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5
	fmt.Println(block.Transactions().Len())  // 70

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("chainId: ", chainId) // 11155111 */
	// 使用区块信息获取交易信息
	/* for _, tx := range block.Transactions() {
		if tx.Hash().Hex() != "0xb175a8c8ad62a67032742d84cc11b39c20043c9e6123790be39661c2983d7cea" {
			continue
		}
		fmt.Println("transaction hex: ", tx.Hash().Hex()) // 0x5f4e3f0f0e2a5e6f3c6e8b1a2d3c4b5a6e7f8g9h0i1j2k3l4m5n6o7p8q9r0s1t

		// 获取交易发送者地址
		signer := types.NewPragueSigner(chainId)
		from, err := types.Sender(signer, tx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("from: ", from.Hex()) // 0xYourSenderAddress
		time.Sleep(100 * time.Millisecond)
		receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			log.Fatal(err)
			log.Printf("交易%s获取收据失败: %v", tx.Hash().Hex(), err)
			continue
		}
		fmt.Println("receipt status: ", receipt.Status) // 1
	} */

	// 使用区块哈希获取区块交易信息
	/* count, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}
	for i := uint(0); i < count; i++ {
		tx, err := client.TransactionInBlock(context.Background(), block.Hash(), i)
		if err != nil {
			log.Fatal(err)
		}
		if tx.Hash().Hex() != "0xb175a8c8ad62a67032742d84cc11b39c20043c9e6123790be39661c2983d7cea" {
			continue
		}
		fmt.Println("transaction hex: ", tx.Hash().Hex())

		// 获取交易发送者地址
		signer := types.NewPragueSigner(chainId)
		from, err := types.Sender(signer, tx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("from: ", from.Hex()) // 0xYourSenderAddress
		time.Sleep(100 * time.Millisecond)
		receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			log.Fatal(err)
			log.Printf("交易%s获取收据失败: %v", tx.Hash().Hex(), err)
			continue
		}
		fmt.Println("receipt status: ", receipt.Status) // 1
	}*/

	// 使用区块号获取区块交易收据信息
	/* receiptByHash, err := client.BlockReceipts(context.Background(), rpc.BlockNumberOrHashWithNumber(rpc.BlockNumber(blockNumber.Int64())))
	fmt.Println("receipts len: ", len(receiptByHash))
	if err != nil {
		log.Fatal(err)
	}

	for _, receipt := range receiptByHash {
		fmt.Println(receipt.Status)                // 1
		fmt.Println(receipt.Logs)                  // []
		fmt.Println(receipt.TxHash.Hex())          // 0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5
		fmt.Println(receipt.TransactionIndex)      // 0
		fmt.Println(receipt.ContractAddress.Hex()) // 0x0000000000000000000000000000000000000000
		break
	} */

	/* privateKey, err := crypto.HexToECDSA(os.Getenv("PRIVATE_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	privateKeyBytes := crypto.FromECDSA(privateKey)
	fmt.Println("Private Key:", hexutil.Encode(privateKeyBytes)[2:])

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	fmt.Println("Public Key:", hexutil.Encode(publicKeyBytes))

	from := crypto.PubkeyToAddress(*publicKeyECDSA) */
	// fmt.Println("Address:", from)

	// hash := sha3.NewLegacyKeccak256()
	// fmt.Println("publicKeyBytes[1:]: ", hexutil.Encode(publicKeyBytes[1:]))
	// fmt.Println("publicKeyBytes encode: ", hexutil.Encode(publicKeyBytes)[4:])
	// hash.Write(publicKeyBytes[1:])
	// fmt.Println("full:", hexutil.Encode(hash.Sum(nil)[:]))
	// fmt.Println("Address:", hexutil.Encode(hash.Sum(nil)[12:]))

	// 以太币转账
	/* nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		fmt.Println("获取账户nonce失败: ", err)
		return
	}
	value := big.NewInt(1000000000000000) // in wei (0.001 eth)
	gasLimit := uint64(21000)             // in units
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Println("获取建议的 Gas Price失败: ", err)
		return
	}
	to := common.HexToAddress("0x13D823762349DB76B1E20ea609d9030c90408Abd")

	tx := types.NewTransaction(nonce, to, value, gasLimit, gasPrice, nil)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Println("获取链ID失败: ", err)
		return
	}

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

	shouldReturn := checkTx(client, signedTx)
	if shouldReturn {
		return
	} */

	privateKeyHex := os.Getenv("PRIVATE_KEY")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Println("私钥错误: ", err)
		return
	}

	transferERC20(client, privateKey)
	// queryERC20Balance(client, privateKey)

	// subscribeNewBlocks(client)
	// deployContract(client, privateKey)
	// deployContractRaw(client, privateKey)
	// queryEvent(client)
}

func checkTx(client *ethclient.Client, signedTx *types.Transaction) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("交易跟踪超时： %w", ctx.Err())
			return true
		case <-ticker.C:
			// 查询交易收据
			receipt, err := client.TransactionReceipt(context.Background(), signedTx.Hash())
			if err != nil {
				if errors.Is(err, ethereum.NotFound) {
					fmt.Println("交易尚未打包， 继续等待...")
					continue
				}
				fmt.Printf("获取交易收据失败: %v\n", err)
				break
			}
			if receipt.Status == types.ReceiptStatusSuccessful {
				fmt.Printf("交易成功！区块号: %d, 交易哈希: %s\n", receipt.BlockNumber.Uint64(), signedTx.Hash().Hex())
			} else {
				reason, err := GetRevertReason(context.Background(), client, signedTx.Hash())
				if err != nil {
					fmt.Printf("交易失败，且获取失败原因时出错: %v\n", err)
				} else {
					fmt.Printf("交易失败，失败原因: %s\n", reason)
				}
			}
			return true
		}
	}
	return false
}

func GetRevertReason(ctx context.Context, client *ethclient.Client, txHash common.Hash) (string, error) {
	// 1. 获取交易信息（1.16.3 中返回 (tx, isPending, err)）
	tx, isPending, err := client.TransactionByHash(ctx, txHash)
	if err != nil {
		return "", fmt.Errorf("获取交易失败: %w", err)
	}
	if isPending {
		return "", errors.New("交易处于 pending 状态，无法获取原因")
	}

	// 2. 确认交易已失败（Status=0）
	receipt, err := client.TransactionReceipt(ctx, txHash)
	if err != nil {
		return "", fmt.Errorf("获取收据失败: %w", err)
	}
	if receipt.Status == types.ReceiptStatusSuccessful {
		return "", errors.New("交易执行成功，无失败原因")
	}

	// 3. 获取发送者地址
	sender, err := GetTxSender(ctx, client, tx)
	if err != nil {
		return "", fmt.Errorf("获取发送者失败: %w", err)
	}

	// 4. 模拟交易执行，捕获错误信息
	callMsg := ethereum.CallMsg{
		From:     sender,
		To:       tx.To(),
		Gas:      tx.Gas(),
		GasPrice: tx.GasPrice(),
		Value:    tx.Value(),
		Data:     tx.Data(),
	}

	// 模拟执行（使用交易所在区块的前一个区块，避免状态不一致）
	blockNum := new(big.Int).Sub(receipt.BlockNumber, big.NewInt(1))
	_, err = client.CallContract(ctx, callMsg, blockNum)
	if err == nil {
		return "", errors.New("模拟执行无错误，但原交易失败")
	}

	// 5. 1.16.3 中 Revert 错误格式为 "execution reverted: [原因]"，需手动解析
	errStr := err.Error()
	if strings.HasPrefix(errStr, "execution reverted: ") {
		return strings.TrimPrefix(errStr, "execution reverted: "), nil
	}

	// 其他错误（如 OutOfGas、InvalidOpcode 等）
	return errStr, nil
}

func GetTxSender(ctx context.Context, client *ethclient.Client, tx *types.Transaction) (common.Address, error) {
	// 1. 获取链ID（用于创建签名器）
	chainID, err := client.NetworkID(ctx)
	if err != nil {
		return common.Address{}, fmt.Errorf("获取链ID失败: %w", err)
	}

	// 2. 创建签名器
	signer := types.NewLondonSigner(chainID)

	// 3. 恢复发送者地址
	sender, err := types.Sender(signer, tx)
	if err != nil {
		return common.Address{}, fmt.Errorf("恢复发送者失败: %w", err)
	}
	return sender, nil
}

// 代币转账
func transferERC20(client *ethclient.Client, privateKey *ecdsa.PrivateKey) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Println("无法断言类型: publicKey 不是 *ecdsa.PublicKey")
		return
	}
	from := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		fmt.Println("获取账户nonce失败: ", err)
		return
	}

	value := big.NewInt(0) // in wei (0 eth)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Println("获取建议的 Gas Price失败: ", err)
		return
	}
	to := common.HexToAddress("0xA843E7d8186DFD2E0647AEe3bE1A2F84AC009aAC")
	tokenAddress := common.HexToAddress("0xf0195cFFCC7f2AD251c3a2265ADAdDcA6D375964")

	transferFnSignature := []byte("transfer(address,uint256)")
	hash := crypto.Keccak256Hash(transferFnSignature)
	methodID := hash.Bytes()[:4]
	paddedAddress := common.LeftPadBytes(to.Bytes(), 32)
	amount := new(big.Int)
	amount.SetString("10000000000000000000", 10)
	paddedAmount := common.LeftPadBytes(amount.Bytes(), 32)

	var data []byte
	data = append(data, methodID...)
	data = append(data, paddedAddress...)
	data = append(data, paddedAmount...)

	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:  from,
		To:    &tokenAddress,
		Value: value,
		Data:  data,
	})
	if err != nil {
		fmt.Println("估算 Gas Limit 失败: ", err)
		return
	}
	fmt.Println("Estimated Gas Limit: ", gasLimit)

	tx := types.NewTransaction(nonce, tokenAddress, value, gasLimit, gasPrice, data)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Println("获取链ID失败: ", err)
		return
	}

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
	fmt.Println("交易已发送，交易哈希: ", signedTx.Hash().Hex())

	checkTx(client, signedTx)
}

// 查询代币余额
func queryERC20Balance(client *ethclient.Client, privateKey *ecdsa.PrivateKey) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Println("无法断言类型: publicKey 不是 *ecdsa.PublicKey")
		return
	}
	from := crypto.PubkeyToAddress(*publicKeyECDSA)

	tokenAddress := common.HexToAddress("0xf0195cFFCC7f2AD251c3a2265ADAdDcA6D375964")
	instance, err := token.NewToken(tokenAddress, client)
	if err != nil {
		fmt.Println("创建合约实例失败: ", err)
		return
	}

	// 查询余额
	balance, err := instance.BalanceOf(nil, from)
	if err != nil {
		fmt.Println("查询余额失败: ", err)
		return
	}
	fmt.Println("代币余额: ", balance.String())
}

// 订阅区块
func subscribeNewBlocks(client *ethclient.Client) {
	headers := make(chan *types.Header)
	sub, err := client.SubscribeNewHead(context.Background(), headers)
	if err != nil {
		fmt.Println("订阅新区块失败: ", err)
		return
	}
	defer sub.Unsubscribe()

	for {
		select {
		case err := <-sub.Err():
			fmt.Println("订阅错误: ", err)
			return
		case header := <-headers:
			fmt.Println("新块头: ", header.Hash().Hex())
			block, err := client.BlockByHash(context.Background(), header.Hash())
			if err != nil {
				fmt.Println("获取区块失败: ", err)
				continue
			}
			fmt.Println("区块号: ", block.Number().Uint64())
			fmt.Println("区块时间: ", block.Time())
			fmt.Println("nonce: ", block.Nonce())
			fmt.Println("Hash: ", block.Hash().Hex())
			fmt.Println("难度： ", block.Difficulty().Uint64())
		}
	}

}

// 部署合约
func deployContract(client *ethclient.Client, privateKey *ecdsa.PrivateKey) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Println("无法断言类型: publicKey 不是 *ecdsa.PublicKey")
		return
	}
	from := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		fmt.Println("获取账户nonce失败: ", err)
		return
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Println("获取建议的 Gas Price失败: ", err)
		return
	}

	parsed, err := abi.JSON(strings.NewReader(token.TokenABI))
	if err != nil {
		fmt.Println("解析 ABI 失败:", err)
		return
	}
	ctorArgs, err := parsed.Pack("", "MyERC20", "MET", big.NewInt(1000))
	if err != nil {
		fmt.Println("打包 constructor 参数失败:", err)
		return
	}

	deployData := append(common.FromHex(token.TokenBin), ctorArgs...)

	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:  from,
		Value: big.NewInt(0),
		Data:  deployData,
	})
	if err != nil {
		fmt.Println("估算 Gas Limit 失败: ", err)
		return
	}
	fmt.Println("Estimated Gas Limit: ", gasLimit)

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Println("获取链ID失败: ", err)
		return
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		fmt.Println("创建交易签名器失败: ", err)
		return
	}

	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)       // in wei
	auth.GasLimit = uint64(gasLimit) // in units
	auth.GasPrice = gasPrice

	address, tx, instance, err := token.DeployToken(auth, client, "MyERC20", "MET", big.NewInt(1000))
	if err != nil {
		fmt.Println("部署合约失败: ", err)
		return
	}
	fmt.Println("合约地址: ", address.Hex())
	fmt.Println("交易哈希: ", tx.Hash().Hex())

	_ = instance
}

// 使用合约字节码部署合约
func deployContractRaw(client *ethclient.Client, privateKey *ecdsa.PrivateKey) {
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Println("无法断言类型: publicKey 不是 *ecdsa.PublicKey")
		return
	}
	from := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		fmt.Println("获取账户nonce失败: ", err)
		return
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Println("获取建议的 Gas Price失败: ", err)
		return
	}
	fmt.Println("suggested Gas Price: ", gasPrice)

	contractBytecode := "6080604052601260025f6101000a81548160ff021916908360ff16021790555034801561002a575f5ffd5b5060405161194a38038061194a833981810160405281019061004c9190610392565b825f908161005a9190610621565b50816001908161006a9190610621565b503360045f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505f81116100ed576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016100e490610770565b60405180910390fd5b5f60025f9054906101000a900460ff1660ff16600a61010c91906108ea565b826101179190610934565b90508060055f60045f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508060038190555060045f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff165f73ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef836040516102019190610984565b60405180910390a35050505061099d565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6102718261022b565b810181811067ffffffffffffffff821117156102905761028f61023b565b5b80604052505050565b5f6102a2610212565b90506102ae8282610268565b919050565b5f67ffffffffffffffff8211156102cd576102cc61023b565b5b6102d68261022b565b9050602081019050919050565b8281835e5f83830152505050565b5f6103036102fe846102b3565b610299565b90508281526020810184848401111561031f5761031e610227565b5b61032a8482856102e3565b509392505050565b5f82601f83011261034657610345610223565b5b81516103568482602086016102f1565b91505092915050565b5f819050919050565b6103718161035f565b811461037b575f5ffd5b50565b5f8151905061038c81610368565b92915050565b5f5f5f606084860312156103a9576103a861021b565b5b5f84015167ffffffffffffffff8111156103c6576103c561021f565b5b6103d286828701610332565b935050602084015167ffffffffffffffff8111156103f3576103f261021f565b5b6103ff86828701610332565b92505060406104108682870161037e565b9150509250925092565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061046857607f821691505b60208210810361047b5761047a610424565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026104dd7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff826104a2565b6104e786836104a2565b95508019841693508086168417925050509392505050565b5f819050919050565b5f61052261051d6105188461035f565b6104ff565b61035f565b9050919050565b5f819050919050565b61053b83610508565b61054f61054782610529565b8484546104ae565b825550505050565b5f5f905090565b610566610557565b610571818484610532565b505050565b5b81811015610594576105895f8261055e565b600181019050610577565b5050565b601f8211156105d9576105aa81610481565b6105b384610493565b810160208510156105c2578190505b6105d66105ce85610493565b830182610576565b50505b505050565b5f82821c905092915050565b5f6105f95f19846008026105de565b1980831691505092915050565b5f61061183836105ea565b9150826002028217905092915050565b61062a8261041a565b67ffffffffffffffff8111156106435761064261023b565b5b61064d8254610451565b610658828285610598565b5f60209050601f831160018114610689575f8415610677578287015190505b6106818582610606565b8655506106e8565b601f19841661069786610481565b5f5b828110156106be57848901518255600182019150602085019450602081019050610699565b868310156106db57848901516106d7601f8916826105ea565b8355505b6001600288020188555050505b505050505050565b5f82825260208201905092915050565b7f696e697469616c537570706c79546f6b656e73206d75737420626520677265615f8201527f746572207468616e207a65726f00000000000000000000000000000000000000602082015250565b5f61075a602d836106f0565b915061076582610700565b604082019050919050565b5f6020820190508181035f8301526107878161074e565b9050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f8160011c9050919050565b5f5f8291508390505b6001851115610810578086048111156107ec576107eb61078e565b5b60018516156107fb5780820291505b8081029050610809856107bb565b94506107d0565b94509492505050565b5f8261082857600190506108e3565b81610835575f90506108e3565b816001811461084b576002811461085557610884565b60019150506108e3565b60ff8411156108675761086661078e565b5b8360020a91508482111561087e5761087d61078e565b5b506108e3565b5060208310610133831016604e8410600b84101617156108b95782820a9050838111156108b4576108b361078e565b5b6108e3565b6108c684848460016107c7565b925090508184048111156108dd576108dc61078e565b5b81810290505b9392505050565b5f6108f48261035f565b91506108ff8361035f565b925061092c7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8484610819565b905092915050565b5f61093e8261035f565b91506109498361035f565b92508282026109578161035f565b9150828204841483151761096e5761096d61078e565b5b5092915050565b61097e8161035f565b82525050565b5f6020820190506109975f830184610975565b92915050565b610fa0806109aa5f395ff3fe608060405234801561000f575f5ffd5b506004361061009c575f3560e01c806340c10f191161006457806340c10f191461015a57806370a082311461018a5780638da5cb5b146101ba57806395d89b41146101d8578063a9059cbb146101f65761009c565b806306fdde03146100a0578063095ea7b3146100be57806318160ddd146100ee57806323b872dd1461010c578063313ce5671461013c575b5f5ffd5b6100a8610226565b6040516100b59190610bbc565b60405180910390f35b6100d860048036038101906100d39190610c6d565b6102b1565b6040516100e59190610cc5565b60405180910390f35b6100f661040e565b6040516101039190610ced565b60405180910390f35b61012660048036038101906101219190610d06565b610414565b6040516101339190610cc5565b60405180910390f35b6101446105de565b6040516101519190610d71565b60405180910390f35b610174600480360381019061016f9190610c6d565b6105f0565b6040516101819190610cc5565b60405180910390f35b6101a4600480360381019061019f9190610d8a565b6107ca565b6040516101b19190610ced565b60405180910390f35b6101c2610810565b6040516101cf9190610dc4565b60405180910390f35b6101e0610835565b6040516101ed9190610bbc565b60405180910390f35b610210600480360381019061020b9190610c6d565b6108c1565b60405161021d9190610cc5565b60405180910390f35b5f805461023290610e0a565b80601f016020809104026020016040519081016040528092919081815260200182805461025e90610e0a565b80156102a95780601f10610280576101008083540402835291602001916102a9565b820191905f5260205f20905b81548152906001019060200180831161028c57829003601f168201915b505050505081565b5f5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361032257826040517f4e15efda0000000000000000000000000000000000000000000000000000000081526004016103199190610dc4565b60405180910390fd5b8160065f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508273ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516103fc9190610ced565b60405180910390a36001905092915050565b60035481565b5f5f60065f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050828110156104da573381846040517f192b9e4e0000000000000000000000000000000000000000000000000000000081526004016104d193929190610e3a565b60405180910390fd5b82816104e69190610e9c565b60065f8773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055503373ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925856040516105bf9190610ced565b60405180910390a36105d28585856108d7565b60019150509392505050565b60025f9054906101000a900460ff1681565b5f60045f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610680576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161067790610f19565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16036106f057826040517f9cfea5830000000000000000000000000000000000000000000000000000000081526004016106e79190610dc4565b60405180910390fd5b8160035f8282546107019190610f37565b925050819055508160055f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8282546107549190610f37565b925050819055508273ffffffffffffffffffffffffffffffffffffffff165f73ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef846040516107b89190610ced565b60405180910390a36001905092915050565b5f60055f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b60045f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6001805461084290610e0a565b80601f016020809104026020016040519081016040528092919081815260200182805461086e90610e0a565b80156108b95780601f10610890576101008083540402835291602001916108b9565b820191905f5260205f20905b81548152906001019060200180831161089c57829003601f168201915b505050505081565b5f6108cd3384846108d7565b6001905092915050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361094757826040517f4c14f64c00000000000000000000000000000000000000000000000000000000815260040161093e9190610dc4565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff16036109b757816040517f9cfea5830000000000000000000000000000000000000000000000000000000081526004016109ae9190610dc4565b60405180910390fd5b5f60055f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905081811015610a41578381836040517fdb42144d000000000000000000000000000000000000000000000000000000008152600401610a3893929190610e3a565b60405180910390fd5b8181610a4d9190610e9c565b60055f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508160055f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f828254610ada9190610f37565b925050819055508273ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef84604051610b3e9190610ced565b60405180910390a350505050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f610b8e82610b4c565b610b988185610b56565b9350610ba8818560208601610b66565b610bb181610b74565b840191505092915050565b5f6020820190508181035f830152610bd48184610b84565b905092915050565b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610c0982610be0565b9050919050565b610c1981610bff565b8114610c23575f5ffd5b50565b5f81359050610c3481610c10565b92915050565b5f819050919050565b610c4c81610c3a565b8114610c56575f5ffd5b50565b5f81359050610c6781610c43565b92915050565b5f5f60408385031215610c8357610c82610bdc565b5b5f610c9085828601610c26565b9250506020610ca185828601610c59565b9150509250929050565b5f8115159050919050565b610cbf81610cab565b82525050565b5f602082019050610cd85f830184610cb6565b92915050565b610ce781610c3a565b82525050565b5f602082019050610d005f830184610cde565b92915050565b5f5f5f60608486031215610d1d57610d1c610bdc565b5b5f610d2a86828701610c26565b9350506020610d3b86828701610c26565b9250506040610d4c86828701610c59565b9150509250925092565b5f60ff82169050919050565b610d6b81610d56565b82525050565b5f602082019050610d845f830184610d62565b92915050565b5f60208284031215610d9f57610d9e610bdc565b5b5f610dac84828501610c26565b91505092915050565b610dbe81610bff565b82525050565b5f602082019050610dd75f830184610db5565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680610e2157607f821691505b602082108103610e3457610e33610ddd565b5b50919050565b5f606082019050610e4d5f830186610db5565b610e5a6020830185610cde565b610e676040830184610cde565b949350505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f610ea682610c3a565b9150610eb183610c3a565b9250828203905081811115610ec957610ec8610e6f565b5b92915050565b7f6f6e6c79206f776e65722063616e2063616c6c000000000000000000000000005f82015250565b5f610f03601383610b56565b9150610f0e82610ecf565b602082019050919050565b5f6020820190508181035f830152610f3081610ef7565b9050919050565b5f610f4182610c3a565b9150610f4c83610c3a565b9250828201905080821115610f6457610f63610e6f565b5b9291505056fea2646970667358221220225067999d1891714bf1a44c3334ba4ff6cc47d0a4d6b1fcfd864eae6909fd6864736f6c634300081e0033"
	contractData, err := hex.DecodeString(contractBytecode)
	if err != nil {
		fmt.Println("解码合约字节码失败: ", err)
		return
	}

	// 构造 constructor 参数
	args := abi.Arguments{
		{Type: abi.Type{T: abi.StringTy}},          // string
		{Type: abi.Type{T: abi.StringTy}},          // string
		{Type: abi.Type{T: abi.UintTy, Size: 256}}, // uint256
	}

	packed, err := args.Pack("MyERC20", "MET", big.NewInt(1000))
	if err != nil {
		panic(err)
	}
	contractData = append(contractData, packed...)

	msg := ethereum.CallMsg{From: from, Value: big.NewInt(0), Data: contractData}
	ret, err := client.CallContract(context.Background(), msg, nil)
	if err != nil {
		fmt.Println("CallContract err:", err)
		return
	} /* else if len(ret) > 0 {
			if len(ret) >= 68 {
				fmt.Println("deploy revert reason:", string(ret[68:]))
				return
			} else {
				fmt.Printf("deploy reverted, returndata: %x\n", ret)
				return
	        emit AuctionImplementationUpgraded(implementationVersion, oldImplementation, newImplementation);
			}
		} */
	_ = ret

	tx := types.NewContractCreation(nonce, big.NewInt(0), 3000000, gasPrice, contractData)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Println("获取链ID失败: ", err)
		return
	}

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

	fmt.Println("交易已发送，交易哈希: ", signedTx.Hash().Hex())

	checkTx(client, signedTx)
}

func queryEvent(client *ethclient.Client) {
	contractAddress := common.HexToAddress("0xd7b2114796A7469cE66e9dfe6D6181Fd38DE26e8")
	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(9198816),
		ToBlock:   big.NewInt(9198825),
		Addresses: []common.Address{contractAddress},
	}
	logs, err := client.FilterLogs(context.Background(), query)
	if err != nil {
		fmt.Println("FilterLogs err:", err)
		return
	}

	contractAbi, err := abi.JSON(strings.NewReader(token.TokenABI))
	if err != nil {
		fmt.Println("解析 ABI 失败:", err)
		return
	}

	for _, vLog := range logs {
		if len(vLog.Topics) == 0 || vLog.Topics[0] != contractAbi.Events["Transfer"].ID {
			continue
		}
		fmt.Printf("Log Block Number: %d\n", vLog.BlockNumber)
		fmt.Printf("Log Index: %d\n", vLog.Index)
		fmt.Printf("Log Tx Hash: %s\n", vLog.TxHash.Hex())

		// 解析indexed参数
		var from, to common.Address
		if len(vLog.Topics) > 1 {
			from = common.HexToAddress(vLog.Topics[1].Hex())
		}
		if len(vLog.Topics) > 2 {
			to = common.HexToAddress(vLog.Topics[2].Hex())
		}

		// 解析非indexed参数, data只能获取非indexed参数
		var event struct {
			Value *big.Int
		}
		err := contractAbi.UnpackIntoInterface(&event, "Transfer", vLog.Data)
		if err != nil {
			fmt.Println("解析非indexed参数失败:", err)
			continue
		}
		fmt.Printf("From: %s\n", from.Hex())
		fmt.Printf("To: %s\n", to.Hex())
		fmt.Printf("Value: %s\n", event.Value.String())
		fmt.Println("-------------------------------")
		fmt.Println("topic0: ", vLog.Topics[0].Hex())
		fmt.Println("topic len: ", len(vLog.Topics))
	}

	eventSignature := []byte("Transfer(address,address,uint256)")
	hash := crypto.Keccak256Hash(eventSignature)
	fmt.Println("signature topics=", hash.Hex())
}
