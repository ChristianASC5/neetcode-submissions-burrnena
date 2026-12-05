

type Solution struct{}

func (s *Solution) Encode(strs []string) string {

	if len(strs) == 0 {
		return "\U0001F600"
	}

	joinedStr := strings.Join(strs, "\U0001F600")

	var sb strings.Builder

	for _, r := range joinedStr {
		shift := (r + 5)
		sb.WriteRune(shift)
	}

	encodedStr := sb.String()

	return encodedStr	
}

func (s *Solution) Decode(encoded string) []string {
	if encoded == "\U0001F600" {
		return []string{}
	}

	var sb strings.Builder

	for _, r := range encoded {
		shift := r - 5
		sb.WriteRune(shift)
	}

	decodedStr := strings.Split(sb.String(), "\U0001F600")

	return decodedStr
}
