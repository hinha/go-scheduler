# Encrypted Logging Middleware

This directory contains the logging middleware for the Go Scheduler application, including an optional encrypted logging feature using AES-CFB cipher.

## Features

### Standard Logging (`echo_middleware.go`)
- Logs HTTP requests and responses
- Sanitizes sensitive headers (Authorization, Cookie, API keys, etc.)
- Captures request/response bodies
- Logs with appropriate levels based on HTTP status codes

### Encrypted Logging (`encrypted_middleware.go`)
- All features of standard logging
- **Optional encryption** of request and response bodies in logs using AES-CFB cipher
- Configurable via application config
- Helps protect sensitive data in log files

### Encryption Utilities (`crypto.go`)
- AES-CFB encryption and decryption functions
- Uses SHA-256 to derive a 32-byte key from any input key
- Base64 encoding for encrypted output
- Random IV for each encryption operation

## Configuration

Add the following to your `configs/app.yaml`:

```yaml
security:
  # Enable encryption of request/response bodies in logs
  enable_log_encrypt: true
  # Secret key for log encryption (will be hashed with SHA-256)
  log_encryption_key: "your-secret-key-here"
```

### Configuration Options

- `enable_log_encrypt` (bool): Enable/disable log encryption. Default: `false`
- `log_encryption_key` (string): Secret key used for encryption. Should be kept secure. Empty string disables encryption.

## Usage

The encrypted middleware is automatically configured in `cmd/server/main.go`:

```go
e.Use(pkglogger.EncryptedEchoMiddleware(
    logger.LogHTTP(), 
    cfg.Security.LogEncryptionKey, 
    cfg.Security.EnableLogEncrypt,
))
```

### When to Enable Log Encryption

Enable log encryption when:
- Logs are stored in locations that may not be fully secure
- Request/response bodies contain sensitive information
- Compliance requirements mandate encryption of sensitive data in logs
- You want an additional layer of security for your log data

### When to Disable Log Encryption

Keep log encryption disabled when:
- Performance is critical (encryption adds minimal overhead)
- You need to easily search or analyze logs
- Your log storage is already secure and encrypted
- You're in a development environment

## Security Notes

1. **Header Sanitization**: Both standard and encrypted middleware sanitize sensitive headers before logging. The following headers are filtered out:
   - Authorization
   - Cookie
   - Set-Cookie
   - X-API-Key
   - X-Auth-Token
   - Proxy-Authorization

2. **CodeQL Warnings**: CodeQL may flag header logging as "clear-text-logging". These are false positives because we explicitly filter sensitive headers before logging.

3. **Encryption Key**: Store the encryption key securely:
   - Use environment variables
   - Use a secrets management system (HashiCorp Vault, AWS Secrets Manager, etc.)
   - Never commit the key to version control

4. **Size Limit**: The encryption function limits plaintext to 1MB to prevent allocation overflow attacks.

## Decrypting Logs

If you need to decrypt logs for debugging:

```go
import "github.com/hinha/go-scheduler/pkg/logger"

encrypted := "base64-encoded-encrypted-data"
key := "your-secret-key"
decrypted, err := logger.Decrypt(encrypted, key)
if err != nil {
    // handle error
}
fmt.Println(decrypted)
```

## Testing

Run the test suite:

```bash
go test ./pkg/logger/... -v
```

Tests cover:
- Basic encryption/decryption
- JSON data encryption
- Empty key handling
- Long text encryption
- Invalid data handling
- Consistency across multiple encryptions

## Performance Impact

The encryption middleware has minimal performance impact:
- Only encrypts request/response bodies, not headers
- Uses efficient AES-CFB mode
- Encryption is optional and can be disabled
- No impact on request processing, only on logging

## Cipher Mode: CFB

We use Cipher Feedback (CFB) mode because:
- **Stream cipher**: Doesn't require padding, works with any data size
- **Self-synchronizing**: Errors don't propagate indefinitely
- **Suitable for logging**: Good balance of security and simplicity
- **Random IV**: Each encryption uses a unique initialization vector

## Example Log Output

### Without Encryption
```json
{
  "request": {"username": "john", "action": "login"},
  "response": {"status": "success", "token": "abc123"}
}
```

### With Encryption
```json
{
  "request": "U2FsdGVkX1+vupppZksvRf5pq5g5XjFRlipRkwB0K1Y=",
  "response": "U2FsdGVkX1+vupppZksvRf5pq5g5XjFRlipRkwB0K1Y=",
  "encrypted": true
}
```

## License

This code is part of the Go Scheduler project and is subject to the same license.
