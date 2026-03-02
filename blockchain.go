package main

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "strconv"
    "time"
)

type Block struct {
    Index        int
    Timestamp    time.Time
    Transaction  string
    Nonce        int
    PreviousHash string
    Hash         string
}

type Blockchain struct {
    blocks []*Block
}

func CalculateHash(stringToHash string) string {
    h := sha256.Sum256([]byte(stringToHash))
    return hex.EncodeToString(h[:])
}

func NewBlock(transaction string, nonce int, previousHash string) *Block {
    b := &Block{
        Index:        0,
        Timestamp:    time.Now().UTC(),
        Transaction:  transaction,
        Nonce:        nonce,
        PreviousHash: previousHash,
        Hash:         "",
    }
    b.Hash = b.CreateHash()
    return b
}

func (b *Block) CreateHash() string {
    toHash := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + strconv.FormatInt(b.Timestamp.Unix(), 10)
    hash := CalculateHash(toHash)
    b.Hash = hash
    return hash
}

func NewBlockchain(genesis *Block) *Blockchain {
    bc := &Blockchain{blocks: []*Block{genesis}}
    // ensure genesis index is 0
    bc.blocks[0].Index = 0
    return bc
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) *Block {
    prev := bc.blocks[len(bc.blocks)-1]
    b := &Block{
        Index:        prev.Index + 1,
        Timestamp:    time.Now().UTC(),
        Transaction:  transaction,
        Nonce:        nonce,
        PreviousHash: prev.Hash,
    }
    b.Hash = b.CreateHash()
    bc.blocks = append(bc.blocks, b)
    return b
}

func (bc *Blockchain) ListBlocks() {
    fmt.Println("--- Blockchain ---")
    for _, b := range bc.blocks {
        fmt.Printf("Index: %d\n", b.Index)
        fmt.Printf("Timestamp: %s\n", b.Timestamp.Format(time.RFC3339))
        fmt.Printf("Transaction: %s\n", b.Transaction)
        fmt.Printf("Nonce: %d\n", b.Nonce)
        fmt.Printf("PreviousHash: %s\n", b.PreviousHash)
        fmt.Printf("Hash: %s\n", b.Hash)
        fmt.Println("------------------")
    }
}

// ChangeBlock changes the transaction of the block at given index and updates its hash
// (it does NOT update subsequent blocks' PreviousHash, so VerifyChain will fail after tampering).
func (bc *Blockchain) ChangeBlock(index int, newTransaction string) error {
    if index < 0 || index >= len(bc.blocks) {
        return fmt.Errorf("index out of range")
    }
    b := bc.blocks[index]
    b.Transaction = newTransaction
    b.Timestamp = time.Now().UTC()
    b.CreateHash()
    return nil
}

// helper to compute hash for verification without mutating the block
func computeBlockHash(b *Block) string {
    toHash := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + strconv.FormatInt(b.Timestamp.Unix(), 10)
    return CalculateHash(toHash)
}

func (bc *Blockchain) VerifyChain() bool {
    if len(bc.blocks) == 0 {
        return true
    }
    // verify genesis hash matches its contents
    expected := computeBlockHash(bc.blocks[0])
    if expected != bc.blocks[0].Hash {
        return false
    }
    for i := 1; i < len(bc.blocks); i++ {
        prev := bc.blocks[i-1]
        cur := bc.blocks[i]
        // check previous hash link
        if cur.PreviousHash != prev.Hash {
            return false
        }
        // check current hash matches its contents
        if computeBlockHash(cur) != cur.Hash {
            return false
        }
    }
    return true
}
