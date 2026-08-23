package core

type skinBinder struct {
	byKey map[string]float64
}

var liveskinBinder skinBinder

func bindSkinLive(key string, v float64) {
	if liveskinBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	liveskinBinder.byKey[key] = v
}
