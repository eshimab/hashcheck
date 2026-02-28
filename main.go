package main

import (
	"bufio"         // scanning buffer for user input
	"crypto/md5"    // md5 hash.Hash
	"crypto/sha512" // sha512 hash.Hash
	"encoding/hex"  // encode sum of hash.Hash to string
	"fmt"           // almost like why is this an import
	"hash"          // generic hash.Hash interface
	"io"            // for io.Copy() to stream file data through hashing
	"os"            // stdin and filemanager
	"path/filepath" // just get for convenience of filepath.Base()
	"strings"       // for strings.TrimSpace on user input
)

func main() {
	fmt.Printf("\n======== Hashcheck Activating ========\n")
	// 1. Start a new scanner that watches the os standard input
	scanner := bufio.NewScanner(os.Stdin)

	// init
	var filePath string
	var hashString string
	// get cli args if provided
	if len(os.Args) > 1 {
		filePath = os.Args[1]
	}
	if len(os.Args) > 2 {
		hashString = os.Args[2]
	}

	// loop for filePath input
	for {
		// break infinite loop if no error getting file info
		if _, err := os.Stat(filePath); err == nil {
			break
		} else {
			fmt.Printf("filePath does not exist: %s\n", filePath)
		}
		// otherwise get user input
		fmt.Println("enter filePath: ")
		// 2. Scan() (method) blocks until user presses Enter
		//      Scan() returns true if it successfully reads a token (line)
		if scanner.Scan() {
			// 3. Text() (method) returns content as a string
			userInputRaw := scanner.Text()
			// Use strings.TrimSpace (function) to remove tailing newlines and spaces
			filePath = strings.TrimSpace(userInputRaw)
		}

	}
	// Report
	fmt.Printf("Filepath Exists: %s\n", filePath)

	// init vars
	var hashInterface hash.Hash
	// loop hash entering scan
	for {
		// exit it hashString correct
		if len(hashString) == 128 {
			//hashType = "sha512"
			hashInterface = sha512.New()
			break
		} else if len(hashString) == 32 {
			//hashType = "md5"
			hashInterface = md5.New()
			break
		} else {
			fmt.Printf("hash length = %d, must be 32 or 128", len(hashString))
		}
		// Get user input
		fmt.Println("enter hash: ")
		// 2. Scan() (method) blocks until user presses Enter
		//      Scan() returns true if it successfully reads a token (line)
		if scanner.Scan() {
			// 3. Text() (method) returns content as a string
			userInputRaw := scanner.Text()
			// Use strings.TrimSpace (function) to remove tailing newlines and spaces
			hashString = strings.TrimSpace(userInputRaw)
		}
	}
	// Report
	fmt.Printf("Hash is Valid:   %s\n", hashString)

	// 4. Check for error during scanning
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}

	// 6. open file to be streamed into the hasher
	fileHandle, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error with filePath %s\n", filePath)
		fmt.Printf("Error opening file: %v\n", err)
		fmt.Println("exitting")
		os.Exit(1)
	}
	defer fileHandle.Close() // ensure file is closed when it is done.

	// 7. stream file
	fmt.Printf("Beginning hash for: %s\n", filepath.Base(filePath))
	numBytesCopied, err := io.Copy(hashInterface, fileHandle)
	if err != nil {
		fmt.Println("error streaming file to io.Copy()")
		fmt.Printf("Error encountered: %v\n", err)
	}

	// Get sum
	hashSum := hex.EncodeToString(hashInterface.Sum(nil))

	// compare and report
	if hashSum == hashString {
		fmt.Printf("========= Hashcheck Output: Match ===========\n")
		fmt.Printf("Filepath : %s\n", filePath)
		fmt.Printf("Num Bytes: %d\n", numBytesCopied)
		fmt.Printf("Original : %s\n", hashString)
		fmt.Printf("Local    : %s\n", hashSum)
	} else {
		fmt.Printf("\n========= Hashcheck Output: NO MATCH FOUND ===========\n")
		fmt.Printf("Filepath : %s\n", filePath)
		fmt.Printf("Num Bytes: %d\n", numBytesCopied)
		fmt.Printf("Original : %s\n", hashString)
		fmt.Printf("Local    : %s\n", hashSum)
	}
	fmt.Println("")

}
