package sys

import (
	"golang.org/x/sys/windows/registry"
)

const ipEnableRouterKey = `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters`
const ipEnableRouterValue = "IPEnableRouter"

func GetIPEnableRouter() (bool, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, ipEnableRouterKey, registry.QUERY_VALUE)
	if err != nil {
		return false, err
	}
	defer k.Close()
	val, _, err := k.GetIntegerValue(ipEnableRouterValue)
	if err != nil {
		return false, err
	}
	return val != 0, nil
}

func SetIPEnableRouter(enable bool) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, ipEnableRouterKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	var val uint32 = 0
	if enable {
		val = 1
	}
	return k.SetDWordValue(ipEnableRouterValue, val)
}
