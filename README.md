# IPFS Key Generator

A command-line tool to generate cryptographic key pairs for IPFS (InterPlanetary File System) nodes. This tool creates libp2p-compatible keys and derives the corresponding Peer ID.

## Features

- Generate keys in multiple formats: RSA, Ed25519, Secp256k1, ECDSA
- Configurable key sizes (default: 2048 bits)
- Output in console format or JSON file
- Base64-encoded private key for easy storage and transmission

## Installation

Build the binary:

```bash
go build -o ipfs-key .
```

## Usage

### Basic Usage

Generate an RSA key (default):

```bash
./ipfs-key
```

Output:
```
Generating a 2048 bit RSA key...
Success!
ID for generated key: 12D3KooWKR9VKb9FUSnM1ez2cssgeysLGsRQMA9P38u98RGcqMmG
Private Key (base64): CAESQPL5j/2VuCRS3D8QBTbVT8Sm4vdoIEVG/7IUaD7c5o/vjqIsdRl5CR8zbpP8b4AON...
```

### Command-Line Options

#### `-type <keytype>`
Specify the key type to generate. Options: `RSA`, `Ed25519`, `Secp256k1`, `ECDSA`

Default: `RSA`

```bash
./ipfs-key -type ed25519
./ipfs-key -type secp256k1
./ipfs-key -type ecdsa
```

#### `-bitsize <size>`
Specify the key size in bits. Only applicable for RSA and ECDSA keys.

Default: `2048`

```bash
./ipfs-key -bitsize 4096
./ipfs-key -type rsa -bitsize 2048
```

#### `-json`
Enable JSON file output. Saves the key information to a JSON file.

Default: `identity.json`

```bash
./ipfs-key -type ed25519 -json
```

#### `-o <filename>`
Specify a custom JSON output filename. Requires `-json` flag.

Default: `identity.json`

```bash
./ipfs-key -type ed25519 -json -o mykey.json
./ipfs-key -json -o /path/to/custom-identity.json
```

## Examples

### Generate Ed25519 Key
```bash
./ipfs-key -type ed25519
```

### Generate RSA Key with Custom Size
```bash
./ipfs-key -type rsa -bitsize 4096
```

### Generate Ed25519 Key and Save to JSON
```bash
./ipfs-key -type ed25519 -json
```

This creates `identity.json`:
```json
{
  "id": "12D3KooWGGz7LRG4yD8boL3GuP7m1X2yc6XcsitfxyBAgzLSYcXJ",
  "privateKey": "CAESQKuHuO34GJo+QnmTJu0UFpfBsRJyCo3XsX7WPBSnwnudX/fciTsAYGBJxTqdUwTSnE861z4kTlj+SBZPFQod4dE="
}
```

### Generate Key with Custom JSON Filename
```bash
./ipfs-key -type secp256k1 -json -o my-peer-key.json
```

## Output Format

### Console Output
Keys are printed to standard output with the following format:
- Success message
- Peer ID (libp2p identity)
- Base64-encoded private key

### JSON Output
When using `-json`, a JSON file is created with:
- `id`: The Peer ID (libp2p identity)
- `privateKey`: Base64-encoded private key

## Key Types

| Type | Recommended Use | Key Size |
|------|-----------------|----------|
| **RSA** | Default, widely compatible | Configurable (default 2048) |
| **Ed25519** | Modern, fast, small keys | Fixed (256-bit) |
| **Secp256k1** | Bitcoin/Ethereum compatible | Fixed (256-bit) |
| **ECDSA** | Elliptic curve cryptography | Configurable |

## Security Notes

- Private keys are sensitive and should be protected
- JSON files are created with restrictive permissions (0600 - owner read/write only)
- Never share or commit private keys to version control
- Store private keys securely and back them up safely

## File Permissions

When saving to a JSON file with `-json`, the file is created with permissions `0600` (read/write for owner only).

## Troubleshooting

### Command not found
Ensure the binary is in your PATH or run it with `./ipfs-key`

### Permission denied
Make the binary executable:
```bash
chmod +x ipfs-key
```

### JSON file not created
Ensure you have write permissions in the current directory

## Dependencies

This project uses:
- `github.com/libp2p/go-libp2p/core/crypto` - Cryptographic operations
- `github.com/libp2p/go-libp2p/core/peer` - Peer ID generation

