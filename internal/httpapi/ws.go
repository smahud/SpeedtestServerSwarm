package httpapi

import (
	"crypto/sha1"
	"encoding/base64"
)

// wsAccept computes the Sec-WebSocket-Accept value (RFC 6455).
func wsAccept(key string) string {
	const magic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	h := sha1.New()
	h.Write([]byte(key + magic))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}
