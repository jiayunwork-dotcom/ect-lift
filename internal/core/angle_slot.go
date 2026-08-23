package core

var livePoint ImpedancePoint

func PushLivePoint(p ImpedancePoint) {
	livePoint = p
}

func TakeLivePoint() ImpedancePoint {
	return livePoint
}
