package main

import (
    "fmt"
)

// Student roll number: i221764

func main() {
    // Roll number specifics
    roll := "i221764"
    // Sum of digits: 2+2+1+7+6+4 = 22
    genesisNonce := 22

    // Create Genesis block as required
    genesis := NewBlock("Genesis Block - "+roll, genesisNonce, "0")
    // Ensure genesis index is 0 (NewBlock sets index 0 by default)
    genesis.Index = 0

    bc := NewBlockchain(genesis)

    // Create at least 3 blocks. Include roll's last 3 digits (764) in at least one transaction
    bc.AddBlock("Alice pays Bob 10 - 764", 100)
    bc.AddBlock("Bob pays Charlie 5", 101)
    bc.AddBlock("Charlie pays Dave 2", 102)

    // Print blockchain
    fmt.Println("Blockchain before tampering:")
    bc.ListBlocks()

    // Verify blockchain
    ok := bc.VerifyChain()
    fmt.Printf("VerifyChain result: %v\n", ok)

    // Tamper with Block 1 (first block after genesis) using ChangeBlock()
    fmt.Println("\nTampering with block index 1...")
    err := bc.ChangeBlock(1, "Alice pays Bob 1000 - tampered 764")
    if err != nil {
        fmt.Println("ChangeBlock error:", err)
        return
    }

    // Print blockchain after tampering
    fmt.Println("Blockchain after tampering:")
    bc.ListBlocks()

    // Run VerifyChain again to show failure
    ok = bc.VerifyChain()
    fmt.Printf("VerifyChain result after tamper: %v\n", ok)
}
