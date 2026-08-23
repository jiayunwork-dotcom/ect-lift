package core

var parkedOmega float64
var hasParkedOmega bool

func ParkModelOmega(m *Model) {
	if m == nil {
		return
	}
	parkedOmega = m.D.Omega
	hasParkedOmega = true
}

func SkinFromParked(omega, mu, sigma float64) float64 {
	if hasParkedOmega {
		return SkinDepth(parkedOmega, mu, sigma)
	}
	return SkinDepth(omega, mu, sigma)
}
