package aprs

import (
	"regexp"
	"strings"
)

// An explicit self-description at the start of the comment is a fallback for
// generic software TOCALLs and legacy history. Mentions in paths, URLs or a
// tracker comment such as "via LoRa iGate" do not identify the sender's role.
var loraIGateDescription = regexp.MustCompile(`(?i)^lora(?:[\s/_-]+aprs)?[\s/_-]+(?:i[\s_-]*gate|gateway)\b`)

// IsLoRaIGate identifies advertised LoRa iGate software or an explicit station
// self-description. It does not assert an active Internet connection. Shared
// tracker/iGate or gateway/digi identifiers need an explicit self-description.
// A known tracker identifier is never promoted by its free-form comment.
func IsLoRaIGate(tocall, comment string) bool {
	if info := LookupTocall(strings.ToUpper(strings.TrimSpace(tocall))); info != nil {
		if info.Class == "tracker" {
			return false
		}
		if info.Class == "igate" && strings.Contains(strings.ToLower(info.Model), "lora") {
			return true
		}
	}
	return loraIGateDescription.MatchString(strings.TrimSpace(comment))
}
