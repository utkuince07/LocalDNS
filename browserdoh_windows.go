//go:build windows

package main

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// chromiumPolicy: kuruluş ilkesindeki DnsOverHttpsMode (önce bilgisayar, sonra kullanıcı ilkesi)
func chromiumPolicy(key string) (string, bool) {
	if key == "" {
		return "", false
	}
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		k, err := registry.OpenKey(root, key, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("DnsOverHttpsMode")
		k.Close()
		if err == nil {
			return v, true
		} else if !errors.Is(err, registry.ErrNotExist) {
			continue
		}
	}
	return "", false
}
