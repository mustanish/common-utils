package gcplabelutil

import (
	"fmt"
	"strings"
)

type GcpLabelClient struct {
}

func NewGcpLabelUtil() *GcpLabelClient {
	return &GcpLabelClient{}
}

// commonReplacer holds the replacement rules for sanitizing GCP label values.
var commonEncodeReplacer = strings.NewReplacer(
	" ", "_",
	",", "-",
	";", "-",
	"'", "",
	"@", "_",
	".", "-",
	"+", "",
	"&", "",
	"/", "-",
)

// commonDecodeReplacer holds the reverse replacement rules.
// Since the encoding is lossy (multiple chars map to the same output),
// we pick the most probable original:
//
//	"_" -> " "  (could also have been "@", but email handles that separately)
//	"-" -> "."  (could also have been "," or ";")
//
// Deleted characters ("'", "+", "&") and case information are unrecoverable.
var commonDecodeReplacer = strings.NewReplacer(
	"_", " ",
	"-", ".",
)

// Encode sanitizes inputValue based on the tag type and returns a GCP-compliant label value.
func (m *GcpLabelClient) Encode(tag Tag, inputValue string) string {
	switch tag {
	case Tags.ContactEmail, Tags.CreatedByEmail, Tags.OwnerEmail:
		return m.encodeEmail(inputValue)
	case Tags.GitlabRepo:
		return m.encodeGitlabRepo(inputValue)
	default:
		return m.encodeCommon(inputValue)
	}
}

// encodeCommon replaces special characters and lowercases the input for general label use.
func (m *GcpLabelClient) encodeCommon(inputValue string) string {
	return strings.ToLower(commonEncodeReplacer.Replace(inputValue))
}

// encodeEmail splits an email at '@', encodes each part separately, and joins them with '_'.
func (m *GcpLabelClient) encodeEmail(inputValue string) string {
	parts := strings.SplitN(inputValue, "@", 2)
	return fmt.Sprintf("%s_%s", m.encodeCommon(parts[0]), m.encodeCommon(parts[1]))
}

// encodeGitlabRepo replaces path separators with dots and lowercases the repo path.
func (m *GcpLabelClient) encodeGitlabRepo(inputValue string) string {
	return strings.ToLower(strings.ReplaceAll(inputValue, "/", "."))
}

// Decode reverses the encoding applied by Encode for the given tag type.
// Note: this is a best-effort inverse - characters that were deleted during
// encoding ("'", "+", "&") and original casing cannot be restored.
func (m *GcpLabelClient) Decode(tag Tag, encodedValue string) string {
	switch tag {
	case Tags.ContactEmail, Tags.CreatedByEmail, Tags.OwnerEmail:
		return m.decodeEmail(encodedValue)
	case Tags.ProjectIONumber:
		return m.decodeProjectIONumber(encodedValue)
	case Tags.ApplicationUuid:
		return m.decodeApplicationUuid(encodedValue)
	case Tags.TfcWsName:
		return m.decodeTfcWsName(encodedValue)
	case Tags.GitlabRepo:
		return m.decodeGitlabRepo(encodedValue)
	default:
		return m.decodeCommon(encodedValue)
	}
}

// decodeCommon reverses the commonReplacer substitutions and lowercasing
// (casing is not recoverable, so the result remains lowercase).
func (m *GcpLabelClient) decodeCommon(encodedValue string) string {
	return commonDecodeReplacer.Replace(encodedValue)
}

// decodeEmail splits the encoded value back into local and domain parts
// (joined by "_" during encoding of the "@"), then decodes each part and
// reconstructs the email with "@".
//
// Strategy: since the domain part cannot contain spaces (and thus no "_"
// after encoding), we split from the right - the last "_" is the "@" separator.
func (m *GcpLabelClient) decodeEmail(encodedValue string) string {
	// The encoder joined local and domain with "_". Since domain names don't
	// contain spaces, the rightmost "_" that separates two dot-like segments
	// is our split point. We use LastIndex to find it.
	idx := strings.LastIndex(encodedValue, "_")
	if idx == -1 {
		// No underscore found - can't determine split; fall back to common decode.
		return m.decodeCommon(encodedValue)
	}

	local := encodedValue[:idx]
	domain := encodedValue[idx+1:]

	// In the domain part, "-" was originally "." (domains use dots, not commas/semicolons).
	// In the local part, "_" was originally " " and "-" was originally "." (best guess).
	return fmt.Sprintf("%s@%s", m.decodeCommon(local), m.decodeCommon(domain))
}

// decodeProjectIONumber reverses encoding for project/IO numbers, restoring uppercase formatting.
func (m *GcpLabelClient) decodeProjectIONumber(encodedValue string) string {
	return strings.ToUpper(commonDecodeReplacer.Replace(encodedValue))
}

// decodeApplicationUuid returns the value unchanged, since UUIDs need no decoding.
func (m *GcpLabelClient) decodeApplicationUuid(encodedValue string) string {
	return encodedValue
}

// decodeTfcWsName returns the value unchanged, since workspace names need no decoding.
func (m *GcpLabelClient) decodeTfcWsName(encodedValue string) string {
	return encodedValue
}

// decodeGitlabRepo restores path separators from dots and lowercases the repo path.
func (m *GcpLabelClient) decodeGitlabRepo(encodedValue string) string {
	return strings.ToLower(strings.ReplaceAll(encodedValue, ".", "/"))
}
