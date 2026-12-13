package spine

import (
	"reflect"

	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type SubscriptionManager struct {
	linkManager
}

func NewSubscriptionManager(localDevice api.DeviceLocalInterface) *SubscriptionManager {
	c := &SubscriptionManager{}
	c.linkManager = linkManager{
		localDevice: localDevice,
		eventType:   api.EventTypeSubscriptionChange,
		name:        "subscription",
		links: func() []link {
			var links []link
			for _, item := range c.subscriptionData().SubscriptionEntry {
				links = append(links, link{item.ClientAddress, item.ServerAddress})
			}
			return links
		},
		add: func(l link) {
			data := c.subscriptionData()
			data.SubscriptionEntry = append(data.SubscriptionEntry, model.SubscriptionManagementEntryDataType{
				ClientAddress: l.client,
				ServerAddress: l.server,
			})
			localDevice.NodeManagement().SetData(model.FunctionTypeNodeManagementSubscriptionData, data)
		},
		keep: func(keep []bool) {
			data := &model.NodeManagementSubscriptionDataType{
				SubscriptionEntry: []model.SubscriptionManagementEntryDataType{},
			}
			for i, item := range c.subscriptionData().SubscriptionEntry {
				if keep[i] {
					data.SubscriptionEntry = append(data.SubscriptionEntry, item)
				}
			}
			localDevice.NodeManagement().SetData(model.FunctionTypeNodeManagementSubscriptionData, data)
		},
	}

	return c
}

// Add a subscription between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *SubscriptionManager) AddSubscription(remoteDevice api.DeviceRemoteInterface, data model.SubscriptionManagementRequestCallType) error {
	return c.addLink(remoteDevice, link{data.ClientAddress, data.ServerAddress}, data.ServerFeatureType, data)
}

// Remove a subscription between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *SubscriptionManager) RemoveSubscription(remoteDevice api.DeviceRemoteInterface, data model.SubscriptionManagementDeleteCallType) error {
	return c.removeLink(remoteDevice, link{data.ClientAddress, data.ServerAddress}, data)
}

// Remove all stored subscriptions for a given remote device
func (c *SubscriptionManager) RemoveSubscriptionsForRemoteDevice(remoteDevice api.DeviceRemoteInterface) {
	if remoteDevice == nil {
		return
	}

	for _, entity := range remoteDevice.Entities() {
		c.RemoveSubscriptionsForRemoteEntity(entity)
	}
}

// Remove all stored subscriptions for a given remote device entity
func (c *SubscriptionManager) RemoveSubscriptionsForRemoteEntity(remoteEntity api.EntityRemoteInterface) {
	if remoteEntity != nil {
		c.removeForRemoteEntity(remoteEntity, c.remove)
	}
}

// Remove all stored subscriptions for a given local device entity
func (c *SubscriptionManager) RemoveSubscriptionsForLocalEntity(localEntity api.EntityLocalInterface) {
	if localEntity != nil {
		c.removeForLocalEntity(localEntity, c.remove)
	}
}

func (c *SubscriptionManager) remove(remoteDevice api.DeviceRemoteInterface, l link) {
	_ = c.RemoveSubscription(remoteDevice, model.SubscriptionManagementDeleteCallType{
		ClientAddress: l.client,
		ServerAddress: l.server,
	})
}

// Checks if a subscription between the client and server feature exists
func (c *SubscriptionManager) HasSubscription(clientAddress, serverAddress *model.FeatureAddressType) bool {
	return c.has(link{clientAddress, serverAddress})
}

// Return all stored subscriptions for a given remote device
func (c *SubscriptionManager) SubscriptionsForRemoteDevice(remoteDevice api.DeviceRemoteInterface) []model.SubscriptionManagementEntryDataType {
	filteredSubscriptions := []model.SubscriptionManagementEntryDataType{}

	for _, subscription := range c.subscriptionData().SubscriptionEntry {
		if reflect.DeepEqual(subscription.ClientAddress.Device, remoteDevice.Address()) ||
			reflect.DeepEqual(subscription.ServerAddress.Device, remoteDevice.Address()) {
			filteredSubscriptions = append(filteredSubscriptions, subscription)
		}
	}

	return filteredSubscriptions
}

// Return all stored subscriptions for a given feature address
func (c *SubscriptionManager) SubscriptionsForFeatureAddress(featureAddress model.FeatureAddressType) []model.SubscriptionManagementEntryDataType {
	filteredSubscriptions := []model.SubscriptionManagementEntryDataType{}

	for _, subscription := range c.subscriptionData().SubscriptionEntry {
		if reflect.DeepEqual(*subscription.ClientAddress, featureAddress) ||
			reflect.DeepEqual(*subscription.ServerAddress, featureAddress) {
			filteredSubscriptions = append(filteredSubscriptions, subscription)
		}
	}

	return filteredSubscriptions
}

func (c *SubscriptionManager) subscriptionData() *model.NodeManagementSubscriptionDataType {
	nodeMgmt := c.localDevice.NodeManagement()
	if data, ok := nodeMgmt.DataCopy(model.FunctionTypeNodeManagementSubscriptionData).(*model.NodeManagementSubscriptionDataType); ok && data != nil {
		return data
	}
	return &model.NodeManagementSubscriptionDataType{}
}
