# Merkle Patricia Trie (MPT) - Practical Examples in Go

This project provides a comprehensive, educational implementation of the Merkle Patricia Trie (MPT) data structure with practical real-world examples, particularly focusing on how Ethereum uses MPTs for state management.

## What is a Merkle Patricia Trie?

A **Merkle Patricia Trie** (MPT) is a data structure that combines:

1. **Patricia Trie (Radix Trie)**: An efficient key-value storage structure that compresses shared prefixes
2. **Merkle Tree**: A cryptographic hash tree that enables efficient verification of data integrity

### Key Concepts

#### Node Types

1. **Extension Node**
   - Stores a shared path prefix (nibbles)
   - Points to the next node in the trie
   - Used to compress common prefixes

2. **Branch Node**
   - Has 16 children (one for each hex digit 0-f)
   - Optionally stores a value
   - Routes traversal based on the next nibble

3. **Leaf Node**
   - Terminal node storing the final key-value pair
   - Contains the remaining path (nibbles) and the value

4. **Empty Node**
   - Represents absence of data
   - Used as a placeholder

#### Key Encoding

- Keys are converted to **nibbles** (half-bytes)
- Each byte becomes two nibbles (4 bits each)
- This allows efficient hex-based traversal

#### Merkle Hashing

- Each node has a cryptographic hash
- Root hash changes with any modification
- Enables efficient state verification

## Core Concepts Explained

Understanding these fundamental concepts is crucial for grasping how MPTs work. Let's break them down with examples:

### 1. Path

A **path** is the sequence of steps (nibbles) you follow through the trie to reach a specific key-value pair. Think of it like directions to a location.

**Example:**
- Key: `"dog"` → Path: `[6, 4, 6, 6, 7, 1]` (nibbles representing "dog")
- Key: `"cat"` → Path: `[6, 3, 6, 1, 7, 4]` (nibbles representing "cat")

The path tells you exactly how to navigate from the root to find the value.

### 2. Prefix

A **prefix** is the beginning portion of a path. It's the first few nibbles that come before the rest of the path.

**Example:**
- Full path: `[6, 4, 6, 6, 7, 1]` (for "dog")
- Prefix of length 2: `[6, 4]`
- Prefix of length 4: `[6, 4, 6, 6]`

Prefixes help us understand how paths start, which is crucial for compression.

### 3. Path Prefix

A **path prefix** is simply the prefix portion of a path. In MPTs, extension nodes store path prefixes to compress the trie structure.

**Example:**
If we have keys `"dog"` and `"dot"`:
- `"dog"` path: `[6, 4, 6, 6, 7, 1]`
- `"dot"` path: `[6, 4, 6, 6, 7, 4]`
- Common path prefix: `[6, 4, 6, 6, 7]` (first 5 nibbles match)

### 4. Shared Prefix / Shared Path Prefix

A **shared prefix** (or **shared path prefix**) is the common beginning portion that multiple keys have in common. This is the key to MPT's efficiency!

**Example:**
Consider these keys:
- `"dog"` → `[6, 4, 6, 6, 7, 1]`
- `"dot"` → `[6, 4, 6, 6, 7, 4]`
- `"dome"` → `[6, 4, 6, 6, 6, 5]`

All three share the prefix `[6, 4, 6, 6]` (representing "do"). Instead of storing this prefix three times, MPT stores it once in an Extension node, saving space and improving efficiency.

**Visual Representation:**
```
Root
  └── Extension(path=[6,4,6,6])  ← Shared prefix stored once!
       └── Branch
            ├── [7] → Leaf([1], "woof")     ← "dog"
            ├── [7] → Leaf([4], "word")     ← "dot"
            └── [6] → Leaf([5], "building") ← "dome"
```

### 5. Nibbles

A **nibble** is half a byte (4 bits). It can represent values from 0 to 15 (0x0 to 0xF in hexadecimal).

**Why nibbles matter:**
- 1 byte = 8 bits = 2 nibbles
- Each nibble represents one hexadecimal digit (0-9, a-f)
- This allows us to traverse the trie one hex digit at a time

**Example:**
- Byte: `0x64` (decimal 100, ASCII 'd')
- Nibbles: `[6, 4]` (two separate 4-bit values)
- Byte: `0x6F` (decimal 111, ASCII 'o')
- Nibbles: `[6, 15]` (or `[6, F]` in hex)

