package examples

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/learn/geth/concepts/mpt"
)

// AccountState represents an Ethereum account state
// This is a simplified version of what Ethereum stores in its state trie
type AccountState struct {
	Nonce    uint64 `json:"nonce"`    // Transaction count
	Balance  string `json:"balance"`  // Account balance in wei
	CodeHash string `json:"codeHash"` // Hash of contract code (if contract)
	Storage  string `json:"storage"`  // Storage root hash
}

// AccountStateTrie demonstrates how Ethereum uses MPT to store account states
// In Ethereum, the state trie maps account addresses (20 bytes) to account states
func AccountStateTrie() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("EXAMPLE 1: Ethereum Account State Trie")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("\nThis demonstrates how Ethereum stores account states in a Merkle Patricia Trie.")
	fmt.Println("Each account address (20 bytes) maps to its state (nonce, balance, etc.)\n")

	// Create a new trie
	trie := mpt.NewTrie()

	// Simulate Ethereum account addresses (20 bytes = 40 hex chars)
	// In reality, these would be actual Ethereum addresses
	accounts := map[string]AccountState{
		"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb": {
			Nonce:   5,
			Balance: "1000000000000000000", // 1 ETH in wei
			CodeHash: "0x0000000000000000000000000000000000000000000000000000000000000000",
			Storage:  "0x0000000000000000000000000000000000000000000000000000000000000000",
		},
		"0x8ba1f109551bD432803012645Hac136c22C92900": {
			Nonce:   12,
			Balance: "5000000000000000000", // 5 ETH
			CodeHash: "0x0000000000000000000000000000000000000000000000000000000000000000",
			Storage:  "0x0000000000000000000000000000000000000000000000000000000000000000",
		},
		"0x1234567890123456789012345678901234567890": {
			Nonce:   0,
			Balance: "250000000000000000", // 0.25 ETH
			CodeHash: "0xabc123def456...", // Contract account
			Storage:  "0xdef789abc123...",
		},
	}

	// Insert accounts into the trie
	fmt.Println("Inserting accounts into the trie:")
	for addr, state := range accounts {
		// Convert address from hex string to bytes (remove 0x prefix)
		addrBytes, err := hex.DecodeString(addr[2:])
		if err != nil {
			fmt.Printf("Error decoding address %s: %v\n", addr, err)
			continue
		}

		// Serialize account state to JSON (in Ethereum, this would be RLP encoded)
		stateJSON, err := json.Marshal(state)
		if err != nil {
			fmt.Printf("Error marshaling state: %v\n", err)
			continue
		}

		trie.Insert(addrBytes, stateJSON)
		fmt.Printf("  ✓ Inserted account: %s\n", addr)
		fmt.Printf("    Nonce: %d, Balance: %s wei\n", state.Nonce, state.Balance)
	}

	// Display trie structure
	fmt.Println("\n" + strings.Repeat("-", 80))
	fmt.Println("Trie Structure:")
	fmt.Println(strings.Repeat("-", 80))
	trie.PrintTree()

	// Retrieve accounts
	fmt.Println("\n" + strings.Repeat("-", 80))
	fmt.Println("Retrieving accounts:")
	fmt.Println(strings.Repeat("-", 80))
	for addr := range accounts {
		addrBytes, _ := hex.DecodeString(addr[2:])
		value, found := trie.Get(addrBytes)
		if found {
			var state AccountState
			json.Unmarshal(value, &state)
			fmt.Printf("  ✓ Found account: %s\n", addr)
			fmt.Printf("    Nonce: %d, Balance: %s wei\n", state.Nonce, state.Balance)
		} else {
			fmt.Printf("  ✗ Account not found: %s\n", addr)
		}
	}

	// Show root hash (Merkle root)
	fmt.Println("\n" + strings.Repeat("-", 80))
	fmt.Println("Merkle Root Hash:")
	fmt.Println(strings.Repeat("-", 80))
	rootHash := trie.Hash()
	fmt.Printf("Root Hash: %s\n", hex.EncodeToString(rootHash))
	fmt.Println("\nThis hash represents the entire state of all accounts.")
	fmt.Println("Any change to any account will result in a different root hash.")
	fmt.Println("This enables efficient state verification and synchronization.")
}

