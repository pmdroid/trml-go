package device

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"strings"
)

func NormMAC(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, ":", "")
	s = strings.ReplaceAll(s, "-", "")
	return s
}

func BatteryPercent(v float64) int {
	if v <= 0 {
		return 0
	}
	const vEmpty, vFull = 3.0, 4.2
	return min(100, max(0, int(math.Round((v-vEmpty)/(vFull-vEmpty)*100))))
}

func RandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func FriendlyFromMAC(mac string) string {
	if len(mac) < 6 {
		return mac
	}
	return mac[len(mac)-6:]
}
