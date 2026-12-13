package spine

import (
	"errors"
	"fmt"
	"reflect"
	"sync"

	"github.com/evcc-io/ship-go/logging"
	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// link is the client and server address pair of a binding or a subscription
type link struct {
	client, server *model.FeatureAddressType
}

// linkManager holds what the binding and the subscription manager have in common.
// The entries live in the node management data and are reached through links, add and keep.
type linkManager struct {
	localDevice api.DeviceLocalInterface
	eventType   api.EventType
	name        string
	binding     bool // apply the rules that only bindings have

	links func() []link     // the stored entries
	add   func(link)        // stores an additional entry
	keep  func(keep []bool) // stores only the marked entries, in the order of links

	mux sync.Mutex // serializes read-modify-write of the stored entries
}

// Add a link between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *linkManager) addLink(remoteDevice api.DeviceRemoteInterface, l link, serverFeatureType *model.FeatureTypeType, data any) error {
	// the link already exists, we're already in the desired state
	// return success to indicate that it exists and simplify synchronization between local and remote device
	if c.has(l) {
		return nil
	}

	localFeature, remoteFeature, localRole, remoteRole, err := addressDetails(c.localDevice, remoteDevice, l.client, l.server)
	if err != nil {
		return err
	}

	// TC_SPINE_BIND_001 / [SPINE-TS-BIND-01]: a binding request targeting the
	// local primary NodeManagement feature (entity 0 / feature 0) must be
	// rejected. NodeManagement uses RoleTypeSpecial; only reject when it is the
	// local server (i.e. the binding target).
	if c.binding && localRole == model.RoleTypeServer && localFeature.Type() == model.FeatureTypeTypeNodeManagement {
		return errors.New("bindings to the NodeManagement feature are not allowed")
	}

	// the server feature type is optional, only validate it if it is set
	if serverFeatureType != nil {
		if err := checkRoleAndType(localFeature, localRole, *serverFeatureType); err != nil {
			return err
		}
		if err := checkRoleAndType(remoteFeature, remoteRole, *serverFeatureType); err != nil {
			return err
		}
	}

	c.mux.Lock()

	// a concurrent call may have added the link in the meantime
	if c.has(l) {
		c.mux.Unlock()
		return nil
	}

	// a local feature can only have one remote binding for now
	// see also https://github.com/evcc-io/spine-go/issues/25
	if c.binding && localRole == model.RoleTypeServer {
		localAddress := *localFeature.Address()
		for _, item := range c.links() {
			if reflect.DeepEqual(*item.client, localAddress) || reflect.DeepEqual(*item.server, localAddress) {
				c.mux.Unlock()
				return errors.New("the server feature already has a binding")
			}
		}
	}

	c.add(l)

	c.mux.Unlock()

	c.publish(api.ElementChangeAdd, remoteDevice, remoteFeature, localFeature, data)

	return nil
}

// Remove a link between a client and server feature where one of each is local and the other one is remote
//
// Note: The device values of both addresses may not be nil
func (c *linkManager) removeLink(remoteDevice api.DeviceRemoteInterface, l link, data any) error {
	c.mux.Lock()

	links := c.links()
	keep := make([]bool, len(links))
	var deleted []link

	for i, item := range links {
		var match bool
		switch {
		case l.client.Feature != nil:
			// remove a specific link
			match = reflect.DeepEqual(item.client, l.client) &&
				reflect.DeepEqual(item.server, l.server)
		case l.client.Entity != nil:
			// remove all links for a specific entity with the same "role-relation"
			match = reflect.DeepEqual(item.client.Device, l.client.Device) &&
				reflect.DeepEqual(item.server.Device, l.server.Device) &&
				reflect.DeepEqual(item.client.Entity, l.client.Entity) &&
				reflect.DeepEqual(item.server.Entity, l.server.Entity)
		default:
			// remove all links for a specific device with the same "role-relation"
			match = reflect.DeepEqual(item.client.Device, l.client.Device) &&
				reflect.DeepEqual(item.server.Device, l.server.Device)
		}

		keep[i] = !match
		if match {
			deleted = append(deleted, item)
		}
	}

	// we did not find any link to delete, so we're already in the desired state
	// return success to indicate that it doesn't exist and simplify synchronization between local and remote device
	if len(deleted) == 0 {
		c.mux.Unlock()
		return nil
	}

	c.keep(keep)

	c.mux.Unlock()

	// the remote device may already be unregistered, then there is no one to inform
	if remoteDevice == nil {
		return nil
	}

	// inform about every deleted link
	for _, item := range deleted {
		if localFeature, remoteFeature, _, _, err := addressDetails(c.localDevice, remoteDevice, item.client, item.server); err == nil {
			c.publish(api.ElementChangeRemove, remoteDevice, remoteFeature, localFeature, data)
		}
	}

	return nil
}

