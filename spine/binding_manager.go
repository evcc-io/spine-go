package spine

import (
	"reflect"

	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type BindingManager struct {
	linkManager
}

func NewBindingManager(localDevice api.DeviceLocalInterface) *BindingManager {
	c := &BindingManager{}
	c.linkManager = linkManager{
		localDevice: localDevice,
		eventType:   api.EventTypeBindingChange,
		name:        "binding",
		binding:     true,
		links: func() []link {
			var links []link
			for _, item := range c.bindingData().BindingEntry {
				links = append(links, link{item.ClientAddress, item.ServerAddress})
			}
			return links
		},
		add: func(l link) {
			data := c.bindingData()
			data.BindingEntry = append(data.BindingEntry, model.BindingManagementEntryDataType{
				ClientAddress: l.client,
				ServerAddress: l.server,
			})
			localDevice.NodeManagement().SetData(model.FunctionTypeNodeManagementBindingData, data)
		},
		keep: func(keep []bool) {
			data := &model.NodeManagementBindingDataType{
				BindingEntry: []model.BindingManagementEntryDataType{},
			}
			for i, item := range c.bindingData().BindingEntry {
				if keep[i] {
					data.BindingEntry = append(data.BindingEntry, item)
				}
			}
			localDevice.NodeManagement().SetData(model.FunctionTypeNodeManagementBindingData, data)
		},
	}

	return c
}

// Add a binding between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *BindingManager) AddBinding(remoteDevice api.DeviceRemoteInterface, data model.BindingManagementRequestCallType) error {
	return c.addLink(remoteDevice, link{data.ClientAddress, data.ServerAddress}, data.ServerFeatureType, data)
}

// Remove a binding between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *BindingManager) RemoveBinding(remoteDevice api.DeviceRemoteInterface, data model.BindingManagementDeleteCallType) error {
	return c.removeLink(remoteDevice, link{data.ClientAddress, data.ServerAddress}, data)
}

// Remove all stored bindings for a given remote device
func (c *BindingManager) RemoveBindingsForRemoteDevice(remoteDevice api.DeviceRemoteInterface) {
	if remoteDevice == nil {
		return
	}

	for _, entity := range remoteDevice.Entities() {
		c.RemoveBindingsForRemoteEntity(entity)
	}
}

// Remove all stored bindings for a given remote device entity
func (c *BindingManager) RemoveBindingsForRemoteEntity(remoteEntity api.EntityRemoteInterface) {
	if remoteEntity != nil {
		c.removeForRemoteEntity(remoteEntity, c.remove)
	}
}

// Remove all stored bindings for a given local device entity
func (c *BindingManager) RemoveBindingsForLocalEntity(localEntity api.EntityLocalInterface) {
	if localEntity != nil {
		c.removeForLocalEntity(localEntity, c.remove)
	}
}

func (c *BindingManager) remove(remoteDevice api.DeviceRemoteInterface, l link) {
	_ = c.RemoveBinding(remoteDevice, model.BindingManagementDeleteCallType{
		ClientAddress: l.client,
		ServerAddress: l.server,
	})
}

// Checks if a binding between the client and server feature exists
func (c *BindingManager) HasBinding(clientAddress, serverAddress *model.FeatureAddressType) bool {
	return c.has(link{clientAddress, serverAddress})
}

// Return all stored bindings for a given remote device
func (c *BindingManager) BindingsForRemoteDevice(remoteDevice api.DeviceRemoteInterface) []model.BindingManagementEntryDataType {
	filteredBindings := []model.BindingManagementEntryDataType{}

	for _, binding := range c.bindingData().BindingEntry {
		if reflect.DeepEqual(binding.ClientAddress.Device, remoteDevice.Address()) ||
			reflect.DeepEqual(binding.ServerAddress.Device, remoteDevice.Address()) {
			filteredBindings = append(filteredBindings, binding)
		}
	}

	return filteredBindings
}

// Return all stored bindings for a given feature address
func (c *BindingManager) BindingsForFeatureAddress(featureAddress model.FeatureAddressType) []model.BindingManagementEntryDataType {
	filteredBindings := []model.BindingManagementEntryDataType{}

	for _, binding := range c.bindingData().BindingEntry {
		if reflect.DeepEqual(*binding.ClientAddress, featureAddress) ||
			reflect.DeepEqual(*binding.ServerAddress, featureAddress) {
			filteredBindings = append(filteredBindings, binding)
		}
	}

	return filteredBindings
}

func (c *BindingManager) bindingData() *model.NodeManagementBindingDataType {
	nodeMgmt := c.localDevice.NodeManagement()
	if data, ok := nodeMgmt.DataCopy(model.FunctionTypeNodeManagementBindingData).(*model.NodeManagementBindingDataType); ok && data != nil {
		return data
	}
	return &model.NodeManagementBindingDataType{}
}