### 6. Why Branch Nodes Have Exactly 16 Children

A branch node has exactly **16 children** because each child corresponds to one of the **16 possible values a nibble can have** (0-15, or 0x0-0xF in hexadecimal).

#### The Mathematical Foundation

- **1 nibble = 4 bits**
- **4 bits can represent 2⁴ = 16 different values**
- **Values: 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15**
- **In hex: 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, A, B, C, D, E, F**

#### How It Works

When traversing the trie:
1. You read the next nibble from the key (value 0-15)
2. You use that nibble value as a **direct index** into the branch node's children array
3. The branch node routes you to the appropriate child based on that nibble

**Example:**
```
Key: "dog" → nibbles: [6, 4, 6, 15, 6, 7]

At a Branch Node:
- Read first nibble: 6
- Access branch.Children[6] → go to that child
- Read next nibble: 4  
- Access branch.Children[4] → go to that child
- Continue...
```

#### Visual Representation

```
Branch Node (16 children array)
┌─────────────────────────────────────┐
│ Index │ Value │ Points To           │
├───────┼───────┼─────────────────────┤
│   0   │  0x0  │ child[0] or nil     │
│   1   │  0x1  │ child[1] or nil     │
│   2   │  0x2  │ child[2] or nil     │
│  ...  │  ...  │ ...                 │
│   6   │  0x6  │ child[6] → next node│ ← Used for "dog" (nibble=6)
│  ...  │  ...  │ ...                 │
│  10   │  0xA  │ child[10] or nil    │
│  15   │  0xF  │ child[15] or nil    │
└─────────────────────────────────────┘
```

#### Why Not More or Less?

