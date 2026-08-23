package config

type modelBinder struct {
	byKey map[string]float64
}

var livemodelBinder modelBinder

func BindModelLive(key string, v float64) {
	if livemodelBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livemodelBinder.byKey[key] = v
}
