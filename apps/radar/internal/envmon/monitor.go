package envmon

import (
	"net"
	"os"
	"runtime"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// InterfaceSignal reflects a real local OS network interface observed via net.Interfaces().
type InterfaceSignal struct {
	Name      string   `json:"name"`
	MTU       int      `json:"mtu"`
	Up        bool     `json:"up"`
	Loopback  bool     `json:"loopback"`
	Addresses []string `json:"addresses,omitempty"`
}

// StorageSignal reflects real local JSON state file health.
type StorageSignal struct {
	Mode             string `json:"mode"` // "file" or "memory-only"
	FilePath         string `json:"filePath,omitempty"`
	Exists           bool   `json:"exists"`
	SizeBytes        int64  `json:"sizeBytes"`
	LastPersistError string `json:"lastPersistError,omitempty"`
}

// RuntimeSignal reflects real Go runtime and host OS process state.
type RuntimeSignal struct {
	Hostname      string `json:"hostname"`
	GOOS          string `json:"goos"`
	GOARCH        string `json:"goarch"`
	NumCPU        int    `json:"numCpu"`
	Goroutines    int    `json:"goroutines"`
	HeapAllocKB   uint64 `json:"heapAllocKb"`
	UptimeSeconds int64  `json:"uptimeSeconds"`
}

// CapabilityDisclosure explicitly states what is real vs unsupported so RADAR never fakes sensor data.
type CapabilityDisclosure struct {
	HostNetworkInterfaces   bool   `json:"hostNetworkInterfaces"`
	ProcessRuntimeMetrics   bool   `json:"processRuntimeMetrics"`
	RouterCollectorHealth   bool   `json:"routerCollectorHealth"`
	StoragePersistenceCheck bool   `json:"storagePersistenceCheck"`
	PhysicalHardwareSensors bool   `json:"physicalHardwareSensors"`
	Note                    string `json:"note"`
}

// Snapshot is the structured response returned by /api/v1/environment.
type Snapshot struct {
	Enabled         bool                 `json:"enabled"`
	DataMode        string               `json:"dataMode"` // "live" or "demo-seeded"
	ObservedAt      time.Time            `json:"observedAt"`
	Runtime         RuntimeSignal        `json:"runtime"`
	Storage         StorageSignal        `json:"storage"`
	Interfaces      []InterfaceSignal    `json:"interfaces,omitempty"`
	InterfaceError  string               `json:"interfaceError,omitempty"`
	RoutersTotal    int                  `json:"routersTotal"`
	RoutersHealthy  int                  `json:"routersHealthy"`
	Capabilities    CapabilityDisclosure `json:"capabilities"`
}

// Collect inspects real, verifiable host/network/storage/collector signals without
// fabricating physical hardware sensors or fake telemetry.
func Collect(
	cfg model.EnvMonitorConfig,
	startedAt time.Time,
	dataFile string,
	lastPersistErr error,
	routers []model.RouterProfile,
	seededDemo bool,
) Snapshot {
	now := time.Now().UTC()
	dataMode := "live"
	if seededDemo {
		dataMode = "demo-seeded"
	}

	snap := Snapshot{
		Enabled:    cfg.Enabled,
		DataMode:   dataMode,
		ObservedAt: now,
		Capabilities: CapabilityDisclosure{
			HostNetworkInterfaces:   cfg.Enabled && cfg.IncludeHostInterfaces,
			ProcessRuntimeMetrics:   cfg.Enabled && cfg.IncludeRuntimeMetrics,
			RouterCollectorHealth:   cfg.Enabled && cfg.IncludeCollectorHealth,
			StoragePersistenceCheck: cfg.Enabled && cfg.IncludeStorageHealth,
			PhysicalHardwareSensors: false,
			Note:                    "RADAR reports only verifiable OS, network interface, storage, and router collector signals. Physical environmental sensors (temperature/humidity) are not fabricated.",
		},
	}

	if !cfg.Enabled {
		return snap
	}

	if cfg.IncludeRuntimeMetrics {
		host, _ := os.Hostname()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		uptime := int64(now.Sub(startedAt).Seconds())
		if uptime < 0 {
			uptime = 0
		}
		snap.Runtime = RuntimeSignal{
			Hostname:      host,
			GOOS:          runtime.GOOS,
			GOARCH:        runtime.GOARCH,
			NumCPU:        runtime.NumCPU(),
			Goroutines:    runtime.NumGoroutine(),
			HeapAllocKB:   mem.HeapAlloc / 1024,
			UptimeSeconds: uptime,
		}
	}

	if cfg.IncludeStorageHealth {
		if dataFile == "" {
			snap.Storage = StorageSignal{Mode: "memory-only"}
		} else {
			info, err := os.Stat(dataFile)
			storage := StorageSignal{
				Mode:     "file",
				FilePath: dataFile,
				Exists:   err == nil,
			}
			if err == nil {
				storage.SizeBytes = info.Size()
			}
			if lastPersistErr != nil {
				storage.LastPersistError = lastPersistErr.Error()
			}
			snap.Storage = storage
		}
	}

	if cfg.IncludeHostInterfaces {
		ifaces, err := net.Interfaces()
		if err != nil {
			snap.InterfaceError = err.Error()
		} else {
			list := make([]InterfaceSignal, 0, len(ifaces))
			for _, iface := range ifaces {
				sig := InterfaceSignal{
					Name:     iface.Name,
					MTU:      iface.MTU,
					Up:       iface.Flags&net.FlagUp != 0,
					Loopback: iface.Flags&net.FlagLoopback != 0,
				}
				if addrs, err := iface.Addrs(); err == nil {
					for _, a := range addrs {
						sig.Addresses = append(sig.Addresses, a.String())
					}
				}
				list = append(list, sig)
			}
			snap.Interfaces = list
		}
	}

	if cfg.IncludeCollectorHealth {
		snap.RoutersTotal = len(routers)
		for _, r := range routers {
			if r.Enabled && r.LastCheckOK {
				snap.RoutersHealthy++
			}
		}
	}

	return snap
}
