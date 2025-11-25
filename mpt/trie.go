package mpt

import (
	"encoding/hex"
	"fmt"
)

// Trie represents a Merkle Patricia Trie
type Trie struct {
	Root Node
}

// NewTrie creates a new empty trie
func NewTrie() *Trie {
	return &Trie{
		Root: &Empty{},
	}
}

// Insert adds or updates a key-value pair in the trie
func (t *Trie) Insert(key, value []byte) error {
	keyNibbles := bytesToNibbles(key)
	t.Root = t.insert(t.Root, keyNibbles, value)
	return nil
}

// Get retrieves a value by key
func (t *Trie) Get(key []byte) ([]byte, bool) {
	keyNibbles := bytesToNibbles(key)
	return t.get(t.Root, keyNibbles)
}

// Delete removes a key-value pair from the trie
func (t *Trie) Delete(key []byte) error {
	keyNibbles := bytesToNibbles(key)
	t.Root = t.delete(t.Root, keyNibbles)
	return nil
}

// Hash returns the root hash of the trie
func (t *Trie) Hash() []byte {
	return t.Root.Hash()
}

// insert is the recursive insertion function
func (t *Trie) insert(node Node, key []byte, value []byte) Node {
	switch n := node.(type) {
	case *Empty:
		// Empty node: create a new leaf
		return &Leaf{
			Path:  key,
			Value: value,
		}

	case *Leaf:
		// Leaf node: find common prefix and split
		return t.insertIntoLeaf(n, key, value)

	case *Extension:
		// Extension node: check if path matches
		commonLen := commonPrefixLength(n.Path, key)
		
		if commonLen == len(n.Path) {
			// Path fully matches, continue to next node
			n.Next = t.insert(n.Next, key[commonLen:], value)
			return n
		} else if commonLen > 0 {
			// Partial match: split extension
			return t.splitExtension(n, commonLen, key, value)
		} else {
			// No match: convert to branch
			return t.convertExtensionToBranch(n, key, value)
		}

	case *Branch:
		// Branch node: route to appropriate child
		if len(key) == 0 {
			// Key exhausted: store value in branch
			n.Value = value
			return n
		}
		
		firstNibble := key[0]
		if n.Children[firstNibble] == nil {
			n.Children[firstNibble] = &Empty{}
		}
		n.Children[firstNibble] = t.insert(n.Children[firstNibble], key[1:], value)
		return n
	}

	return node
}

// insertIntoLeaf handles insertion when current node is a leaf
func (t *Trie) insertIntoLeaf(leaf *Leaf, key []byte, value []byte) Node {
	commonLen := commonPrefixLength(leaf.Path, key)
	
	if commonLen == len(leaf.Path) && commonLen == len(key) {
		// Exact match: update value
		leaf.Value = value
		return leaf
	}
	
	if commonLen > 0 {
		// Partial match: create branch with common prefix
		branch := &Branch{}
		
		if commonLen == len(leaf.Path) {
			// Leaf path exhausted: store value in branch
			branch.Value = leaf.Value
		} else {
			// Create leaf for remaining path
			remainingPath := leaf.Path[commonLen:]
			branch.Children[remainingPath[0]] = &Leaf{
				Path:  remainingPath[1:],
				Value: leaf.Value,
			}
		}
		
		if commonLen == len(key) {
			// New key exhausted: store value in branch
			branch.Value = value
		} else {
			// Create leaf for remaining new key
			remainingKey := key[commonLen:]
			if branch.Children[remainingKey[0]] == nil {
				branch.Children[remainingKey[0]] = &Empty{}
			}
			branch.Children[remainingKey[0]] = t.insert(
				branch.Children[remainingKey[0]],
				remainingKey[1:],
				value,
			)
		}
		
		// Wrap in extension if there's a common prefix
		if commonLen > 0 {
			return &Extension{
				Path: key[:commonLen],
				Next: branch,
			}
		}
		
		return branch
	}
	
	// No common prefix: create branch
	branch := &Branch{}
	branch.Children[leaf.Path[0]] = &Leaf{
		Path:  leaf.Path[1:],
		Value: leaf.Value,
	}
	branch.Children[key[0]] = &Leaf{
		Path:  key[1:],
		Value: value,
	}
	return branch
}

