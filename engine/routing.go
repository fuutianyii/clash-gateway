package engine

import "clash-gateway/sys"

type RoutingStatus struct {
	DefaultRoutes       []sys.DefaultRoute
	InterfaceForwarding []sys.InterfaceForwarding
	MihomoRouteOK       bool
	MihomoRouteMetric   int
	PhysicalRouteMetric int
}

func GetRoutingStatus() (*RoutingStatus, error) {
	routes, err := sys.GetDefaultRoutes()
	if err != nil {
		sys.LogError("engine", "GetDefaultRoutes", err)
		return nil, err
	}
	sys.LogInfo("engine", "default routes found: %d", len(routes))
	for _, r := range routes {
		sys.LogInfo("engine", "  route: dest=%s nextHop=%s if=%s metric=%d", r.Destination, r.NextHop, r.Interface, r.Metric)
	}

	fwd, err := sys.GetInterfaceForwarding()
	if err != nil {
		sys.LogError("engine", "GetInterfaceForwarding", err)
		return nil, err
	}
	rs := &RoutingStatus{
		DefaultRoutes:       routes,
		InterfaceForwarding: fwd,
		PhysicalRouteMetric: -1,
	}
	for _, r := range routes {
		if r.Interface == "Mihomo" || r.NextHop == "198.18.0.2" {
			rs.MihomoRouteOK = true
			rs.MihomoRouteMetric = r.Metric
		}
		if r.Interface != "Mihomo" && r.Interface != "Loopback Pseudo-Interface 1" {
			if rs.PhysicalRouteMetric == -1 || r.Metric < rs.PhysicalRouteMetric {
				rs.PhysicalRouteMetric = r.Metric
			}
		}
	}
	sys.LogInfo("engine", "MihomoRouteOK=%v MihomoMetric=%d PhysicalMetric=%d", rs.MihomoRouteOK, rs.MihomoRouteMetric, rs.PhysicalRouteMetric)
	return rs, nil
}

func IsMihomoRoutePreferred() bool {
	ok, err := sys.HasMihomoDefaultRoute()
	if err != nil {
		sys.LogError("engine", "HasMihomoDefaultRoute (route print)", err)
	} else {
		sys.LogInfo("engine", "HasMihomoDefaultRoute (route print): %v", ok)
	}
	if err == nil && ok {
		return true
	}
	// Fallback
	sys.Log("engine", "route print fallback failed, trying Get-NetRoute")
	rs, err := GetRoutingStatus()
	if err != nil {
		sys.LogError("engine", "GetRoutingStatus fallback", err)
		return false
	}
	result := rs.MihomoRouteOK && rs.MihomoRouteMetric <= rs.PhysicalRouteMetric
	sys.LogInfo("engine", "IsMihomoRoutePreferred result: %v", result)
	return result
}
