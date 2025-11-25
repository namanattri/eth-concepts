package mpt

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// NodeType represents the type of a trie node
type NodeType byte

const (
	EmptyNode NodeType = iota
	ExtensionNode
	BranchNode
	LeafNode
)

// Node represents a node in the Merkle Patricia Trie
type Node interface {
	Type() NodeType
	Hash() []byte
	String() string
}

// ExtensionNode represents a path segment that leads to another node
// It stores a shared prefix (nibbles) and a pointer to the next node
type Extension struct {
	Path []byte // nibbles (half-bytes) representing the shared path
	Next Node   // pointer to the next node
}

func (e *Extension) Type() NodeType {
	return ExtensionNode
}

func (e *Extension) Hash() []byte {
	return hashNode(e)
}

func (e *Extension) String() string {
	return fmt.Sprintf("Extension(path=%s, next=%s)", 
		nibblesToHex(e.Path), 
		hex.EncodeToString(e.Next.Hash())[:8])
}

// BranchNode represents a node with 16 children (one for each hex digit 0-f)
// and optionally a value
type Branch struct {
	Children [16]Node // 16 possible children for hex digits 0-f
	Value    []byte   // optional value stored at this branch
}

func (b *Branch) Type() NodeType {
	return BranchNode
}

func (b *Branch) Hash() []byte {
	return hashNode(b)
}

func (b *Branch) String() string {
	hasValue := len(b.Value) > 0
	childCount := 0
	for i := 0; i < 16; i++ {
		if b.Children[i] != nil {
			childCount++
		}
	}
	return fmt.Sprintf("Branch(children=%d, hasValue=%v)", childCount, hasValue)
}

// LeafNode represents a terminal node that stores a key-value pair
type Leaf struct {
	Path  []byte // remaining nibbles of the key
	Value []byte // the value associated with the key
}

func (l *Leaf) Type() NodeType {
	return LeafNode
}

func (l *Leaf) Hash() []byte {
	return hashNode(l)
}

func (l *Leaf) String() string {
	return fmt.Sprintf("Leaf(path=%s, value=%s)", 
		nibblesToHex(l.Path), 
		hex.EncodeToString(l.Value)[:min(16, len(l.Value)*2)])
}

// Empty represents an empty node
type Empty struct{}

func (e *Empty) Type() NodeType {
	return EmptyNode
}

func (e *Empty) Hash() []byte {
	return []byte{}
}

func (e *Empty) String() string {
	return "Empty"
}

// Helper function to hash a node (simplified version)
// In real Ethereum, this uses RLP encoding and Keccak256
func hashNode(n Node) []byte {
	hash := sha256.New()
	hash.Write([]byte(n.String()))
	return hash.Sum(nil)
}

// Helper function to convert nibbles to hex string for display
func nibblesToHex(nibbles []byte) string {
	result := ""
	for _, nibble := range nibbles {
		result += fmt.Sprintf("%x", nibble)
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

