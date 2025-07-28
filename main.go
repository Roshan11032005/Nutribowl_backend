package main

import (
	"Nutribowl_backend/db"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"

	"log"
)
func main(){
	privateKey ,err:=rsa.GenerateKey(rand.Reader,2048)
	if err !=nil{
		fmt.Println("Error generating RSA key:", err)
		return
	}

	privateKeyFile,err:=os.Create("private_key.pem")
	if err!=nil{
		fmt.Println("Error creating private key file:", err)
		return
	}
	defer privateKeyFile.Close()
	privateKeyPEM := pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	if err := pem.Encode(privateKeyFile, &privateKeyPEM); err != nil {
		fmt.Println("Error encoding private key:", err)
		return
	}

	// Extract and encode the public key
	publicKey := &privateKey.PublicKey
	pubASN1, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		fmt.Println("Error marshaling public key:", err)
		return
	}

	// Save public key to file
	publicKeyFile, err := os.Create("public_key.pem")
	if err != nil {
		fmt.Println("Error creating public key file:", err)
		return
	}
	defer publicKeyFile.Close()

	publicKeyPEM := pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubASN1,
	}
	if err := pem.Encode(publicKeyFile, &publicKeyPEM); err != nil {
		fmt.Println("Error encoding public key:", err)
		return
	}

	fmt.Println("RSA key pair generated and saved to private_key.pem and public_key.pem")

	db.ConnectDB()
	router:=gin.Default()
	router.GET("/health",func(c *gin.Context){
		c.String(200,"pong")
	})

	router.Run(":8080")
	log.Println("server running at port 8080")
}