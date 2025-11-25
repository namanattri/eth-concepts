package examples

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/learn/geth/concepts/mpt"
)

// BasicOperations demonstrates fundamental MPT operations
func BasicOperations() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("EXAMPLE 2: Basic MPT Operations")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("\nThis demonstrates insert, get, and delete operations on a Merkle Patricia Trie.\n")

	trie := mpt.NewTrie()

	// Insert key-value pairs
	fmt.Println("Step 1: Inserting key-value pairs")
	fmt.Println(strings.Repeat("-", 80))
	
	kvPairs := map[string]string{
		"dog":   "woof",
		"cat":   "meow",
		"bird":  "tweet",
		"horse": "neigh",
		"cow":   "moo",
	}

	for key, value := range kvPairs {
		trie.Insert([]byte(key), []byte(value))
		fmt.Printf("  Inserted: %s -> %s\n", key, value)
	}

	// Show trie structure
	fmt.Println("\nStep 2: Trie Structure After Insertions")
	fmt.Println(strings.Repeat("-", 80))
	trie.PrintTree()

	// Retrieve values
	fmt.Println("\nStep 3: Retrieving values")
	fmt.Println(strings.Repeat("-", 80))
	for key := range kvPairs {
		value, found := trie.Get([]byte(key))
		if found {
			fmt.Printf("  ✓ Found: %s -> %s\n", key, string(value))
		} else {
			fmt.Printf("  ✗ Not found: %s\n", key)
		}
	}

	// Try to retrieve non-existent key
	fmt.Println("\nStep 4: Retrieving non-existent key")
	fmt.Println(strings.Repeat("-", 80))
	value, found := trie.Get([]byte("elephant"))
	if found {
		fmt.Printf("  Found: elephant -> %s\n", string(value))
	} else {
		fmt.Printf("  ✗ Key 'elephant' not found (as expected)\n")
	}

	// Update existing key
	fmt.Println("\nStep 5: Updating existing key")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  Updating 'dog' from 'woof' to 'bark'")
	trie.Insert([]byte("dog"), []byte("bark"))
	value, _ = trie.Get([]byte("dog"))
	fmt.Printf("  ✓ Updated: dog -> %s\n", string(value))

	// Delete a key
	fmt.Println("\nStep 6: Deleting a key")
	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("  Deleting 'bird'")
	trie.Delete([]byte("bird"))
	value, found = trie.Get([]byte("bird"))
	if found {
		fmt.Printf("  ✗ Still found: bird -> %s\n", string(value))
	} else {
		fmt.Printf("  ✓ Successfully deleted 'bird'\n")
	}

	// Show final trie structure
	fmt.Println("\nStep 7: Final Trie Structure")
	fmt.Println(strings.Repeat("-", 80))
	trie.PrintTree()

	// Show root hash
	fmt.Println("\nStep 8: Root Hash")
	fmt.Println(strings.Repeat("-", 80))
	rootHash := trie.Hash()
	fmt.Printf("Root Hash: %s\n", hex.EncodeToString(rootHash))
	fmt.Println("\nNotice how the root hash changes with each modification!")
}