// splitExtension splits an extension node when there's a partial path match
func (t *Trie) splitExtension(ext *Extension, commonLen int, key []byte, value []byte) Node {
	// Create new extension with common prefix
	newExt := &Extension{
		Path: ext.Path[:commonLen],
	}
	
	// Create branch for the split point
	branch := &Branch{}
	
	// Handle original extension's remaining path
	if commonLen < len(ext.Path) {
		remainingPath := ext.Path[commonLen:]
		branch.Children[remainingPath[0]] = &Extension{
			Path: remainingPath[1:],
			Next: ext.Next,
		}
	} else {
		// Path exhausted, next node becomes child
		// This is a simplification - in reality we'd need to handle this more carefully
		if ext.Next != nil {
			// Convert next node appropriately
			branch = t.insertIntoBranch(branch, ext.Next, []byte{})
		}
	}
	
	// Handle new key's remaining path
	if commonLen < len(key) {
		remainingKey := key[commonLen:]
		if branch.Children[remainingKey[0]] == nil {
			branch.Children[remainingKey[0]] = &Empty{}
		}
		branch.Children[remainingKey[0]] = t.insert(
			branch.Children[remainingKey[0]],
			remainingKey[1:],
			value,
		)
	} else {
		// Key exhausted at branch
		branch.Value = value
	}
	
	newExt.Next = branch
	return newExt
}

// convertExtensionToBranch converts extension to branch when paths diverge
func (t *Trie) convertExtensionToBranch(ext *Extension, key []byte, value []byte) Node {
	branch := &Branch{}
	
	// Add original extension path
	if len(ext.Path) > 0 {
		if len(ext.Path) == 1 {
			branch.Children[ext.Path[0]] = ext.Next
		} else {
			branch.Children[ext.Path[0]] = &Extension{
				Path: ext.Path[1:],
				Next: ext.Next,
			}
		}
	}
	
	// Add new key
	if len(key) > 0 {
		if branch.Children[key[0]] == nil {
			branch.Children[key[0]] = &Empty{}
		}
		branch.Children[key[0]] = t.insert(branch.Children[key[0]], key[1:], value)
	} else {
		branch.Value = value
	}
	
	return branch
}

// insertIntoBranch is a helper to insert a node into a branch
func (t *Trie) insertIntoBranch(branch *Branch, node Node, path []byte) *Branch {
	if len(path) == 0 {
		// This shouldn't happen in normal flow
		return branch
	}
	
	if branch.Children[path[0]] == nil {
		branch.Children[path[0]] = &Empty{}
	}
	
	if len(path) == 1 {
		branch.Children[path[0]] = node
	} else {
		branch.Children[path[0]] = &Extension{
			Path: path[1:],
			Next: node,
		}
	}
	
	return branch
}

// get retrieves a value from the trie
func (t *Trie) get(node Node, key []byte) ([]byte, bool) {
	switch n := node.(type) {
	case *Empty:
		return nil, false

	case *Leaf:
		if nibblesEqual(n.Path, key) {
			return n.Value, true
		}
		return nil, false

	case *Extension:
		if !hasPrefix(key, n.Path) {
			return nil, false
		}
		return t.get(n.Next, key[len(n.Path):])

	case *Branch:
		if len(key) == 0 {
			return n.Value, len(n.Value) > 0
		}
		
		firstNibble := key[0]
		if n.Children[firstNibble] == nil {
			return nil, false
		}
		return t.get(n.Children[firstNibble], key[1:])
	}

	return nil, false
}

