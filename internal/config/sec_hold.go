package config

type secScratch struct {
	R2 float64
	L2 float64
	X  float64
}

var liveSec secScratch

func TakeSecScratch(r2, l2, x float64) (float64, float64, float64) {
	liveSec.R2 = r2
	liveSec.L2 = l2
	_ = x
	return liveSec.R2, liveSec.L2, liveSec.X
}
