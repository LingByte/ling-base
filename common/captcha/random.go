package captcha

import (
	"crypto/rand"
	"encoding/binary"
)

// LoginCaptchaTypes are the kinds randomly issued for auth flows.
// Matches the four challenge UIs shipped in frontend/ and web/:
// image, math, slider, and click. Jigsaw / rotate stay available via
// explicit Generate(type) but are not in the login random pool.
var LoginCaptchaTypes = []Type{TypeImage, TypeMath, TypeSlider, TypeClick}

// RandomType picks one captcha kind uniformly at random.
func RandomType() Type {
	types := LoginCaptchaTypes
	if len(types) == 0 {
		return TypeSlider
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return types[0]
	}
	n := binary.BigEndian.Uint64(b[:])
	return types[int(n%uint64(len(types)))]
}
