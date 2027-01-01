package maxibot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// VerifyContact authenticates the exact decoded vcf_info bytes against the
// contact's hexadecimal hash. It does not sign MaxInfo, identify the sender
// of a forwarded card, or prevent replay.
func (b *Bot) VerifyContact(contact *ContactPayload) bool {
	if contact == nil || contact.VCFInfo == "" || b.token == "" || len(contact.Hash) != sha256.Size*2 {
		return false
	}
	signature, err := hex.DecodeString(contact.Hash)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(b.token))
	mac.Write([]byte(contact.VCFInfo))
	return hmac.Equal(signature, mac.Sum(nil))
}
