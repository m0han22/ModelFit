package scanner

// SchemaVersion is bumped when hardware.json fields change incompatibly.
const SchemaVersion = 1

// HardwareReport is the on-disk shape for config.HardwareCachePath (hardware.json).
type HardwareReport struct {
	SchemaVersion int    `json:"schema_version"`
	GeneratedAt   string `json:"generated_at"` // RFC3339 UTC (same instant as ScannedAt)
	// ScannedAt is the cache write time for TTL / freshness checks (RFC3339 UTC); matches GeneratedAt on write.
	ScannedAt string         `json:"scanned_at,omitempty"`
	Host      HostInfo       `json:"host"`
	CPU       CPUInfo        `json:"cpu"`
	Memory    MemoryInfo     `json:"memory"`
	GPUs      []GPUInfo      `json:"gpus"`
	Platform  *PlatformFlags `json:"platform,omitempty"`
	// VRAMOverrideGiB is set when the user passes --vram-override (GiB). MVP: one machine-wide
	// budget for fit/ranking; find/compat should prefer this over summing per-GPU VRAM when non-nil.
	VRAMOverrideGiB *float64 `json:"vram_override_gib,omitempty"`
}

// HostInfo identifies the machine and OS kernel.
type HostInfo struct {
	Hostname       string `json:"hostname,omitempty"`
	OS             string `json:"os,omitempty"`              // runtime.GOOS-style, e.g. darwin, linux, windows
	PlatformFamily string `json:"platform_family,omitempty"` // e.g. from gopsutil host
	KernelVersion  string `json:"kernel_version,omitempty"`
}

// CPUInfo summarizes the primary CPU (model and core counts).
type CPUInfo struct {
	ModelName     string  `json:"model_name"`
	PhysicalCores int     `json:"physical_cores,omitempty"`
	LogicalCores  int     `json:"logical_cores"`
	Mhz           float64 `json:"mhz,omitempty"`
}

// MemoryInfo is system RAM (as reported by the OS).
type MemoryInfo struct {
	TotalBytes uint64 `json:"total_bytes"`
}

// GPUInfo is one display/compute device. VRAMBytes is omitted or null when unknown.
type GPUInfo struct {
	Index     int     `json:"index,omitempty"`
	Name      string  `json:"name"`
	VRAMBytes *uint64 `json:"vram_bytes,omitempty"`
}

// PlatformFlags are best-effort hints (CUDA / Metal / ROCm) for later compatibility logic.
type PlatformFlags struct {
	CudaAvailable  bool `json:"cuda_available,omitempty"`
	MetalAvailable bool `json:"metal_available,omitempty"`
	RocmAvailable  bool `json:"rocm_available,omitempty"`
}