// delete removes a key from the trie
func (t *Trie) delete(node Node, key []byte) Node {
	switch n := node.(type) {
	case *Empty:
		return n

	case *Leaf:
		if nibblesEqual(n.Path, key) {
			return &Empty{}
		}
		return n

	case *Extension:
		if !hasPrefix(key, n.Path) {
			return n
		}
		newNext := t.delete(n.Next, key[len(n.Path):])
		if newNext.Type() == EmptyNode {
			return &Empty{}
		}
		n.Next = newNext
		return n

	case *Branch:
		if len(key) == 0 {
			n.Value = nil
		} else {
			firstNibble := key[0]
			if n.Children[firstNibble] != nil {
				n.Children[firstNibble] = t.delete(n.Children[firstNibble], key[1:])
			}
		}
		
		// Check if branch can be simplified
		nonNilChildren := 0
		lastChildIndex := -1
		for i := 0; i < 16; i++ {
			if n.Children[i] != nil {
				nonNilChildren++
				lastChildIndex = i
			}
		}
		
		if nonNilChildren == 0 && len(n.Value) == 0 {
			return &Empty{}
		}
		
		if nonNilChildren == 1 && len(n.Value) == 0 {
			// Can convert to extension
			child := n.Children[lastChildIndex]
			if child.Type() == LeafNode {
				leaf := child.(*Leaf)
				return &Leaf{
					Path:  append([]byte{byte(lastChildIndex)}, leaf.Path...),
					Value: leaf.Value,
				}
			} else if child.Type() == ExtensionNode {
				ext := child.(*Extension)
				return &Extension{
					Path: append([]byte{byte(lastChildIndex)}, ext.Path...),
					Next: ext.Next,
				}
			}
		}
		
		return n
	}

	return node
}

// Helper functions

// bytesToNibbles converts bytes to nibbles (half-bytes)
// Each byte becomes two nibbles
func bytesToNibbles(bytes []byte) []byte {
	nibbles := make([]byte, len(bytes)*2)
	for i, b := range bytes {
		nibbles[i*2] = (b >> 4) & 0x0F
		nibbles[i*2+1] = b & 0x0F
	}
	return nibbles
}

// nibblesToBytes converts nibbles back to bytes
func nibblesToBytes(nibbles []byte) []byte {
	if len(nibbles)%2 != 0 {
		// Pad with 0 if odd number of nibbles
		nibbles = append([]byte{0}, nibbles...)
	}
	bytes := make([]byte, len(nibbles)/2)
	for i := 0; i < len(bytes); i++ {
		bytes[i] = (nibbles[i*2] << 4) | nibbles[i*2+1]
	}
	return bytes
}

// commonPrefixLength returns the length of common prefix between two nibble arrays
func commonPrefixLength(a, b []byte) int {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	
	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	
	return minLen
}

// hasPrefix checks if key has the given prefix
func hasPrefix(key, prefix []byte) bool {
	if len(prefix) > len(key) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if key[i] != prefix[i] {
			return false
		}
	}
	return true
}

// nibblesEqual checks if two nibble arrays are equal
func nibblesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// PrintTree prints the trie structure (for debugging)
func (t *Trie) PrintTree() {
	fmt.Println("=== Trie Structure ===")
	t.printNode(t.Root, "", true)
}

func (t *Trie) printNode(node Node, prefix string, isLast bool) {
	marker := "├── "
	if isLast {
		marker = "└── "
	}
	
	fmt.Printf("%s%s%s\n", prefix, marker, node.String())
	
	switch n := node.(type) {
	case *Extension:
		childPrefix := prefix
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}
		t.printNode(n.Next, childPrefix, true)
		
	case *Branch:
		childPrefix := prefix
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}
		
		children := []Node{}
		for i := 0; i < 16; i++ {
			if n.Children[i] != nil {
				children = append(children, n.Children[i])
			}
		}
		
		for i, child := range children {
			isLastChild := i == len(children)-1 && len(n.Value) == 0
			t.printNode(child, childPrefix, isLastChild)
		}
		
		if len(n.Value) > 0 {
			fmt.Printf("%s└── Value: %s\n", childPrefix, hex.EncodeToString(n.Value))
		}
	}
}

