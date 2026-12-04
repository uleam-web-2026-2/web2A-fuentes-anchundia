package fidelizacion

import (
	"math"
	"sync"
	"time"
)

type limiteLogin struct {
	mu       sync.Mutex
	intentos map[string][]time.Time
	reloj    func() time.Time
	limpieza time.Time
}

func nuevoLimiteLogin(reloj func() time.Time) *limiteLogin {
	return &limiteLogin{intentos: make(map[string][]time.Time), reloj: reloj, limpieza: reloj()}
}

func (l *limiteLogin) contar(ip string) (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.reloj()
	cutoff := now.Add(-time.Minute)
	if !now.Before(l.limpieza.Add(time.Minute)) {
		for key, attempts := range l.intentos {
			if len(attempts) == 0 || !attempts[len(attempts)-1].After(cutoff) {
				delete(l.intentos, key)
			}
		}
		l.limpieza = now
	}
	attempts := l.intentos[ip]
	for len(attempts) > 0 && !attempts[0].After(cutoff) {
		attempts = attempts[1:]
	}
	if len(attempts) >= 5 {
		l.intentos[ip] = attempts
		return 0, int(math.Ceil(attempts[0].Add(time.Minute).Sub(now).Seconds()))
	}
	l.intentos[ip] = append(attempts, now)
	return 5 - len(l.intentos[ip]), 0
}

func NuevoLimiteLogin() *limiteLogin { return nuevoLimiteLogin(time.Now) }

func (l *limiteLogin) Contar(ip string) (int, int) { return l.contar(ip) }
