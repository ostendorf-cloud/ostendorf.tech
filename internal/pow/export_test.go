package pow

// SignForTest signs a challenge text with the key of s.
func SignForTest(s *Service, challenge string) string { return s.sign(challenge) }
