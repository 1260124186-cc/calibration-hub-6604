package domain

import (
	"sort"
	"strings"
)

func (device DeviceProfile) Validate() error {
	if err := RequireText("device_id", device.ID, 80); err != nil {
		return err
	}
	if err := RequireText("device_name", device.Name, 120); err != nil {
		return err
	}
	if err := RequireText("zone", device.Zone, 80); err != nil {
		return err
	}
	if err := RequireRange("tolerance", device.Tolerance, 0.0001, 1000); err != nil {
		return err
	}
	if err := RequireText("maintenance_window", device.Maintenance, 120); err != nil {
		return err
	}
	return nil
}

func EnabledDevices(devices []DeviceProfile) []DeviceProfile {
	result := make([]DeviceProfile, 0, len(devices))
	for _, device := range devices {
		if device.Enabled {
			result = append(result, device)
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].Name < result[right].Name })
	return result
}

func DevicesInZone(devices []DeviceProfile, zone string) []DeviceProfile {
	normalized := strings.TrimSpace(strings.ToLower(zone))
	if normalized == "" {
		return append([]DeviceProfile(nil), devices...)
	}
	result := []DeviceProfile{}
	for _, device := range devices {
		if strings.EqualFold(device.Zone, normalized) {
			result = append(result, device)
		}
	}
	return result
}

func DeviceNames(devices []DeviceProfile) []string {
	names := make([]string, 0, len(devices))
	for _, device := range devices {
		names = append(names, device.Name)
	}
	sort.Strings(names)
	return names
}
