package cli

import (
	"errors"
	"fmt"
	"net"
)

// lookupIP permite testar a resolução de nomes sem depender de um servidor DNS.
var lookupIP = net.LookupIP

func ResolveTargets(hosts []string) (map[string][]net.IP, error) {
	ips := make(map[string][]net.IP)
	var failedTargets []string

	for _, target := range hosts {
		// Se o alvo já for um IP, valida se é IPv4 antes de adicionar.
		if ip := net.ParseIP(target); ip != nil {
			if ipv4 := ip.To4(); ipv4 != nil {
				ips[target] = []net.IP{ipv4}
			} else {
				failedTargets = append(failedTargets, target)
			}
			continue
		}

		// Se o alvo for um domínio, resolve e mantém apenas os endereços IPv4.
		domainIPs, err := lookupIP(target)
		if err == nil {
			var ipv4s []net.IP
			for _, ip := range domainIPs {
				if ipv4 := ip.To4(); ipv4 != nil {
					ipv4s = append(ipv4s, ipv4)
				}
			}
			if len(ipv4s) > 0 {
				ips[target] = ipv4s
				continue
			}
		}

		failedTargets = append(failedTargets, target)
	}

	if len(failedTargets) > 0 {
		return ips, errors.New("Argumento(s) inválido(s): " + fmt.Sprint(failedTargets))
	}

	return ips, nil
}
