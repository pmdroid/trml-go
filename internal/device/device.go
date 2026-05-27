package device

import "time"

type Device struct {
	MAC             string
	APIKey          string
	FriendlyID      string
	FirstSeen       time.Time
	LastSeen        time.Time
	FirmwareVersion string
	Model           string
	UserAgent       string
	Host            string
	BatteryVoltage  float64
	PercentCharged  int
	RSSI            int
	RefreshRate     int
	Width           int
	Height          int
	WakeReason      string
	Message         string
	Logs            []LogEntry

	ConfiguredRefresh int

	CustomImageBMP []byte
	CustomImagePNG []byte
	CustomImageAt  time.Time
}

type LogEntry struct {
	Time    time.Time
	Payload map[string]any
}

type DeviceStatus struct {
	MAC               string    `json:"mac"`
	FriendlyID        string    `json:"friendly_id"`
	FirstSeen         time.Time `json:"first_seen"`
	LastSeen          time.Time `json:"last_seen"`
	FirmwareVersion   string    `json:"firmware_version"`
	Model             string    `json:"model"`
	BatteryVoltage    float64   `json:"battery_voltage"`
	PercentCharged    int       `json:"percent_charged"`
	RSSI              int       `json:"rssi"`
	RefreshRate       int       `json:"refresh_rate"`
	ConfiguredRefresh int       `json:"configured_refresh_rate"`
	Width             int       `json:"width"`
	Height            int       `json:"height"`
	WakeReason        string    `json:"wake_reason"`
	Message           string    `json:"message"`
	HasCustomImage    bool      `json:"has_custom_image"`
	CustomImageAt     time.Time `json:"custom_image_at,omitempty"`
}

const (
	MinRefreshRate = 15
	MaxRefreshRate = 3600
)

func StatusFromDevice(d *Device) DeviceStatus {
	return DeviceStatus{
		MAC:               d.MAC,
		FriendlyID:        d.FriendlyID,
		FirstSeen:         d.FirstSeen,
		LastSeen:          d.LastSeen,
		FirmwareVersion:   d.FirmwareVersion,
		Model:             d.Model,
		BatteryVoltage:    d.BatteryVoltage,
		PercentCharged:    d.PercentCharged,
		RSSI:              d.RSSI,
		RefreshRate:       d.RefreshRate,
		ConfiguredRefresh: d.ConfiguredRefresh,
		Width:             d.Width,
		Height:            d.Height,
		WakeReason:        d.WakeReason,
		Message:           d.Message,
		HasCustomImage:    len(d.CustomImageBMP) > 0,
		CustomImageAt:     d.CustomImageAt,
	}
}
