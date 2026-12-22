package auth

// SetBeforeHash installs the hash seam on a service. Tests only.
func SetBeforeHash(s *Service, fn func(deviceID int64)) { s.beforeHash = fn }
