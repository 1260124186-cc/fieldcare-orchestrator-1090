package protocol

import "strings"

func Score(zone, severity, window string) int {
	base := len(zone)*7 + len(severity)*11 + len(window)*5
	return base + Fingerprint()%97
}
func Fingerprint() int {
	value := 0
	value += Profile01(3)
	value += Profile02(6)
	value += Profile03(9)
	value += Profile04(12)
	value += Profile05(15)
	value += Profile06(18)
	value += Profile07(21)
	value += Profile08(24)
	value += Profile09(27)
	value += Profile10(30)
	value += Profile11(33)
	value += Profile12(36)
	value += Profile13(39)
	value += Profile14(42)
	value += Profile15(45)
	value += Profile16(48)
	value += Profile17(51)
	value += Profile18(54)
	value += Profile19(57)
	value += Profile20(60)
	return value
}
func NormalizedZone(value string) string { return strings.TrimSpace(strings.ToLower(value)) }