// Remove all stored links for a given remote device entity
func (c *linkManager) removeForRemoteEntity(remoteEntity api.EntityRemoteInterface, remove func(api.DeviceRemoteInterface, link)) {
	remoteDeviceAddress := remoteEntity.Device().Address()
	remoteEntityAddress := remoteEntity.Address().Entity

	for _, item := range c.links() {
		if isMatchingClientOrServerByDeviceAndEntity(item.client, item.server, remoteDeviceAddress, remoteEntityAddress) {
			remove(remoteEntity.Device(), item)
		}
	}
}

// Remove all stored links for a given local device entity
func (c *linkManager) removeForLocalEntity(localEntity api.EntityLocalInterface, remove func(api.DeviceRemoteInterface, link)) {
	localDeviceAddress := localEntity.Device().Address()
	localEntityAddress := localEntity.Address().Entity

	for _, item := range c.links() {
		if !isMatchingClientOrServerByDeviceAndEntity(item.client, item.server, localDeviceAddress, localEntityAddress) {
			continue
		}

		// the remote device is the other side of the link
		remote, side := item.client, "ClientAddress"
		if reflect.DeepEqual(item.client.Device, localDeviceAddress) {
			remote, side = item.server, "ServerAddress"
		}

		// defense in depth in case invalid links are ever added
		if remote == nil || remote.Device == nil {
			logging.Log().Debug("skipping invalid " + c.name + " with unset " + side)
			continue
		}

		remove(c.localDevice.RemoteDeviceForAddress(*remote.Device), item)
	}
}

// Checks if a link between the client and server feature exists
func (c *linkManager) has(l link) bool {
	for _, item := range c.links() {
		if reflect.DeepEqual(item.client, l.client) && reflect.DeepEqual(item.server, l.server) {
			return true
		}
	}

	return false
}

func (c *linkManager) publish(change api.ElementChangeType, remoteDevice api.DeviceRemoteInterface, remoteFeature api.FeatureRemoteInterface, localFeature api.FeatureLocalInterface, data any) {
	c.localDevice.Events().Publish(api.EventPayload{
		Ski:          remoteDevice.Ski(),
		EventType:    c.eventType,
		ChangeType:   change,
		Data:         data,
		Device:       remoteDevice,
		Entity:       remoteFeature.Entity(),
		Feature:      remoteFeature,
		LocalFeature: localFeature,
	})
}

func checkRoleAndType(feature api.FeatureInterface, role model.RoleType, featureType model.FeatureTypeType) error {
	if feature.Role() != model.RoleTypeSpecial && feature.Role() != role {
		return fmt.Errorf("found feature %s is not matching required role %s", feature.Type(), role)
	}

	// serverFeatureType identifies the feature the request targets, so it constrains the
	// server feature only. A client may announce any type for its own feature, including one
	// introduced by a later SPINE release, and that has to be tolerated.
	if role != model.RoleTypeServer {
		return nil
	}

	if feature.Type() != featureType && feature.Type() != model.FeatureTypeTypeGeneric {
		return fmt.Errorf("found feature %s is not matching required type %s", feature.Type(), featureType)
	}

	return nil
}
