package sdupdirifera

import (
	"strings"

	"github.com/Kaese72/device-store/ingestmodels"
	log "github.com/Kaese72/huemie-lib/logging"
	"github.com/Kaese72/sdup-converter-dirigera/dirigeraclient"
)

const (
	// AttributeActive represents whether the device is currently on or off
	AttributeActive = "active"
	// AttributeName represents the human-readable name of the device
	AttributeName = "description"
	// AttributeExtended represents how far a blind is extended (0-100)
	AttributeExtended = "extended"
)

const (
	// CapabilityActivate turns the device on
	CapabilityActivate = "activate"
	// CapabilityDeactivate turns the device off
	CapabilityDeactivate = "deactivate"
	// CapabilitySetExtended sets how far a blind should be extended (0-100)
	CapabilitySetExtended = "extend"
)

// DeviceTypeLightbulb is the Dirigera device type identifier for lights
const DeviceTypeLightbulb = "lightbulb"

// DeviceTypeOutlet is the Dirigera device type identifier for outlets
const DeviceTypeOutlet = "outlet"

// DeviceTypeBlinds is the Dirigera device type identifier for blinds
const DeviceTypeBlinds = "blinds"

// getAllDevicesAndGroups returns every supported device, plus one group per
// Dirigera room listing the supported devices in it.
//
// Room groups carry no capabilities: Dirigera has no endpoint for controlling
// a room, and group membership is informational only, never a way to fan a
// trigger out to member devices. Only devices that are ingested are listed as
// members, so unsupported devices (remotes, sensors, ...) in a room don't make
// the device store answer 424. Rooms without supported devices are skipped.
func (target SDUPDirigeraTarget) getAllDevicesAndGroups() ([]ingestmodels.IngestDevice, []ingestmodels.IngestGroup, error) {
	allDevices, err := target.client.GetDevices()
	if err != nil {
		return nil, nil, err
	}
	var specs []ingestmodels.IngestDevice
	groups := []ingestmodels.IngestGroup{}
	groupIndex := map[string]int{}
	for _, d := range allDevices {
		var spec ingestmodels.IngestDevice
		switch {
		case strings.EqualFold(d.Type, DeviceTypeLightbulb):
			spec = createLightbulbDevice(d)
		case strings.EqualFold(d.Type, DeviceTypeOutlet):
			spec = createOutletDevice(d)
		case strings.EqualFold(d.Type, DeviceTypeBlinds):
			spec = createBlindsDevice(d)
		default:
			log.Info("Ignoring device with unrecognized type", map[string]interface{}{"type": d.Type, "id": d.ID})
			continue
		}
		specs = append(specs, spec)

		if d.Room == nil || strings.TrimSpace(d.Room.ID) == "" {
			continue
		}
		i, ok := groupIndex[d.Room.ID]
		if !ok {
			i = len(groups)
			groupIndex[d.Room.ID] = i
			groups = append(groups, createRoomGroup(*d.Room))
		}
		groups[i].DeviceBridgeIdentifiers = append(groups[i].DeviceBridgeIdentifiers, spec.BridgeIdentifier)
	}
	return specs, groups, nil
}

func createRoomGroup(room dirigeraclient.Room) ingestmodels.IngestGroup {
	name := room.Name
	if strings.TrimSpace(name) == "" {
		name = "Room"
	}
	return ingestmodels.IngestGroup{
		BridgeIdentifier:        room.ID,
		Name:                    name,
		Capabilities:            []ingestmodels.IngestGroupCapability{},
		DeviceBridgeIdentifiers: []string{},
	}
}

func createLightbulbDevice(d dirigeraclient.Device) ingestmodels.IngestDevice {
	device := ingestmodels.IngestDevice{
		BridgeIdentifier: d.ID,
		Attributes:       []ingestmodels.IngestAttribute{},
		Capabilities: []ingestmodels.IngestDeviceCapability{
			{
				Name:          CapabilityActivate,
				ArgumentSpecs: []ingestmodels.IngestArgumentSpec{},
			},
			{
				Name:          CapabilityDeactivate,
				ArgumentSpecs: []ingestmodels.IngestArgumentSpec{},
			},
		},
	}

	if d.Attributes.CustomName != "" {
		name := d.Attributes.CustomName
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name: AttributeName,
			Text: &name,
		})
	}

	if d.Attributes.CustomName != "" {
		name := d.Attributes.CustomName
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name: AttributeName,
			Text: &name,
		})
	}

	if d.Attributes.IsOn != nil {
		on := *d.Attributes.IsOn
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name:    AttributeActive,
			Boolean: &on,
		})
	}

	return device
}

func createBlindsDevice(d dirigeraclient.Device) ingestmodels.IngestDevice {
	device := ingestmodels.IngestDevice{
		BridgeIdentifier: d.ID,
		Attributes:       []ingestmodels.IngestAttribute{},
		Capabilities: []ingestmodels.IngestDeviceCapability{
			{
				Name: CapabilitySetExtended,
				ArgumentSpecs: []ingestmodels.IngestArgumentSpec{
					{
						Name:    "value",
						Numeric: &ingestmodels.IngestNumericArgumentSpec{Min: 0, Max: 100},
					},
				},
			},
		},
	}

	if d.Attributes.CustomName != "" {
		name := d.Attributes.CustomName
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name: AttributeName,
			Text: &name,
		})
	}

	if d.Attributes.BlindsCurrentLevel != nil {
		level := *d.Attributes.BlindsCurrentLevel
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name:    AttributeExtended,
			Numeric: &level,
		})
	}

	return device
}

func createOutletDevice(d dirigeraclient.Device) ingestmodels.IngestDevice {
	device := ingestmodels.IngestDevice{
		BridgeIdentifier: d.ID,
		Attributes:       []ingestmodels.IngestAttribute{},
		Capabilities: []ingestmodels.IngestDeviceCapability{
			{
				Name:          CapabilityActivate,
				ArgumentSpecs: []ingestmodels.IngestArgumentSpec{},
			},
			{
				Name:          CapabilityDeactivate,
				ArgumentSpecs: []ingestmodels.IngestArgumentSpec{},
			},
		},
	}

	if d.Attributes.CustomName != "" {
		name := d.Attributes.CustomName
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name: AttributeName,
			Text: &name,
		})
	}

	if d.Attributes.IsOn != nil {
		on := *d.Attributes.IsOn
		device.Attributes = append(device.Attributes, ingestmodels.IngestAttribute{
			Name:    AttributeActive,
			Boolean: &on,
		})
	}

	return device
}
