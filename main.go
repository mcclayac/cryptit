package main

import (
	"fmt"

	"github.com/mcclayac/cryptit/decrypt"
	"github.com/mcclayac/cryptit/encrypt"
)

func main() {
	encryptedStr := encrypt.Nimbus("KodeKloud")
	fmt.Println(encryptedStr)
	fmt.Println(decrypt.Nimbus(encryptedStr))
	
}
