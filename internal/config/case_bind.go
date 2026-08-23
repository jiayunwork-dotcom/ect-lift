package config

type caseBinder struct {
	byKey map[string]float64
}

var livecaseBinder caseBinder

func bindCaseLive(key string, v float64) {
	if livecaseBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livecaseBinder.byKey[key] = v
}
