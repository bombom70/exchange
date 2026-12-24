package service

func getCodes(codes string) (string, string) {
	base := codes[:3]
	target := codes[3:]

	return base, target
}
