package main

/*
#include <stdbool.h>
#include <stdint.h>

typedef const char cchar_t;
*/
import "C"
import (
	"runtime/cgo"

	"github.com/gwos/tcg/sdk/transit"
)

// CreateDowntimes creates payload for ClearInDowntime API.
// ClearInDowntime decrements downtime levels by one. If the downtime level is known,
// it's better to send it as ScheduledDowntimeDepth property with the status.
// It returns a handle that should be deleted after use with DeleteHandle.
//
//export CreateDowntimes
func CreateDowntimes() C.uintptr_t {
	p := new(transit.Downtimes)
	p.BizHostServiceInDowntimes = []transit.Downtime{}
	return C.uintptr_t(cgo.NewHandle(p))
}

// AddDowntime appends HostServiceInDowntime value to target.
//
//export AddDowntime
func AddDowntime(
	target C.uintptr_t,
	entityType, entityName,
	hostName, serviceDesc *C.cchar_t,
	scheduledDepth C.int,
) {
	h := cgo.Handle(target)
	if hv, ok := h.Value().(*transit.Downtimes); ok {
		hv.BizHostServiceInDowntimes = append(hv.BizHostServiceInDowntimes,
			transit.Downtime{
				EntityType:             goString(entityType),
				EntityName:             goString(entityName),
				HostName:               goString(hostName),
				ServiceDescription:     goString(serviceDesc),
				ScheduledDowntimeDepth: int(scheduledDepth),
			})
	}
}

// CreateDowntimesRequest creates payload for SetInDowntime API.
// SetInDowntime increments downtime levels by one. If the downtime level is known,
// it's better to send it as ScheduledDowntimeDepth property with the status.
// It returns a handle that should be deleted after use with DeleteHandle.
//
//export CreateDowntimesRequest
func CreateDowntimesRequest() C.uintptr_t {
	p := new(transit.DowntimesRequest)
	p.HostNames = []string{}
	p.HostGroupNames = []string{}
	p.ServiceDescriptions = []string{}
	p.ServiceGroupCategoryNames = []string{}
	return C.uintptr_t(cgo.NewHandle(p))
}

// ExtendDowntimesRequest extends target.
// It skips NULL params.
//
//export ExtendDowntimesRequest
func ExtendDowntimesRequest(
	target C.uintptr_t,
	hostName, hostGroup,
	serviceDesc, serviceGroup *C.cchar_t,
) {
	h := cgo.Handle(target)
	if hv, ok := h.Value().(*transit.DowntimesRequest); ok {
		if hostName != nil {
			hv.HostNames = append(hv.HostNames, goString(hostName))
			hv.SetHosts = true
		}
		if hostGroup != nil {
			hv.HostGroupNames = append(hv.HostGroupNames, goString(hostGroup))
			hv.SetHosts = true
		}
		if serviceDesc != nil {
			hv.ServiceDescriptions = append(hv.ServiceDescriptions, goString(serviceDesc))
			hv.SetServices = true
		}
		if serviceGroup != nil {
			hv.ServiceGroupCategoryNames = append(hv.ServiceGroupCategoryNames, goString(serviceGroup))
			hv.SetServices = true
		}
	}
}

// SetDowntimesFlags sets SetHosts and SetServices flags on target.
// ExtendDowntimesRequest sets them depending on non-NULL params,
// use this to override, e.g. SetHosts is false for a service downtime.
//
//export SetDowntimesFlags
func SetDowntimesFlags(target C.uintptr_t, setHosts, setServices C.bool) {
	h := cgo.Handle(target)
	if hv, ok := h.Value().(*transit.DowntimesRequest); ok {
		hv.SetHosts = bool(setHosts)
		hv.SetServices = bool(setServices)
	}
}
