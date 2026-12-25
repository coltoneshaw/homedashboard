package auth

// SetBeforeHash installs the hash seam on a service. Tests only.
func SetBeforeHash(s *Service, fn func(deviceID int64)) { s.beforeHash = fn }

// SetAfterHash installs the seam after the hash on a service. Tests only.
func SetAfterHash(s *Service, fn func(deviceID int64)) { s.afterHash = fn }

// SetGuessLockFails makes the PIN guess lock fail with what fn returns, or
// work again with nil. Tests only.
func SetGuessLockFails(s *Service, fn func() error) { s.guessLockFails = fn }

// SetAfterScreenCheck sets the seam between SetupFinish's screen check and its PIN check.
func SetAfterScreenCheck(s *Service, fn func()) { s.afterScreenCheck = fn }
