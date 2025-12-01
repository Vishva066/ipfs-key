package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	crp "github.com/libp2p/go-libp2p/core/crypto"
	peer "github.com/libp2p/go-libp2p/core/peer"
)

func main() {
	size := flag.Int("bitsize", 2048, "select the bitsize of the key to generate")
	typ := flag.String("type", "", "select type of key to generate (RSA, Ed25519, Secp256k1 or ECDSA)")
	outputJSON := flag.Bool("json", false, "output as JSON file (default: identity.json)")
	jsonFile := flag.String("o", "identity.json", "output JSON file name")
	// key := flag.String("key", "", "specify the location of the key to decode it's peerID")

	flag.Parse()

	if *typ == "" {
		*typ = "RSA"
	}
	if err := genKey(typ, size, *outputJSON, *jsonFile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func genKey(typ *string, size *int, outputJSON bool, jsonFile string) error {
	var atyp int
	switch strings.ToLower(*typ) {
	case "rsa":
		atyp = crp.RSA
	case "ed25519":
		atyp = crp.Ed25519
	case "secp256k1":
		atyp = crp.Secp256k1
	case "ecdsa":
		atyp = crp.ECDSA
	default:
		return fmt.Errorf("unrecognized key type: %s", *typ)
	}

	fmt.Fprintf(os.Stderr, "Generating a %d bit %s key...\n", *size, *typ)

	priv, pub, err := crp.GenerateKeyPair(atyp, *size)
	if err != nil {
		return err
	}

	pid, err := peer.IDFromPublicKey(pub)
	if err != nil {
		return err
	}

	data, err := crp.MarshalPrivateKey(priv)
	if err != nil {
		return err
	}

	// Encode private key to base64
	privKeyBase64 := base64.StdEncoding.EncodeToString(data)

	// Print human-readable output to stderr first
	_, err = fmt.Fprintf(os.Stdout, "Success!\nID for generated key: %s\nPrivate Key (base64): %s\n", pid.Pretty(), privKeyBase64)
	if err != nil {
		return err
	}

	// Write to JSON file if requested
	if outputJSON {
		keyData := map[string]string{
			"id":         pid.Pretty(),
			"privateKey": privKeyBase64,
		}
		jsonBytes, err := json.MarshalIndent(keyData, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		err = os.WriteFile(jsonFile, jsonBytes, 0600)
		if err != nil {
			return fmt.Errorf("failed to write JSON file: %w", err)
		}
		fmt.Fprintf(os.Stdout, "JSON file saved to: %s\n", jsonFile)
	}

	return nil
}
