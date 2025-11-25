package examples

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/learn/geth/concepts/mpt"
)

// MerkleProof demonstrates how Merkle proofs work with MPT
// A Merkle proof allows you to verify that a value exists in the trie
// without needing the entire trie structure
func MerkleProof() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("EXAMPLE 3: Merkle Proofs and Verification")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("\nMerkle proofs allow verification of data integrity and existence")
	fmt.Println("without requiring the entire trie. This is crucial for blockchain scalability.\n")

	// Create two identical tries
	trie1 := mpt.NewTrie()
	trie2 := mpt.NewTrie()

	// Insert the same data into both tries
	data := map[string]string{
		"alice":   "100 tokens",
		"bob":     "50 tokens",
		"charlie": "200 tokens",
		"david":   "75 tokens",
	}

	fmt.Println("Step 1: Inserting identical data into two separate tries")
	fmt.Println(strings.Repeat("-", 80))
	for key, value := range data {
		trie1.Insert([]byte(key), []byte(value))
		trie2.Insert([]byte(key), []byte(value))
		fmt.Printf("  Inserted: %s -> %s\n", key, value)
	}

	// Compare root hashes
	fmt.Println("\nStep 2: Comparing root hashes")
	fmt.Println(strings.Repeat("-", 80))
	hash1 := trie1.Hash()
	hash2 := trie2.Hash()
	fmt.Printf("Trie 1 Root Hash: %s\n", hex.EncodeToString(hash1))
	fmt.Printf("Trie 2 Root Hash: %s\n", hex.EncodeToString(hash2))
	
	if hex.EncodeToString(hash1) == hex.EncodeToString(hash2) {
		fmt.Println("  ✓ Root hashes match! Both tries have identical state.")
	} else {
		fmt.Println("  ✗ Root hashes differ!")
	}

	// Modify one trie
	fmt.Println("\nStep 3: Modifying one trie")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  Updating 'alice' balance in Trie 1 from '100 tokens' to '150 tokens'")
	trie1.Insert([]byte("alice"), []byte("150 tokens"))
	
	hash1 = trie1.Hash()
	hash2 = trie2.Hash()
	fmt.Printf("Trie 1 Root Hash (after update): %s\n", hex.EncodeToString(hash1))
	fmt.Printf("Trie 2 Root Hash (unchanged):   %s\n", hex.EncodeToString(hash2))
	
	if hex.EncodeToString(hash1) != hex.EncodeToString(hash2) {
		fmt.Println("  ✓ Root hashes differ! This proves the state has changed.")
		fmt.Println("  Even a single byte change results in a completely different root hash.")
	}

	// Demonstrate deterministic hashing
	fmt.Println("\nStep 4: Deterministic Hashing")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  Creating a third trie with the same data in different order...")
	trie3 := mpt.NewTrie()
	
	// Insert in different order
	trie3.Insert([]byte("david"), []byte("75 tokens"))
	trie3.Insert([]byte("charlie"), []byte("200 tokens"))
	trie3.Insert([]byte("bob"), []byte("50 tokens"))
	trie3.Insert([]byte("alice"), []byte("100 tokens"))
	
	hash3 := trie3.Hash()
	fmt.Printf("Trie 3 Root Hash (different insertion order): %s\n", hex.EncodeToString(hash3))
	fmt.Printf("Trie 2 Root Hash (original order):           %s\n", hex.EncodeToString(hash2))
	
	if hex.EncodeToString(hash3) == hex.EncodeToString(hash2) {
		fmt.Println("  ✓ Root hashes match! Insertion order doesn't matter.")
		fmt.Println("  The trie structure is deterministic based on the data, not the order.")
	}

	// Show how root hash represents entire state
	fmt.Println("\nStep 5: Root Hash as State Fingerprint")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  The root hash is a cryptographic fingerprint of the entire trie state.")
	fmt.Println("  Properties:")
	fmt.Println("    • Any change to any key-value pair changes the root hash")
	fmt.Println("    • Same data always produces the same root hash (deterministic)")
	fmt.Println("    • Different data produces different root hashes (collision-resistant)")
	fmt.Println("    • You can verify state integrity by comparing root hashes")
	fmt.Println("\n  This is why Ethereum stores only the root hash in block headers!")
	fmt.Println("  The entire state can be verified using just this single hash.")
}

