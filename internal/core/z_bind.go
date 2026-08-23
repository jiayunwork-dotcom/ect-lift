package core

type zBinder struct {
	byKey map[string]float64
}

var livezBinder zBinder

func bindZLive(key string, v float64) {
	if livezBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livezBinder.byKey[key] = v
}