**Why not 256 children (using full bytes)?**
- Would require 256 slots per branch node
- Most slots would be empty (wasteful memory)
- Less efficient compression (can't share prefixes at finer granularity)
- Slower traversal (larger array to check)

**Why not fewer (e.g., 4 children for 2 bits)?**
- Would require more levels in the trie (deeper tree)
- Slower lookups (more nodes to traverse)
- Less efficient for hex-based keys (doesn't align with hex digits)

**Why exactly 16?**
- ✅ Perfect match for hexadecimal digits (0-F)
- ✅ Optimal balance: not too many empty slots, not too many levels
- ✅ Direct indexing: nibble value = array index (O(1) access)
- ✅ Efficient memory usage: 16 pointers per branch is reasonable
- ✅ Aligns with how Ethereum represents addresses and keys (hex)

#### Real-World Analogy

Think of a branch node like a **16-way intersection**:
- Each road corresponds to one hex digit (0-F)
- When you arrive at the intersection, you look at the next hex digit in your address
- That digit tells you which road to take (which child to follow)
- You can't have 17 roads because there are only 16 possible hex digits!

### 7. Extension Node vs Branch Node: Key Differences

Understanding the difference between Extension and Branch nodes is crucial for grasping how MPTs achieve compression and efficiency.

#### Extension Node

**Purpose:** Compress shared path prefixes to save space and reduce tree depth.

**Structure:**
- Stores a **path prefix** (sequence of nibbles)
- Has **exactly one child** (points to the next node)
- Does NOT store values
- Acts as a "shortcut" through the trie

**When Used:**
- When multiple keys share a common prefix
- To avoid creating multiple branch nodes for sequential matching nibbles

**Example:**
```
Extension Node
├── Path: [6, 4, 6, 6]  ← Shared prefix (4 nibbles)
└── Next: → Branch Node  ← Only one child
```

#### Branch Node

**Purpose:** Route traversal based on the next nibble value (0-15).

**Structure:**
- Has **16 children** (one for each possible nibble value)
- Can optionally store a **value** (if the path ends here)
- Acts as a "decision point" or "routing table"

**When Used:**
- When paths diverge (keys differ at a specific position)
- When a value is stored at an intermediate position
- As the target of an Extension node

**Example:**
```
Branch Node
├── Children[0] → nil
├── Children[1] → nil
├── ...
├── Children[6] → Leaf Node  ← Path continues with nibble=6
├── Children[7] → Extension Node  ← Path continues with nibble=7
├── ...
├── Children[15] → nil
└── Value: nil (or optional value)
```

#### Side-by-Side Comparison

| Aspect | Extension Node | Branch Node |
|-------|---------------|-------------|
| **Children** | Exactly 1 child | Up to 16 children |
| **Stores** | Path prefix (nibbles) | 16 child pointers + optional value |
| **Purpose** | Compress shared prefixes | Route based on next nibble |
| **Path Matching** | Consumes multiple nibbles at once | Consumes exactly 1 nibble |
| **Value Storage** | ❌ Cannot store values | ✅ Can store values |
| **When Created** | When keys share a prefix | When paths diverge or value needed |

#### Visual Example: How They Work Together

Let's see how Extension and Branch nodes work together with real keys:

**Keys to store:**
- `"dog"` → nibbles: `[6,4,6,6,7,1]`
- `"dot"` → nibbles: `[6,4,6,6,7,4]`
- `"dome"` → nibbles: `[6,4,6,6,6,5]`

**Trie Structure:**
```
Root
└── Extension(path=[6,4,6,6])  ← Extension: compresses shared prefix "do"
     └── Branch                 ← Branch: paths diverge here
          ├── [6] → Leaf([5], "building")     ← "dome" (nibble=6)
          └── [7] → Branch                    ← "dog" and "dot" (nibble=7)
               ├── [1] → Leaf([], "woof")    ← "dog" (nibble=1)
               └── [4] → Leaf([], "word")     ← "dot" (nibble=4)
```

**Explanation:**
1. **Extension node** stores the shared prefix `[6,4,6,6]` (representing "do")
   - All three keys share this prefix
   - Instead of creating 4 branch nodes (one per nibble), we use 1 extension node

2. **Branch node** routes based on the 5th nibble:
   - Nibble `6` → leads to "dome"
   - Nibble `7` → leads to another branch for "dog" and "dot"

3. **Second Branch node** routes based on the 6th nibble:
   - Nibble `1` → "dog"
   - Nibble `4` → "dot"

#### Why Use Extension Nodes?

**Without Extension Nodes (inefficient):**
```
Root
└── Branch
     └── [6] → Branch
          └── [4] → Branch
               └── [6] → Branch
                    └── [6] → Branch  ← 4 branch nodes for shared prefix!
                         ├── [6] → Leaf("dome")
                         └── [7] → Branch
                              ├── [1] → Leaf("dog")
                              └── [4] → Leaf("dot")
```

**With Extension Nodes (efficient):**
```
Root
└── Extension([6,4,6,6])  ← 1 extension node instead of 4 branch nodes!
     └── Branch
          ├── [6] → Leaf("dome")
          └── [7] → Branch
               ├── [1] → Leaf("dog")
               └── [4] → Leaf("dot")
```

**Benefits:**
- ✅ **Less memory**: 1 extension node vs 4 branch nodes
- ✅ **Faster traversal**: Fewer nodes to visit
- ✅ **Better compression**: Shared prefixes stored once

#### When to Use Each?

**Use Extension Node when:**
- Multiple keys share a common prefix of 2+ nibbles
- You want to compress the trie structure
- The path continues in a single direction

**Use Branch Node when:**
- Paths diverge (keys differ at a specific nibble position)
- You need to route to multiple children
- You want to store a value at an intermediate position
- An Extension node's path has been fully consumed

#### Real-World Analogy

**Extension Node** = A **highway** that takes you through multiple cities without stopping:
- You travel through the shared prefix quickly
- No decisions needed until you reach the end
- Efficient for long shared paths

**Branch Node** = A **roundabout** or **intersection**:
- You must choose which direction to go
- Based on the next hex digit (0-F)
- Can have multiple exits (up to 16)

#### Code Example

```go
// Extension Node Structure
type Extension struct {
    Path []byte  // Shared prefix: [6,4,6,6]
    Next Node    // Only ONE child
}

// Branch Node Structure  
type Branch struct {
    Children [16]Node  // Up to 16 children
    Value    []byte    // Optional value
}
```

**Traversal Example:**
```go
// At Extension Node
if hasPrefix(keyNibbles, extension.Path) {
    // Consume the entire extension path
    remainingPath = keyNibbles[len(extension.Path):]
    // Continue to the single child
    return traverse(extension.Next, remainingPath)
}

// At Branch Node
if len(keyNibbles) == 0 {
    // Path exhausted, return branch value
    return branch.Value
}
// Use first nibble as index
nextNibble := keyNibbles[0]
remainingPath = keyNibbles[1:]
// Route to appropriate child
return traverse(branch.Children[nextNibble], remainingPath)
```

### 8. Why Keys are Converted to Nibbles (Half-Bytes)?

Keys are converted to nibbles for several important reasons:

#### Reason 1: Efficient Branching
A branch node has exactly 16 children (one for each possible nibble value 0-15). If we used full bytes, we'd need 256 children per branch node, which would be wasteful since most branches wouldn't use all 256 slots.

**With Nibbles (16-way branching):**
```
Branch Node
├── [0] → child
├── [1] → child
├── [2] → child
...
└── [15] → child
```

**With Bytes (256-way branching - inefficient!):**
```
Branch Node
├── [0] → child
├── [1] → child
...
└── [255] → child  ← Most would be empty!
```

#### Reason 2: Finer-Grained Compression
Nibbles allow the trie to compress at a finer granularity. If two keys differ by just one bit in a byte, with nibbles we can still share the common portion.

**Example:**
- Key 1: `0x64` → nibbles `[6, 4]`
- Key 2: `0x65` → nibbles `[6, 5]`
- Shared prefix: `[6]` (can compress the first nibble)

If we used bytes, these would be completely different paths with no compression.

#### Reason 3: Hexadecimal Compatibility
Ethereum addresses and keys are often represented in hexadecimal. Using nibbles directly aligns with hex representation, making the trie structure more intuitive and easier to debug.

### 9. How Nibbles Allow Efficient Hex-Based Traversal

Nibbles enable efficient hex-based traversal because:

#### Step-by-Step Navigation
Each nibble represents one hex digit, so you can navigate the trie one hex character at a time:

**Example Traversal:**
```
Key: "dog" → bytes: [0x64, 0x6F, 0x67] → nibbles: [6,4, 6,15, 6,7]

Traversal:
1. Start at root
2. Look at first nibble: 6 → go to branch[6]
3. Look at second nibble: 4 → go to branch[4]
4. Look at third nibble: 6 → go to branch[6]
5. Continue until value found...
```

#### Direct Indexing
Since each nibble is 0-15, you can directly use it as an array index:

```go
nibble := keyNibbles[position]  // value is 0-15
nextNode := branch.Children[nibble]  // direct array access!
```

This is much faster than searching through a larger array or using a hash map.

#### Efficient Path Matching
When comparing paths, you can compare nibble-by-nibble:

```go
// Compare paths nibble by nibble
for i := 0; i < min(len(path1), len(path2)); i++ {
    if path1[i] != path2[i] {
        // Found divergence point
        commonPrefixLength = i
        break
    }
}
```

This allows efficient prefix matching and compression.

### 10. Remaining Path (Nibbles)

The **remaining path** is the portion of the path that hasn't been consumed yet during traversal. As you move through the trie, you consume nibbles from the path, and what's left is the remaining path.

**Example:**
```
Full key path: [6, 4, 6, 6, 7, 1]  (for "dog")

After Extension node with prefix [6, 4]:
  Remaining path: [6, 6, 7, 1]

After Branch node consuming [6]:
  Remaining path: [6, 7, 1]

At Leaf node:
  Remaining path: [7, 1]  (stored in leaf)
```

**Why it matters:**
- Extension nodes store the shared prefix, and the remaining path continues to the next node
- Leaf nodes store the remaining path that wasn't consumed by previous nodes
- This allows the trie to efficiently represent keys without storing redundant information

**Visual Example:**
```
Key: "dog" → path [6,4,6,6,7,1]

Trie Structure:
Extension(path=[6,4])           ← Consumed: [6,4], Remaining: [6,6,7,1]
  └── Branch
       └── [6] → Extension(path=[6,7])  ← Consumed: [6], Remaining: [7,1]
            └── Leaf(path=[7,1], value="woof")  ← Final remaining path
```

### 11. Hash Tree (Merkle Tree)

A **hash tree** (also called a **Merkle tree**) is a tree structure where each node contains a cryptographic hash of its children. This creates a chain of cryptographic proofs.

**How it works:**
1. **Leaf nodes**: Hash their data (key + value)
2. **Internal nodes**: Hash the combination of their children's hashes
3. **Root node**: Contains a hash representing the entire tree

**Example:**
```
        Root Hash (H1234)
       /                  \
   H12                      H34
  /    \                   /    \
H1      H2               H3      H4
│        │                │       │
Data1   Data2          Data3   Data4
```

**Properties:**
- **Deterministic**: Same data always produces the same hash
- **Tamper-evident**: Any change to any data changes the root hash
- **Efficient verification**: You can verify data integrity by comparing root hashes
- **Partial verification**: You can prove a value exists without having all data (Merkle proofs)

**In MPT:**
- Each node (Extension, Branch, Leaf) has a hash
- The root hash represents the entire trie state
- Changing any key-value pair changes the root hash
- This enables efficient state verification in blockchains

**Real-world benefit:**
In Ethereum, the entire state of millions of accounts can be represented by a single root hash (32 bytes). To verify if the state changed, you just compare two 32-byte hashes instead of comparing millions of account states!

### Quick Reference: Concept Relationships

| Concept | Definition | Example | Used In |
|---------|-----------|---------|---------|
| **Path** | Complete sequence of nibbles to reach a value | `[6,4,6,6,7,1]` for "dog" | All operations |
| **Prefix** | Beginning portion of a path | `[6,4]` from `[6,4,6,6,7,1]` | Path analysis |
| **Path Prefix** | Prefix stored in Extension nodes | Extension stores `[6,4,6,6]` | Extension nodes |
| **Shared Prefix** | Common beginning of multiple paths | `[6,4,6,6]` shared by "dog" and "dot" | Compression |
| **Nibble** | Half-byte (4 bits), value 0-15 | `6` or `15` (0xF) | All key encoding |
| **Extension Node** | Compresses shared prefix, has 1 child | `Extension(path=[6,4], next=Branch)` | Prefix compression |
| **Branch Node** | Routes traversal, has up to 16 children | `branch.Children[6]` for nibble=6 | Routing traversal |
| **Remaining Path** | Unconsumed portion during traversal | After `[6,4]`, remaining is `[6,6,7,1]` | Leaf nodes |
| **Hash Tree** | Tree where nodes hash their children | Root hash = hash(all data) | Merkle verification |

**Key Insight:** 
- **Nibbles** (16 possible values) → **Branch nodes** have exactly **16 children** (one per nibble)
- **Extension nodes** compress **shared prefixes** → store once, use many times
- **Branch nodes** route based on **next nibble** → decision points in the trie
- **Nibbles** enable **hex-based traversal** → **paths** are sequences of nibbles
- **Remaining paths** are stored in **Leaf nodes** → no redundant storage
- **Hash trees** provide **cryptographic integrity** → root hash represents entire state

## Project Structure

```
.
├── mpt/
│   ├── node.go      # Node type definitions (Extension, Branch, Leaf, Empty)
│   └── trie.go      # Core trie operations (Insert, Get, Delete, Hash)
├── examples/
│   ├── basic_operations.go    # Basic CRUD operations demo
│   ├── account_state.go       # Ethereum account state simulation
│   └── merkle_proof.go        # Merkle proof and verification demo
├── main.go          # Main entry point running all examples
├── go.mod           # Go module definition
└── README.md        # This file
```

## Getting Started

### Prerequisites

- Go 1.21 or later
- Basic understanding of data structures and cryptography

### Installation

1. Clone or navigate to the project directory:
```bash
cd /Users/namanattri/Projects/learn/geth/concepts
```

2. Download dependencies:
```bash
go mod download
```

3. Run the examples:
```bash
go run main.go
```

## Examples

### Example 1: Basic Operations

Demonstrates fundamental MPT operations:
- Inserting key-value pairs
- Retrieving values
- Updating existing keys
- Deleting keys
- Visualizing trie structure

**Key Learning Points:**
- How shared prefixes are compressed
- How the trie structure adapts to different key patterns
- How root hash changes with modifications

### Example 2: Ethereum Account State Trie

Simulates how Ethereum stores account states:
- Account addresses (20 bytes) as keys
- Account states (nonce, balance, code hash, storage) as values
- Real-world application of MPT

**Key Learning Points:**
- How Ethereum uses MPTs for state management
- Why MPTs are efficient for blockchain state
- How account state changes affect the root hash

### Example 3: Merkle Proofs and Verification

Demonstrates cryptographic properties:
- Deterministic hashing (same data = same hash)
- State verification using root hashes
- How any change affects the root hash

**Key Learning Points:**
- Why root hashes enable light clients
- How state synchronization works
- Cryptographic integrity guarantees

## How MPT Works

### Insertion Process

1. Convert key to nibbles
2. Traverse trie from root
3. Match common prefixes
4. Split nodes when paths diverge
5. Create new nodes as needed
6. Update hashes up the tree

### Lookup Process

1. Convert key to nibbles
2. Traverse trie following nibbles
3. Match path segments
4. Return value when found

### Deletion Process

1. Find the node containing the key
2. Remove the key-value pair
3. Simplify nodes (merge extensions, remove empty branches)
4. Update hashes up the tree

## Real-World Applications

### Ethereum's Use of MPTs

Ethereum uses four main tries:

1. **State Trie**: Maps account addresses → account states
   - Updated when accounts are modified
   - Root hash stored in block header

2. **Storage Trie**: Maps storage slots → values (for contracts)
   - One per contract account
   - Root hash stored in account state

3. **Transaction Trie**: Maps transaction indices → transactions
   - One per block
   - Root hash stored in block header

4. **Receipt Trie**: Maps transaction indices → receipts
   - One per block
   - Root hash stored in block header

### Benefits for Blockchain

1. **Efficient State Verification**
   - Verify state without full node sync
   - Compare root hashes to detect changes

2. **Light Client Support**
   - SPV (Simplified Payment Verification)
   - Verify transactions without full blockchain

3. **State Synchronization**
   - Efficient incremental updates
   - Only sync changed parts

4. **Tamper-Proof State**
   - Any modification changes root hash
   - Cryptographic integrity guarantees

## Implementation Notes

This is an **educational implementation** with simplifications:

### Differences from Ethereum's Actual Implementation

1. **Hashing**: Uses SHA256 instead of Keccak256
2. **Encoding**: Uses JSON instead of RLP (Recursive Length Prefix)
3. **Node Compression**: Simplified node optimization
4. **Production Features**: Missing advanced optimizations

### What's Included

✅ Core MPT data structure  
✅ All node types (Extension, Branch, Leaf, Empty)  
✅ Insert, Get, Delete operations  
✅ Merkle hashing  
✅ Trie visualization  
✅ Practical examples  

### What's Not Included (for simplicity)

❌ RLP encoding  
❌ Keccak256 hashing  
❌ Advanced node compression  
❌ Merkle proof generation  
❌ Database persistence  
❌ Concurrent operations  

## Understanding the Code

### Key Functions

- `bytesToNibbles()`: Converts bytes to nibbles for key encoding
- `commonPrefixLength()`: Finds shared prefix between two paths
- `insert()`: Recursive insertion with node splitting logic
- `get()`: Recursive lookup traversing the trie
- `delete()`: Recursive deletion with node simplification
- `hashNode()`: Computes cryptographic hash of a node

### Node Structure Examples

**Extension Node:**
```
Extension(path=[0, 1, 2], next=Branch)
```
Stores shared prefix `012` and points to a branch node.

**Branch Node:**
```
Branch(children=3, hasValue=false)
```
Has 3 non-nil children, no value stored.

**Leaf Node:**
```
Leaf(path=[3, 4, 5], value="hello")
```
Stores final path `345` and value `"hello"`.

## Further Reading

- [Ethereum Yellow Paper](https://ethereum.github.io/yellowpaper/paper.pdf) - Section 4.1 (Merkle Tree)
- [Ethereum Wiki - Patricia Tree](https://github.com/ethereum/wiki/wiki/Patricia-Tree)
- [go-ethereum Trie Implementation](https://github.com/ethereum/go-ethereum/tree/master/trie)

## License

This is an educational project for learning purposes.

## Contributing

Feel free to extend this project with:
- More examples
- Performance optimizations
- Additional features
- Better documentation

## Questions?

If you have questions about MPTs or this implementation, feel free to explore the code and run the examples. Each example includes detailed explanations of what's happening.

---

**Happy Learning!** 🚀

