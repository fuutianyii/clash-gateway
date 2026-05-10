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
		return nil, err
	}
	fwd, err := sys.GetInterfaceForwarding()
	if err != nil {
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
	return rs, nil
}

func IsMihomoRoutePreferred() bool {
	// Primary: simple yes/no check (most reliable across PowerShell versions)
	ok, err := sys.HasMihomoDefaultRoute()
	if err == nil && ok {
		return true
	}
	// Fallback: full routing status analysis
	rs, err := GetRoutingStatus()
	if err != nil {
		return false
	}
	return rs.MihomoRouteOK && rs.MihomoRouteMetric <= rs.PhysicalRouteMetric
}
